//spellchecker:words feedeveryone
package feedeveryone

//spellchecker:words context crypto rand embed encoding base errors html template http path filepath regexp slices strings sync time github zerolog feedeveryone internal annotations legal location ltime sort version golang text language
import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"errors"
	"html/template"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"go.tkw01536.de/feedeveryone/internal/annotations"
	"go.tkw01536.de/feedeveryone/internal/legal"
	"go.tkw01536.de/feedeveryone/internal/location"
	"go.tkw01536.de/feedeveryone/internal/ltime"
	"go.tkw01536.de/feedeveryone/internal/sort"
	"go.tkw01536.de/feedeveryone/internal/version"
	"golang.org/x/text/language"
)

//go:embed "api_server"
var apiServerData embed.FS
var apiServerTemplate = template.Must(template.New("").Funcs(template.FuncMap{
	"static_css": func(path string) (template.CSS, error) {
		content, err := apiServerData.ReadFile(filepath.Join("api_server", "static", path+".css"))
		return template.CSS(content), err //nolint:gosec // reads embedded static asset
	},
	"static_js": func(path string) (template.JS, error) {
		content, err := apiServerData.ReadFile(filepath.Join("api_server", "static", path+".js"))
		return template.JS(content), err //nolint:gosec // reads embedded static asset
	},
	"logo_url": func() string {
		return logoAsset.url
	},
	"version_commit": func() string {
		return version.Commit
	},
	"favicon_url": func() string {
		return faviconAsset.url
	},
	"apple_touch_icon_url": func() string {
		return appleTouchIconAsset.url
	},
	"manifest_url": func() string {
		return manifestAsset.url
	},
}).ParseFS(apiServerData, "api_server/*.html"))

type Server struct {
	Logger *zerolog.Logger

	init sync.Once
	mux  http.ServeMux

	API                API
	Legal              ServerLegal
	DummyBannerEnabled bool
}

type ServerLegal struct {
	Link     string
	DEString string
	ENString string
}

func (legal ServerLegal) DEHTML() template.HTML {
	if legal.Link == "" || legal.DEString == "" {
		return ""
	}
	return template.HTML("<a href='" + template.HTMLEscapeString(legal.Link) + "' target='_blank' rel='noopener noreferrer'>" + template.HTMLEscapeString(legal.DEString) + "</a>") //nolint:gosec // link and label are HTML-escaped
}
func (legal ServerLegal) ENHTML() template.HTML {
	if legal.ENString == "" {
		legal.ENString = legal.DEString
	}
	if legal.Link == "" || legal.ENString == "" {
		return ""
	}
	return template.HTML("<a href='" + template.HTMLEscapeString(legal.Link) + "' target='_blank' rel='noopener noreferrer'>" + template.HTMLEscapeString(legal.ENString) + "</a>") //nolint:gosec // link and label are HTML-escaped
}

var matcher = language.NewMatcher([]language.Tag{
	language.German,
	language.English,
})

var regexpValidLocation = regexp.MustCompile("^[aA-zZ0-9-_]+$")

func (server *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	server.init.Do(func() {
		server.mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" && r.URL.Path != "" {
				http.NotFound(w, r)
				return
			}
			tag, _ := language.MatchStrings(matcher, r.Header.Get("Accept-Language"))
			if tag == language.German {
				http.Redirect(w, r, "/de/", http.StatusTemporaryRedirect)
			} else {
				http.Redirect(w, r, "/en/", http.StatusTemporaryRedirect)
			}
		})

		// index
		server.mux.HandleFunc("GET /en/", func(w http.ResponseWriter, r *http.Request) {
			server.HandleIndex(true, w, r)
		})
		server.mux.HandleFunc("GET /de/", func(w http.ResponseWriter, r *http.Request) {
			server.HandleIndex(false, w, r)
		})

		// specific locations
		locations, _ := server.API.Locations()
		for _, l := range locations {
			l := string(l)
			if !regexpValidLocation.MatchString(l) || l == "de" || l == "en" {
				server.Logger.Warn().Str("location", l).Msg("Skipping invalid location")
			}
			server.mux.HandleFunc("GET /"+l+"/", func(w http.ResponseWriter, r *http.Request) {
				tag, _ := language.MatchStrings(matcher, r.Header.Get("Accept-Language"))
				if tag == language.German {
					http.Redirect(w, r, "/de/"+l+"/", http.StatusTemporaryRedirect)
				} else {
					http.Redirect(w, r, "/en/"+l+"/", http.StatusTemporaryRedirect)
				}
			})
		}

		// location
		server.mux.HandleFunc("GET /en/{location}/", func(w http.ResponseWriter, r *http.Request) {
			loc := location.Location(r.PathValue("location"))
			server.HandleLocation(loc, true, w, r)
		})

		server.mux.HandleFunc("GET /de/{location}/", func(w http.ResponseWriter, r *http.Request) {
			loc := location.Location(r.PathValue("location"))
			server.HandleLocation(loc, false, w, r)
		})

		// menu

		server.mux.HandleFunc("GET /en/{location}/{day}", func(w http.ResponseWriter, r *http.Request) {
			day := ltime.ParseDay(r.PathValue("day"))
			loc := location.Location(r.PathValue("location"))
			server.HandleMenu(loc, day, true, w, r)
		})

		server.mux.HandleFunc("GET /de/{location}/{day}", func(w http.ResponseWriter, r *http.Request) {
			day := ltime.ParseDay(r.PathValue("day"))
			loc := location.Location(r.PathValue("location"))
			server.HandleMenu(loc, day, false, w, r)
		})

		// about
		server.mux.HandleFunc("GET /en/about", func(w http.ResponseWriter, r *http.Request) {
			server.HandleAbout(true, w, r)
		})
		server.mux.HandleFunc("GET /de/about", func(w http.ResponseWriter, r *http.Request) {
			server.HandleAbout(false, w, r)
		})

		// stats
		server.mux.HandleFunc("GET /en/stats/{location}", func(w http.ResponseWriter, r *http.Request) {
			loc := location.Location(r.PathValue("location"))
			server.HandleStats(loc, true, w, r)
		})
		server.mux.HandleFunc("GET /de/stats/{location}", func(w http.ResponseWriter, r *http.Request) {
			loc := location.Location(r.PathValue("location"))
			server.HandleStats(loc, false, w, r)
		})

		// logo and manifest
		server.registerLogoRoute()
		server.registerManifestRoute()

		// API
		server.registerAPIRoutes()
	})

	server.mux.ServeHTTP(w, r)
}

type globalContext struct {
	requestURI         string // uri being requested
	English            bool
	Nonce              string
	DummyBannerEnabled bool

	legal    ServerLegal
	LastSync time.Time
}

// setCSP generates a fresh per-request CSP nonce, stores it on gc.Nonce,
// and writes a strict Content-Security-Policy header.
func (gc *globalContext) setCSP(w http.ResponseWriter) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err)
	}
	gc.Nonce = base64.RawStdEncoding.EncodeToString(raw[:])
	csp := "default-src 'none'; " +
		"script-src 'nonce-" + gc.Nonce + "'; " +
		"style-src 'nonce-" + gc.Nonce + "'; " +
		"img-src 'self' data:; " +
		"manifest-src 'self'; " +
		"base-uri 'none'; " +
		"form-action 'none'; " +
		"frame-ancestors 'none'"
	w.Header().Set("Content-Security-Policy", csp)
}

func (gc *globalContext) loadLastSync(ctx context.Context, api *API) error {
	lastSync, err := api.LastSync(ctx)
	if err != nil {
		return err
	}
	gc.LastSync = time.Unix(lastSync.Stop, 0).UTC()
	return nil
}

func (gc globalContext) LegalHTML() template.HTML {
	if gc.English {
		return gc.legal.ENHTML()
	} else {
		return gc.legal.DEHTML()
	}
}

func (gc globalContext) LastSyncHTML() template.HTML {
	return ltime.DateTimeHTML(gc.LastSync, gc.English)
}

func (gc globalContext) LangAttr() template.HTMLAttr {
	if gc.English {
		return "lang=\"en\""
	}
	return "lang=\"de\""
}

func (gc globalContext) Alternate() template.HTML {
	alternate := gc.requestURI
	var lang, flag, label string
	if gc.English {
		alternate = strings.ReplaceAll(alternate, "/en/", "/de/")
		lang, flag, label = "de", "🇩🇪", "Deutsche Version"
	} else {
		alternate = strings.ReplaceAll(alternate, "/de/", "/en/")
		lang, flag, label = "en", "🇬🇧", "English Version"
	}

	return template.HTML("<a href='" + template.HTMLEscapeString(alternate) + "' rel='alternate' lang='" + lang + "' aria-label='" + label + "' title='" + label + "'><span aria-hidden='true'>" + flag + "</span></a>") //nolint:gosec // alternate is HTML-escaped and other values are constants
}

type indexContext struct {
	globalContext
	Locations []location.Location
	Today     ltime.Day
	NextOpen  map[location.Location]ltime.Day
}

func (ic indexContext) IsClosedToday(loc location.Location) bool {
	next, ok := ic.NextOpen[loc]
	return !ok || next > ic.Today
}

func (ic indexContext) NextOpenDay(loc location.Location) ltime.Day {
	next, ok := ic.NextOpen[loc]
	if !ok || next <= ic.Today {
		return 0
	}
	return next
}

func (server *Server) HandleIndex(english bool, w http.ResponseWriter, r *http.Request) {
	logger := server.Logger.With().Str("route", "Index").Logger()

	// fetch all the items
	results, err := server.API.Locations()
	logger.Debug().Err(err).Msg("API.Locations")

	if err != nil {
		http.NotFound(w, r)
		return
	}

	today := server.API.today()
	nextOpen, err := server.API.NextOpenDays(today)
	logger.Debug().Err(err).Msg("API.NextOpenDays")
	if err != nil {
		nextOpen = nil
	}

	// and execute the template
	{
		context := indexContext{
			globalContext: globalContext{
				English:            english,
				requestURI:         r.URL.RequestURI(),
				legal:              server.Legal,
				DummyBannerEnabled: server.DummyBannerEnabled,
			},
			Locations: results,
			Today:     today,
			NextOpen:  nextOpen,
		}
		if err := context.loadLastSync(r.Context(), &server.API); err != nil {
			logger.Debug().Err(err).Msg("LoadLastSync")
		}

		context.setCSP(w)
		w.Header().Add("Content-Type", "text/html")
		err := apiServerTemplate.ExecuteTemplate(w, "index.html", context)
		logger.Debug().Err(err).Msg("ExecuteTemplate")
	}
}

type menuContext struct {
	globalContext

	Day      ltime.Day
	Location location.Location
	Calendar menuCalendar
	Items    []MenuItem

	Allergens   []annotations.Allergen
	Additives   []annotations.Additive
	Ingredients []annotations.Ingredient
}

func (mc menuContext) ID(id string) string {
	return strings.ReplaceAll(id, " ", "-")
}

func (mc menuContext) Link(d ltime.Day) template.HTML {
	return mc.link(d, false)
}

func (mc menuContext) LinkCurrent(d ltime.Day) template.HTML {
	return mc.link(d, true)
}

func (mc menuContext) link(d ltime.Day, current bool) template.HTML {
	link := string(mc.Location) + "/" + d.String()
	var date string
	if mc.English {
		link = "/en/" + link
		date = string(d.ENHTML())
	} else {
		link = "/de/" + link
		date = string(d.DEHTML())
	}

	if current {
		return template.HTML("<a href='" + template.HTMLEscapeString(link) + "' aria-current='page'>" + date + "</a>") //nolint:gosec // link is HTML-escaped and date comes from Day.ENHTML/DEHTML
	}
	return template.HTML("<a href='" + template.HTMLEscapeString(link) + "'>" + date + "</a>") //nolint:gosec // link is HTML-escaped and date comes from Day.ENHTML/DEHTML
}

func (server *Server) renderEmptyMenu(loc location.Location, day ltime.Day, english bool, w http.ResponseWriter, r *http.Request) {
	logger := server.Logger.With().Str("route", "HandleEmptyMenu").Str("location", string(loc)).Logger()

	mc := menuContext{
		globalContext: globalContext{
			English:            english,
			requestURI:         r.URL.RequestURI(),
			legal:              server.Legal,
			DummyBannerEnabled: server.DummyBannerEnabled,
		},
		Location: loc,
		Day:      day,
	}
	if err := mc.loadLastSync(r.Context(), &server.API); err != nil {
		logger.Debug().Err(err).Msg("LoadLastSync")
	}

	mc.setCSP(w)
	w.Header().Add("Content-Type", "text/html")
	err := apiServerTemplate.ExecuteTemplate(w, "empty.html", mc)
	logger.Debug().Err(err).Msg("ExecuteTemplate")
}

func (server *Server) HandleLocation(loc location.Location, english bool, w http.ResponseWriter, r *http.Request) {
	logger := server.Logger.With().Str("route", "HandleLocation").Str("location", string(loc)).Logger()

	if !slices.Contains(location.Locations(), loc) {
		http.NotFound(w, r)
		return
	}

	now, err := server.API.CurrentDay(loc, server.API.today())
	logger.Debug().Err(err).Msg("API.CurrentDay")
	if err != nil {
		if errors.Is(err, errNoCurrent) {
			server.renderEmptyMenu(loc, 0, english, w, r)
			return
		}
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	server.HandleMenu(loc, now, english, w, r)
}

func (server *Server) HandleMenu(loc location.Location, day ltime.Day, english bool, w http.ResponseWriter, r *http.Request) {
	logger := server.Logger.With().Str("route", "HandleMenu").Str("location", string(loc)).Stringer("day", day).Logger()

	if !slices.Contains(location.Locations(), loc) {
		http.NotFound(w, r)
		return
	}

	mc := menuContext{
		globalContext: globalContext{
			English:            english,
			requestURI:         r.URL.RequestURI(),
			legal:              server.Legal,
			DummyBannerEnabled: server.DummyBannerEnabled,
		},
		Location: loc,
		Day:      day,
	}

	if err := mc.loadLastSync(r.Context(), &server.API); err != nil {
		logger.Debug().Err(err).Msg("LoadLastSync")
	}

	var err error

	// fetch all the items
	mc.Items, err = server.API.MenuItems(loc, day)
	logger.Debug().Err(err).Msg("API.MenuItems")
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if len(mc.Items) == 0 {
		server.renderEmptyMenu(loc, day, english, w, r)
		return
	}

	mc.Calendar, err = server.API.monthCalendar(loc, day)
	logger.Debug().Err(err).Msg("API.monthCalendar")
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// merge all the annotations
	additivesSet := make(map[annotations.Additive]struct{})
	allergensSet := make(map[annotations.Allergen]struct{})
	ingredientsSet := make(map[annotations.Ingredient]struct{})

	for _, i := range mc.Items {
		for _, add := range i.AdditiveAnnotations.Data() {
			additivesSet[add] = struct{}{}
		}
		for _, allergen := range i.AllergenAnnotations.Data() {
			allergensSet[allergen] = struct{}{}
		}
		for _, ing := range i.IngredientAnnotations.Data() {
			ingredientsSet[ing] = struct{}{}
		}
	}

	mc.Additives = sort.SortedKeysOf(additivesSet, func(a, b annotations.Additive) int { return a.Cmp(b) })
	mc.Allergens = sort.SortedKeysOf(allergensSet, func(a, b annotations.Allergen) int { return a.Cmp(b) })
	mc.Ingredients = sort.SortedKeysOf(ingredientsSet, func(a, b annotations.Ingredient) int { return a.Cmp(b) })

	// and execute the template
	{
		mc.setCSP(w)
		w.Header().Add("Content-Type", "text/html")
		err := apiServerTemplate.ExecuteTemplate(w, "menu.html", mc)
		logger.Debug().Err(err).Msg("ExecuteTemplate")
	}
}

type statsContext struct {
	globalContext

	Location location.Location
	Stats    LocationStats
}

func (server *Server) HandleStats(loc location.Location, english bool, w http.ResponseWriter, r *http.Request) {
	logger := server.Logger.With().Str("route", "HandleStats").Str("location", string(loc)).Logger()

	exists, err := server.API.KnowsLocation(loc)
	logger.Debug().Err(err).Bool("exists", exists).Msg("API.KnowsLocation")
	if err != nil || !exists {
		http.NotFound(w, r)
		return
	}

	st, err := server.API.LocationStats(r.Context(), loc)
	logger.Debug().Err(err).Msg("API.LocationStats")
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	ctx := statsContext{
		globalContext: globalContext{
			English:            english,
			requestURI:         r.URL.RequestURI(),
			legal:              server.Legal,
			DummyBannerEnabled: server.DummyBannerEnabled,
		},
		Location: loc,
		Stats:    st,
	}
	if err := ctx.loadLastSync(r.Context(), &server.API); err != nil {
		logger.Debug().Err(err).Msg("LoadLastSync")
	}

	ctx.setCSP(w)
	w.Header().Add("Content-Type", "text/html")
	err = apiServerTemplate.ExecuteTemplate(w, "stats.html", ctx)
	logger.Debug().Err(err).Msg("ExecuteTemplate")
}

type aboutContext struct {
	globalContext

	Notices string
}

func (server *Server) HandleAbout(english bool, w http.ResponseWriter, r *http.Request) {
	logger := server.Logger.With().Str("route", "HandleAbout").Logger()

	ctx := aboutContext{
		globalContext: globalContext{
			English:            english,
			requestURI:         r.URL.RequestURI(),
			legal:              server.Legal,
			DummyBannerEnabled: server.DummyBannerEnabled,
		},
		Notices: legal.Notices,
	}
	if err := ctx.loadLastSync(r.Context(), &server.API); err != nil {
		logger.Debug().Err(err).Msg("LoadLastSync")
	}

	ctx.setCSP(w)
	w.Header().Add("Content-Type", "text/html")
	err := apiServerTemplate.ExecuteTemplate(w, "about.html", ctx)
	logger.Debug().Err(err).Msg("ExecuteTemplate")
}
