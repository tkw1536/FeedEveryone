//spellchecker:words feedeveryone
package feedeveryone

//spellchecker:words encoding json http strconv github swaggest swgui feedeveryone internal annotations location ltime embed
import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/swaggest/swgui/v5emb"
	"go.tkw01536.de/feedeveryone/internal/annotations"
	"go.tkw01536.de/feedeveryone/internal/location"
	"go.tkw01536.de/feedeveryone/internal/ltime"

	_ "embed"
)

//go:embed openapi.json
var openAPIJSON []byte

// registerAPIRoutes registers API routes to the server mux.
func (server *Server) registerAPIRoutes() {
	// api + documentation
	server.mux.Handle("GET /api/", v5emb.NewHandler("FeedEveryone API", "/api/openapi.json", "/api/"))
	server.mux.HandleFunc("GET /api/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write(openAPIJSON); err != nil {
			server.Logger.Err(err).Msg("failed to write openapi.json")
		}
	})

	// api endpoints
	server.mux.HandleFunc("GET /api/v1/healthcheck", server.handleAPIHealth)
	server.mux.HandleFunc("GET /api/v1/sync", server.handleAPISync)
	server.mux.HandleFunc("GET /api/v1/locations", server.handleAPILocations)
	server.mux.HandleFunc("GET /api/v1/annotations", server.handleAPIAnnotations)
	server.mux.HandleFunc("GET /api/v1/stats/{location}", server.handleAPIStats)
	server.mux.HandleFunc("GET /api/v1/menu/{location}", server.handleAPIMenuDays)
	server.mux.HandleFunc("GET /api/v1/menu/{location}/{day}", server.handleAPIMenu)
	server.mux.HandleFunc("GET /api/v1/sqlite", server.handleAPIsqlite)
}

const notFoundError = `{"status":"Not Found"}`

// handleNotFound sends a not found response to the caller.
func (server *Server) handleNotFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	if _, err := w.Write([]byte(notFoundError)); err != nil {
		server.Logger.Err(err).Msg("failed to write not found response")
	}
}

const (
	internalServerError = `{"status":"Internal Server Error"}`
	statusHealthy       = `{"status":"healthy"}`
)

// handleInternalServerError sends an internal server error.
func (server *Server) handleInternalServerError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	if _, err := w.Write([]byte(internalServerError)); err != nil {
		server.Logger.Err(err).Msg("failed to write internal server error response")
	}
}

func (server *Server) handleAPIHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	db, err := server.API.DB.DB()
	if err != nil || db.PingContext(r.Context()) != nil {
		w.WriteHeader(http.StatusInternalServerError)
		if _, err := w.Write([]byte(internalServerError)); err != nil {
			server.Logger.Err(err).Msg("failed to write health error response")
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(statusHealthy)); err != nil {
		server.Logger.Err(err).Msg("failed to write health response")
	}
}

func (server *Server) handleAPISync(w http.ResponseWriter, r *http.Request) {
	logger := server.Logger.With().Str("route", "API.Sync").Logger()

	// fetch all the items
	sync, err := server.API.LastSync(r.Context())
	logger.Trace().Err(err).Msg("API.Sync")

	if err != nil {
		server.handleInternalServerError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(sync); err != nil {
		logger.Err(err).Msg("failed to encode response")
	}
}

func (server *Server) handleAPILocations(w http.ResponseWriter, r *http.Request) {
	logger := server.Logger.With().Str("route", "API.Locations").Logger()

	// fetch all the items
	results, err := server.API.Locations()
	logger.Trace().Err(err).Msg("API.Locations")

	if err != nil || len(results) == 0 {
		server.handleInternalServerError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil {
		logger.Err(err).Msg("failed to encode response")
	}
}

type annotationLabel struct {
	DE string `json:"DE"`
	EN string `json:"EN"`
}

type apiAnnotations struct {
	Additives         map[annotations.Additive]annotationLabel   `json:"Additives"`
	Allergens         map[annotations.Allergen]annotationLabel   `json:"Allergens"`
	Ingredients       map[annotations.Ingredient]annotationLabel `json:"Ingredients"`
	DietaryCategories map[DietaryCategory]annotationLabel        `json:"DietaryCategories"`
}

func (server *Server) handleAPIAnnotations(w http.ResponseWriter, r *http.Request) {
	additives := make(map[annotations.Additive]annotationLabel)
	for _, a := range annotations.Additives() {
		additives[a] = annotationLabel{DE: a.DEString(), EN: a.ENString()}
	}

	allergens := make(map[annotations.Allergen]annotationLabel)
	for _, a := range annotations.Allergens() {
		allergens[a] = annotationLabel{DE: a.DEString(), EN: a.ENString()}
	}

	ingredients := make(map[annotations.Ingredient]annotationLabel)
	for _, i := range annotations.Ingredients() {
		ingredients[i] = annotationLabel{DE: i.DEString(), EN: i.ENString()}
	}

	dietaryCategories := make(map[DietaryCategory]annotationLabel)
	for _, d := range DietaryCategories() {
		dietaryCategories[d] = annotationLabel{DE: d.DEString(), EN: d.ENString()}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(apiAnnotations{
		Additives:         additives,
		Allergens:         allergens,
		Ingredients:       ingredients,
		DietaryCategories: dietaryCategories,
	}); err != nil {
		server.Logger.Err(err).Msg("failed to encode response")
	}
}

func (server *Server) handleAPIMenuDays(w http.ResponseWriter, r *http.Request) {
	location := location.Location(r.PathValue("location"))

	logger := server.Logger.With().Str("route", "API.MenuDays").Str("location", string(location)).Logger()

	// get the day to start with
	from := ltime.ParseDay(r.URL.Query().Get("from"))
	if from == 0 {
		from = server.API.today().Add(-21) // default 21 days ago
	}

	count, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil {
		count = 28 // default to 28 days
	}

	// clamp to the range 1 ... 365
	if count < 1 {
		count = 1
	}
	if count > 365 {
		count = 365
	}

	results, err := server.API.Days(location, from, count)
	logger.Trace().Err(err).Msg("API.Days")

	// something went wrong
	if err != nil {
		server.handleInternalServerError(w)
		return
	}

	// check if the location exists
	if len(results) == 0 {
		exists, err := server.API.KnowsLocation(location)
		if err != nil {
			server.handleInternalServerError(w)
			return
		}

		if !exists {
			server.handleNotFound(w)
			return
		}
	}

	// send the response
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil {
		logger.Err(err).Msg("failed to encode response")
	}
}

func (server *Server) handleAPIMenu(w http.ResponseWriter, r *http.Request) {
	day := ltime.ParseDay(r.PathValue("day"))
	location := location.Location(r.PathValue("location"))

	logger := server.Logger.With().Str("route", "API.Menu").Str("location", string(location)).Stringer("day", day).Logger()

	results, err := server.API.MenuItems(location, day)
	logger.Trace().Err(err).Msg("API.MenuItems")

	if err != nil {
		server.handleInternalServerError(w)
		return
	}

	if len(results) == 0 {
		server.handleNotFound(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil {
		logger.Err(err).Msg("failed to encode response")
	}
}

func (server *Server) handleAPIStats(w http.ResponseWriter, r *http.Request) {
	loc := location.Location(r.PathValue("location"))

	logger := server.Logger.With().Str("route", "API.Stats").Str("location", string(loc)).Logger()

	exists, err := server.API.KnowsLocation(loc)
	logger.Trace().Err(err).Bool("exists", exists).Msg("API.KnowsLocation")
	if err != nil {
		server.handleInternalServerError(w)
		return
	}
	if !exists {
		server.handleNotFound(w)
		return
	}

	result, err := server.API.LocationStats(r.Context(), loc)
	logger.Trace().Err(err).Msg("API.LocationStats")
	if err != nil {
		server.handleInternalServerError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		logger.Err(err).Msg("failed to encode response")
	}
}

func (server *Server) handleAPIsqlite(w http.ResponseWriter, r *http.Request) {
	if server.API.Copier == nil {
		server.handleNotFound(w)
		return
	}

	logger := server.Logger.With().Str("route", "API.sqlite").Logger()

	err := server.API.Copier(w, r)
	logger.Trace().Err(err).Msg("API.sqlite")

	if err != nil {
		server.handleInternalServerError(w)
		return
	}
}
