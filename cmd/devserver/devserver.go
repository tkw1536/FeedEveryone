//spellchecker:words main
package main

//spellchecker:words context errors flag http signal strings time github zerolog feedeveryone internal export httpmw version
import (
	"context"
	"errors"
	"flag"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"go.tkw01536.de/feedeveryone"
	"go.tkw01536.de/feedeveryone/internal/export"
	"go.tkw01536.de/feedeveryone/internal/httpmw"
	"go.tkw01536.de/feedeveryone/internal/version"
)

func main() {
	flagAddr := flag.String("addr", "127.0.0.1:3000", "Address to bind to")
	flagDebug := flag.Bool("debug", false, "Set debug log level")
	flagNoExport := flag.Bool("no-export", false, "Disable the /api/v1/sqlite endpoint")
	flagNoBanner := flag.Bool("no-banner", false, "Disable the dummy data banner")
	flagNoMinify := flag.Bool("no-minify", false, "Do not minify sources")
	flagNoGzip := flag.Bool("no-gzip", false, "Do not gzip responses")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.Stamp}
	log := zerolog.New(output).With().Timestamp().Logger()
	if *flagDebug {
		log = log.Level(zerolog.DebugLevel)
	} else {
		log = log.Level(zerolog.InfoLevel)
	}

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", *flagAddr)
	if err != nil {
		log.Err(err).Str("addr", *flagAddr).Msg("devserver failed to listen")
		return
	}
	defer func() {
		if err := ln.Close(); err != nil {
			log.Err(err).Msg("failed to close listener")
		}
	}()

	db, err := feedeveryone.OpenDummyDB(ctx, &log)
	if err != nil {
		log.Err(err).Msg("failed to open dummy database")
		return
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Err(err).Msg("failed to access sql.DB")
		return
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			log.Err(err).Msg("failed to close database")
		}
	}()

	var copier func(w http.ResponseWriter, r *http.Request) error
	if !*flagNoExport {
		var closer func() error
		copier, closer = export.NewExporter(ctx, &log, sqlDB, "SELECT MAX(stop) FROM sync_events")
		defer func() {
			if err := closer(); err != nil {
				log.Err(err).Msg("failed to clean up temporary database export")
			}
		}()
	}

	var handler http.Handler = &feedeveryone.Server{
		API: feedeveryone.API{
			DB:     db,
			Copier: copier,
			Now:    feedeveryone.DummyToday,
		},
		Logger: &log,
		Legal: feedeveryone.ServerLegal{
			DEString: "Demo-Daten (nicht offiziell).",
			ENString: "Dummy data (not official).",
		},
		DummyBannerEnabled: !*flagNoBanner,
	}
	handler = httpmw.Wrap(handler, httpmw.Options{
		Minify: !*flagNoMinify,
		Gzip:   !*flagNoGzip,
		ExcludeMinify: func(r *http.Request) bool {
			return r.URL.Path != "/api/" && strings.HasPrefix(r.URL.Path, "/api/")
		},
	})

	server := &http.Server{
		Addr:              *flagAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		log.Info().Str("addr", *flagAddr).Msg("devserver shutting down")
		timeout, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(timeout); err != nil {
			log.Err(err).Msg("devserver failed to shutdown")
		}
	}()

	log.Info().Str("addr", *flagAddr).Bool("minify", !*flagNoMinify).Bool("gzip", !*flagNoGzip).Str("commit", version.Commit).Msg("devserver listening with in-memory dummy data")
	if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Err(err).Msg("devserver failed to serve")
		return
	}
	<-done
}
