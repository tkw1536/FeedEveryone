//spellchecker:words main
package main

//spellchecker:words context errors flag http signal regexp strings time github glebarez sqlite zerolog tdewolff minify html feedeveryone internal export version gorm
import (
	"context"
	"errors"
	"flag"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/rs/zerolog"
	"github.com/tdewolff/minify"
	"github.com/tdewolff/minify/css"
	"github.com/tdewolff/minify/html"
	"github.com/tdewolff/minify/js"
	"github.com/tdewolff/minify/xml"
	"go.tkw01536.de/feedeveryone"
	"go.tkw01536.de/feedeveryone/internal/export"
	"go.tkw01536.de/feedeveryone/internal/version"
	"gorm.io/gorm"
)

var globalContext context.Context

func init() {
	globalContext, _ = signal.NotifyContext(context.Background(), os.Interrupt)
}

func main() {
	args := flag.Args()
	if len(args) != 1 {
		panic("Usage: cmd/serve [...flags] <path-to-db>")
	}

	output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.Stamp}
	log := zerolog.New(output).With().Timestamp().Logger()

	if flagDebug {
		log = log.Level(zerolog.DebugLevel)
	} else {
		log = log.Level(zerolog.InfoLevel)
	}

	// bind the listener before opening the database
	var lc net.ListenConfig
	ln, err := lc.Listen(globalContext, "tcp", flagAddr)
	if err != nil {
		log.Err(err).Str("addr", flagAddr).Msg("server failed to listen")
		return
	}
	defer func() {
		if err := ln.Close(); err != nil {
			log.Err(err).Msg("failed to close listener")
		}
	}()
	log.Info().Str("addr", flagAddr).Bool("minify", !flagNoMinify).Stringer("sync", flagAutoSync).Str("commit", version.Commit).Msg("server listening")

	// open the database
	db, err := gorm.Open(sqlite.Open(args[0]), &gorm.Config{})
	log.Err(err).Msg("opening database")
	if err != nil {
		panic(err)
	}

	// do the migration
	{
		err := db.AutoMigrate(&feedeveryone.MenuItem{}, &feedeveryone.SyncEvent{})
		log.Err(err).Msg("migrating database")
		if err != nil {
			panic(err)
		}
	}

	// start automatically syncing if requested
	if flagAutoSync > 0 {
		go func() {
			for {
				failed := feedeveryone.FetchAndSyncAll(globalContext, &log, db)
				if failed {
					log.Error().Msg("failed to sync")
				}
				time.Sleep(flagAutoSync)
			}
		}()
	} else {
		if err := feedeveryone.RefreshComputedFields(globalContext, &log, db); err != nil {
			log.Err(err).Msg("failed to refresh computed fields")
		}
	}

	var copier func(w http.ResponseWriter, r *http.Request) error
	// register a close once we're done
	{
		db, err := db.DB()
		log.Err(err).Msg("registering shutdown")
		if err != nil {
			panic(err)
		}
		defer func() {
			if err := db.Close(); err != nil {
				log.Err(err).Msg("failed to close database")
			}
		}()

		if !flagNoExport {
			log.Info().Msg("enabling sqlite database export")

			var closer func() error
			copier, closer = export.NewExporter(globalContext, &log, db, "SELECT MAX(stop) FROM sync_events")
			defer func() {
				err := closer()
				if err == nil {
					return
				}
				log.Err(err).Msg("failed to remove temporary database export")
			}()
		}
	}

	// create a handler
	var handler http.Handler
	{
		handler = &feedeveryone.Server{
			API: feedeveryone.API{
				DB:     db,
				Copier: copier,
			},
			Logger: &log,
			Legal: feedeveryone.ServerLegal{
				Link:     flagLink,
				DEString: flagDEText,
				ENString: flagENText,
			},
		}
	}

	if !flagNoMinify {
		m := minify.New()
		m.AddFunc("text/css", css.Minify)
		m.AddFunc("text/html", html.Minify)
		m.AddFuncRegexp(regexp.MustCompile("^(application|text)/(x-)?(java|ecma)script$"), js.Minify)
		m.AddFuncRegexp(regexp.MustCompile("[/+]xml$"), xml.Minify) // for MathML

		regular := handler
		minify := m.Middleware(regular)

		handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// prevent api resources from being minified
			if r.URL.Path != "/api/" && strings.HasPrefix(r.URL.Path, "/api/") {
				regular.ServeHTTP(w, r)
				return
			}
			minify.ServeHTTP(w, r)
		})
	}

	// start listening
	server := &http.Server{
		Addr:              flagAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	{
		// allow graceful shutdown on interrupt
		done := make(chan struct{})
		go func() {
			defer close(done)

			<-globalContext.Done()
			log.Info().Str("addr", flagAddr).Msg("server shutting down")

			timeout, cancel := context.WithTimeout(globalContext, 10*time.Second)
			defer cancel()
			if err := server.Shutdown(timeout); err != nil {
				log.Err(err).Str("addr", flagAddr).Msg("server failed to shutdown")
			}
		}()

		err := server.Serve(ln)

		if !errors.Is(err, http.ErrServerClosed) {
			log.Err(err).Str("addr", flagAddr).Msg("server failed to serve")
			return
		}

		<-done
		log.Info().Msg("server shutdown complete")
	}
}

var flagAutoSync time.Duration
var flagDebug bool = false
var flagNoExport bool = false
var flagNoMinify bool = false
var flagAddr string = "127.0.0.1:3000"
var flagLink string = ""
var flagDEText string = "Keine offizielle Seite des Studentenwerks. Alle Angaben, insbesondere zu Speiseplänen und Preisen, sind ohne Gewähr. Siehe auch Impressum, Datenschutz und Barrierefreiheitserklärung. "
var flagENText string = "Not an official page of Studentenwerk. All information subject to change. See also Imprint, Privacy Policy and Accessibility. "

func init() {
	defer flag.Parse()

	if raw := os.Getenv("SYNC_INTERVAL"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			panic("invalid SYNC_INTERVAL: " + err.Error())
		}
		flagAutoSync = d
	}

	flag.DurationVar(&flagAutoSync, "sync", flagAutoSync, "automatically sync interval (defaults to SYNC_INTERVAL env var, or 0 to disable)")
	flag.BoolVar(&flagDebug, "debug", flagDebug, "Set debug log level")
	flag.BoolVar(&flagNoMinify, "no-minify", flagNoMinify, "Do not minify sources")

	flag.StringVar(&flagAddr, "addr", flagAddr, "Address to bind to")
	flag.StringVar(&flagDEText, "legal-de", flagDEText, "text for german legal link")
	flag.StringVar(&flagENText, "legal-en", flagENText, "text for english legal link")
	flag.StringVar(&flagLink, "legal-link", flagLink, "url for legal link")

	flag.BoolVar(&flagNoExport, "no-export", flagNoExport, "Disable the /api/v1/sqlite endpoint")
}
