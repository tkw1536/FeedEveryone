//spellchecker:words feedeveryone
package feedeveryone_test

//spellchecker:words embed encoding json http httptest reflect regexp strings testing github glebarez sqlite zerolog feedeveryone internal export ltime gorm
import (
	"embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/rs/zerolog"
	"go.tkw01536.de/feedeveryone"
	"go.tkw01536.de/feedeveryone/internal/export"
	"go.tkw01536.de/feedeveryone/internal/ltime"
	"gorm.io/gorm"
)

//go:embed testdata/*.json
var testdataFS embed.FS

var cspNoncePattern = regexp.MustCompile(`script-src 'nonce-[A-Za-z0-9+/]+'; style-src 'nonce-[A-Za-z0-9+/]+'`)

func mustLoadJSON(t *testing.T, name string) any {
	t.Helper()

	data, err := testdataFS.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("failed to read testdata/%s: %v", name, err)
	}
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("invalid json in testdata/%s: %v", name, err)
	}
	return v
}

func newDummyServer(t *testing.T, withExport bool) *feedeveryone.Server {
	t.Helper()

	logger := zerolog.Nop()
	db, err := feedeveryone.OpenDummyDB(t.Context(), &logger)
	if err != nil {
		t.Fatalf("failed to open dummy db: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to access sql.DB: %v", err)
	}
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	var copier func(w http.ResponseWriter, r *http.Request) error
	if withExport {
		var closeFn func() error
		copier, closeFn = export.NewExporter(t.Context(), &logger, sqlDB, "SELECT MAX(stop) FROM sync_events")
		t.Cleanup(func() {
			if err := closeFn(); err != nil {
				t.Errorf("closeFn failed: %v", err)
			}
		})
	}

	return &feedeveryone.Server{
		Logger: &logger,
		API: feedeveryone.API{
			DB:     db,
			Copier: copier,
			Now:    feedeveryone.DummyToday,
		},
		Legal: feedeveryone.ServerLegal{
			DEString: "Demo",
			ENString: "Demo",
		},
	}
}

func newEmptyServer(t *testing.T) *feedeveryone.Server {
	t.Helper()

	logger := zerolog.Nop()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open empty db: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to access sql.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	if err := db.WithContext(t.Context()).AutoMigrate(&feedeveryone.MenuItem{}, &feedeveryone.SyncEvent{}); err != nil {
		t.Fatalf("failed to migrate empty db: %v", err)
	}

	return &feedeveryone.Server{
		Logger: &logger,
		API: feedeveryone.API{
			DB:  db,
			Now: feedeveryone.DummyToday,
		},
	}
}

func TestServer_APIEndpoints(t *testing.T) {
	t.Parallel()

	srv := newDummyServer(t, false)
	seededDay := feedeveryone.DummyToday().String()

	tests := []struct {
		name         string
		path         string
		wantStatus   int
		wantCT       string
		wantJSONFile string
	}{
		{name: "openapi.json", path: "/api/openapi.json", wantStatus: http.StatusOK, wantCT: "application/json"},
		{name: "healthcheck", path: "/api/v1/healthcheck", wantStatus: http.StatusOK, wantCT: "application/json", wantJSONFile: "healthcheck.json"},
		{name: "sync", path: "/api/v1/sync", wantStatus: http.StatusOK, wantCT: "application/json", wantJSONFile: "sync.json"},
		{name: "locations", path: "/api/v1/locations", wantStatus: http.StatusOK, wantCT: "application/json", wantJSONFile: "locations.json"},
		{name: "annotations", path: "/api/v1/annotations", wantStatus: http.StatusOK, wantCT: "application/json"},
		{name: "menu days default", path: "/api/v1/menu/mensa-sued", wantStatus: http.StatusOK, wantCT: "application/json", wantJSONFile: "menu_days_sued.json"},
		{name: "menu days clamped high", path: "/api/v1/menu/mensa-sued?from=1738537200&days=999", wantStatus: http.StatusOK, wantCT: "application/json", wantJSONFile: "menu_days_sued_all.json"},
		{name: "menu days clamped low", path: "/api/v1/menu/mensa-sued?from=1744840800&days=0", wantStatus: http.StatusOK, wantCT: "application/json", wantJSONFile: "menu_days_sued_one.json"},
		{name: "menu days empty known location", path: "/api/v1/menu/cafeteria-chemikum", wantStatus: http.StatusNotFound, wantCT: "application/json"},
		{name: "menu days unknown location", path: "/api/v1/menu/does-not-exist", wantStatus: http.StatusNotFound, wantCT: "application/json"},
		{name: "menu day seeded", path: "/api/v1/menu/mensa-sued/" + seededDay, wantStatus: http.StatusOK, wantCT: "application/json", wantJSONFile: "menu_day_sued.json"},
		{name: "menu day missing date", path: "/api/v1/menu/mensa-sued/2020-01-01", wantStatus: http.StatusNotFound, wantCT: "application/json"},
		{name: "menu day malformed date", path: "/api/v1/menu/mensa-sued/not-a-date", wantStatus: http.StatusNotFound, wantCT: "application/json"},
		{name: "menu day empty known location", path: "/api/v1/menu/cafeteria-chemikum/" + seededDay, wantStatus: http.StatusNotFound, wantCT: "application/json"},
		{name: "menu day unknown location", path: "/api/v1/menu/does-not-exist/" + seededDay, wantStatus: http.StatusNotFound, wantCT: "application/json"},
		{name: "stats seeded location", path: "/api/v1/stats/mensa-sued", wantStatus: http.StatusOK, wantCT: "application/json", wantJSONFile: "stats_sued.json"},
		{name: "stats empty known location", path: "/api/v1/stats/cafeteria-chemikum", wantStatus: http.StatusNotFound, wantCT: "application/json"},
		{name: "stats unknown location", path: "/api/v1/stats/does-not-exist", wantStatus: http.StatusNotFound, wantCT: "application/json"},
		{name: "sqlite export disabled", path: "/api/v1/sqlite", wantStatus: http.StatusNotFound, wantCT: "application/json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("GET %s: status = %d, want %d (body: %s)", tt.path, rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantCT != "" && !strings.HasPrefix(rec.Header().Get("Content-Type"), tt.wantCT) {
				t.Fatalf("GET %s: Content-Type = %q, want prefix %q", tt.path, rec.Header().Get("Content-Type"), tt.wantCT)
			}
			if tt.wantJSONFile != "" {
				var got any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("GET %s: invalid json: %v", tt.path, err)
				}
				want := mustLoadJSON(t, tt.wantJSONFile)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("GET %s: json mismatch against testdata/%s\ngot:  %#v\nwant: %#v", tt.path, tt.wantJSONFile, got, want)
				}
			}
		})
	}
}

func TestServer_SQLiteExportEnabled(t *testing.T) {
	t.Parallel()

	srv := newDummyServer(t, true)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/sqlite", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/x-sqlite3" {
		t.Fatalf("Content-Type = %q, want application/x-sqlite3", ct)
	}
}

func TestServer_HTMLAndCSPRoutes(t *testing.T) {
	t.Parallel()

	srv := newDummyServer(t, false)
	seededDay := feedeveryone.DummyToday().String()

	tests := []struct {
		name         string
		path         string
		acceptLang   string
		wantStatus   int
		wantLocation string
		wantCSP      bool
	}{
		{name: "root redirects en", path: "/", acceptLang: "en", wantStatus: http.StatusTemporaryRedirect, wantLocation: "/en/"},
		{name: "root redirects de", path: "/", acceptLang: "de", wantStatus: http.StatusTemporaryRedirect, wantLocation: "/de/"},
		{name: "unknown root path", path: "/unknown-path", wantStatus: http.StatusNotFound},
		{name: "index en", path: "/en/", wantStatus: http.StatusOK, wantCSP: true},
		{name: "index de", path: "/de/", wantStatus: http.StatusOK, wantCSP: true},
		{name: "about en", path: "/en/about", wantStatus: http.StatusOK, wantCSP: true},
		{name: "about de", path: "/de/about", wantStatus: http.StatusOK, wantCSP: true},
		{name: "menu latest en", path: "/en/mensa-sued/", wantStatus: http.StatusOK, wantCSP: true},
		{name: "menu latest de", path: "/de/mensa-sued/", wantStatus: http.StatusOK, wantCSP: true},
		{name: "menu seeded day", path: "/en/mensa-sued/" + seededDay, wantStatus: http.StatusOK, wantCSP: true},
		{name: "menu missing day returns 200", path: "/en/mensa-sued/2020-01-01", wantStatus: http.StatusOK, wantCSP: true},
		{name: "known empty location returns 200", path: "/en/cafeteria-chemikum/", wantStatus: http.StatusOK, wantCSP: true},
		{name: "unknown location returns 404", path: "/en/does-not-exist/", wantStatus: http.StatusNotFound},
		{name: "unknown location day returns 404", path: "/en/does-not-exist/" + seededDay, wantStatus: http.StatusNotFound},
		{name: "stats en", path: "/en/stats/mensa-sued", wantStatus: http.StatusOK, wantCSP: true},
		{name: "stats de", path: "/de/stats/mensa-sued", wantStatus: http.StatusOK, wantCSP: true},
		{name: "stats empty known location returns 404", path: "/en/stats/cafeteria-chemikum", wantStatus: http.StatusNotFound},
		{name: "stats unknown location returns 404", path: "/en/stats/does-not-exist", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil)
			if tt.acceptLang != "" {
				req.Header.Set("Accept-Language", tt.acceptLang)
			}
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("GET %s: status = %d, want %d", tt.path, rec.Code, tt.wantStatus)
			}
			if tt.wantLocation != "" && rec.Header().Get("Location") != tt.wantLocation {
				t.Fatalf("GET %s: Location = %q, want %q", tt.path, rec.Header().Get("Location"), tt.wantLocation)
			}
			if tt.wantCSP {
				csp := rec.Header().Get("Content-Security-Policy")
				if !cspNoncePattern.MatchString(csp) {
					t.Fatalf("GET %s: missing nonce CSP header, got %q", tt.path, csp)
				}
			}
		})
	}
}

func TestServer_EmptyDB(t *testing.T) {
	t.Parallel()

	srv := newEmptyServer(t)

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "index en empty", path: "/en/", wantStatus: http.StatusOK},
		{name: "index de empty", path: "/de/", wantStatus: http.StatusOK},
		{name: "known location empty", path: "/en/mensa-sued/", wantStatus: http.StatusOK},
		{name: "api healthcheck", path: "/api/v1/healthcheck", wantStatus: http.StatusOK},
		{name: "api sync error", path: "/api/v1/sync", wantStatus: http.StatusInternalServerError},
		{name: "api locations error", path: "/api/v1/locations", wantStatus: http.StatusInternalServerError},
		{name: "api menu days empty returns 404", path: "/api/v1/menu/mensa-sued", wantStatus: http.StatusNotFound},
		{name: "api menu unknown", path: "/api/v1/menu/does-not-exist", wantStatus: http.StatusNotFound},
		{name: "api stats unknown", path: "/api/v1/stats/does-not-exist", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("GET %s: status = %d, want %d (body: %s)", tt.path, rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestServer_ManifestAndIcons(t *testing.T) {
	t.Parallel()

	srv := newDummyServer(t, false)

	// Verify /en/ references a manifest link and fetches cleanly.
	indexReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/en/", nil)
	indexRec := httptest.NewRecorder()
	srv.ServeHTTP(indexRec, indexReq)
	if indexRec.Code != http.StatusOK {
		t.Fatalf("GET /en/: status = %d, want %d", indexRec.Code, http.StatusOK)
	}
	if csp := indexRec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "manifest-src 'self'") {
		t.Fatalf("GET /en/: CSP missing manifest-src 'self', got %q", csp)
	}

	manifestMatch := regexp.MustCompile(`<link rel="manifest" href="(/manifest-[0-9a-f]+\.webmanifest)">`).FindStringSubmatch(indexRec.Body.String())
	if len(manifestMatch) != 2 {
		t.Fatalf("GET /en/: missing manifest link tag")
	}
	manifestURL := manifestMatch[1]

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, manifestURL, nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want %d", manifestURL, rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/manifest+json") {
		t.Fatalf("GET %s: Content-Type = %q, want prefix application/manifest+json", manifestURL, ct)
	}

	var manifest struct {
		Name  string `json:"name"`
		Icons []struct {
			Src   string `json:"src"`
			Sizes string `json:"sizes"`
			Type  string `json:"type"`
		} `json:"icons"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &manifest); err != nil {
		t.Fatalf("GET %s: invalid json: %v", manifestURL, err)
	}
	if manifest.Name != "FeedEveryone" {
		t.Fatalf("manifest.name = %q, want FeedEveryone", manifest.Name)
	}
	if len(manifest.Icons) != 3 {
		t.Fatalf("len(manifest.icons) = %d, want 3", len(manifest.Icons))
	}

	for _, icon := range manifest.Icons {
		iconReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, icon.Src, nil)
		iconRec := httptest.NewRecorder()
		srv.ServeHTTP(iconRec, iconReq)
		if iconRec.Code != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want %d", icon.Src, iconRec.Code, http.StatusOK)
		}
		if ct := iconRec.Header().Get("Content-Type"); !strings.HasPrefix(ct, icon.Type) {
			t.Fatalf("GET %s: Content-Type = %q, want prefix %q", icon.Src, ct, icon.Type)
		}
	}
}

func TestDummyToday(t *testing.T) {
	t.Parallel()

	want := ltime.ParseDay(feedeveryone.DummySyncStop).Normalize()
	if got := feedeveryone.DummyToday(); got != want {
		t.Fatalf("DummyToday() = %v, want %v", got, want)
	}
}
