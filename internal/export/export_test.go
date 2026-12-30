//spellchecker:words export
package export_test

//spellchecker:words context database errors http httptest path filepath sync testing github glebarez sqlite zerolog feedeveryone internal export
import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	_ "github.com/glebarez/go-sqlite"
	"github.com/rs/zerolog"
	"go.tkw01536.de/feedeveryone/internal/export"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.sqlite")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("failed to open sqlite db: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	const schema = `
		CREATE TABLE meta (id INTEGER PRIMARY KEY, version TEXT NOT NULL);
		CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
		INSERT INTO meta (id, version) VALUES (1, 'v1');
		INSERT INTO items (id, name) VALUES (1, 'schnitzel');
	`
	if _, err := db.ExecContext(t.Context(), schema); err != nil {
		t.Fatalf("failed to initialize schema: %v", err)
	}

	return db
}

func readSnapshotItems(t *testing.T, body []byte) []string {
	t.Helper()

	snapPath := filepath.Join(t.TempDir(), "snapshot.sqlite")
	if err := os.WriteFile(snapPath, body, 0o600); err != nil {
		t.Fatalf("failed to write snapshot: %v", err)
	}

	snapDB, err := sql.Open("sqlite", snapPath)
	if err != nil {
		t.Fatalf("failed to open snapshot: %v", err)
	}
	defer func() {
		_ = snapDB.Close()
	}()

	rows, err := snapDB.QueryContext(t.Context(), "SELECT name FROM items ORDER BY id")
	if err != nil {
		t.Fatalf("failed to query snapshot: %v", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var items []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("failed to scan row: %v", err)
		}
		items = append(items, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows error: %v", err)
	}

	return items
}

func TestExporter_WritesValidSQLiteSnapshot(t *testing.T) {
	t.Parallel()

	db := openTestDB(t)
	logger := zerolog.Nop()
	write, closeFn := export.NewExporter(t.Context(), &logger, db, "SELECT version FROM meta WHERE id = 1")
	t.Cleanup(func() {
		if err := closeFn(); err != nil {
			t.Errorf("closeFn failed: %v", err)
		}
	})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/sqlite", nil)
	rec := httptest.NewRecorder()
	if err := write(rec, req); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/x-sqlite3" {
		t.Fatalf("Content-Type = %q, want %q", ct, "application/x-sqlite3")
	}

	items := readSnapshotItems(t, rec.Body.Bytes())
	if len(items) != 1 || items[0] != "schnitzel" {
		t.Fatalf("items = %v, want [schnitzel]", items)
	}
}

func TestExporter_CacheReuseAndInvalidation(t *testing.T) {
	t.Parallel()

	db := openTestDB(t)
	logger := zerolog.Nop()
	write, closeFn := export.NewExporter(t.Context(), &logger, db, "SELECT version FROM meta WHERE id = 1")
	t.Cleanup(func() {
		if err := closeFn(); err != nil {
			t.Errorf("closeFn failed: %v", err)
		}
	})

	// First request creates the cached export.
	rec1 := httptest.NewRecorder()
	if err := write(rec1, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/sqlite", nil)); err != nil {
		t.Fatalf("first write failed: %v", err)
	}
	lastMod1 := rec1.Header().Get("Last-Modified")
	if lastMod1 == "" {
		t.Fatal("expected Last-Modified header on first response")
	}

	// Same version ID reuses the cached export and supports If-Modified-Since.
	req2 := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/sqlite", nil)
	req2.Header.Set("If-Modified-Since", lastMod1)
	rec2 := httptest.NewRecorder()
	if err := write(rec2, req2); err != nil {
		t.Fatalf("second write failed: %v", err)
	}
	if rec2.Code != http.StatusNotModified {
		t.Fatalf("status = %d, want %d", rec2.Code, http.StatusNotModified)
	}

	// Updating the version ID invalidates the cache and serves fresh rows.
	if _, err := db.ExecContext(t.Context(), "INSERT INTO items (id, name) VALUES (2, 'currywurst'); UPDATE meta SET version = 'v2' WHERE id = 1;"); err != nil {
		t.Fatalf("failed to update db: %v", err)
	}

	rec3 := httptest.NewRecorder()
	if err := write(rec3, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/sqlite", nil)); err != nil {
		t.Fatalf("third write failed: %v", err)
	}
	items := readSnapshotItems(t, rec3.Body.Bytes())
	if len(items) != 2 || items[0] != "schnitzel" || items[1] != "currywurst" {
		t.Fatalf("items = %v, want [schnitzel currywurst]", items)
	}
}

func TestExporter_CanceledContext(t *testing.T) {
	t.Parallel()

	db := openTestDB(t)
	logger := zerolog.Nop()
	ctx, cancel := context.WithCancel(t.Context())
	write, closeFn := export.NewExporter(ctx, &logger, db, "SELECT version FROM meta WHERE id = 1")
	t.Cleanup(func() {
		if err := closeFn(); err != nil {
			t.Errorf("closeFn failed: %v", err)
		}
	})

	cancel()

	rec := httptest.NewRecorder()
	err := write(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/sqlite", nil))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestExporter_ConcurrentRequests(t *testing.T) {
	t.Parallel()

	db := openTestDB(t)
	logger := zerolog.Nop()
	write, closeFn := export.NewExporter(t.Context(), &logger, db, "SELECT version FROM meta WHERE id = 1")
	t.Cleanup(func() {
		if err := closeFn(); err != nil {
			t.Errorf("closeFn failed: %v", err)
		}
	})

	const workers = 8
	bodies := make([][]byte, workers)
	statuses := make([]int, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	wg.Add(workers)

	reqCtx := t.Context()
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			rec := httptest.NewRecorder()
			errs[idx] = write(rec, httptest.NewRequestWithContext(reqCtx, http.MethodGet, "/api/v1/sqlite", nil))
			statuses[idx] = rec.Code
			bodies[idx] = rec.Body.Bytes()
		}(i)
	}

	wg.Wait()
	for i := range workers {
		if errs[i] != nil {
			t.Errorf("worker %d write failed: %v", i, errs[i])
			continue
		}
		if statuses[i] != http.StatusOK {
			t.Errorf("worker %d status = %d, want %d", i, statuses[i], http.StatusOK)
			continue
		}
		items := readSnapshotItems(t, bodies[i])
		if len(items) != 1 || items[0] != "schnitzel" {
			t.Errorf("worker %d items = %v, want [schnitzel]", i, items)
		}
	}
}
