//spellchecker:words feedeveryone
package feedeveryone

//spellchecker:words context github glebarez sqlite zerolog feedeveryone internal dummydata location ltime gorm
import (
	"context"
	"fmt"

	"github.com/glebarez/sqlite"
	"github.com/rs/zerolog"
	"go.tkw01536.de/feedeveryone/internal/dummydata"
	"go.tkw01536.de/feedeveryone/internal/location"
	"go.tkw01536.de/feedeveryone/internal/ltime"
	"gorm.io/gorm"
)

// DummySyncStop is the fixed Unix timestamp of the dummy dataset's SyncEvent.
const DummySyncStop int64 = 1744905600 // 2025-04-17T16:00:00Z

// DummyToday returns the fixed "today" matching the embedded XML fixtures.
func DummyToday() ltime.Day {
	return ltime.ParseDay(DummySyncStop).Normalize()
}

// OpenDummyDB opens an in-memory SQLite database, migrates it, and populates it
// by running the real fetchAndSync pipeline against internal/dummydata.
func OpenDummyDB(ctx context.Context, logger *zerolog.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to open in-memory database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to access sql.DB: %w", err)
	}
	// Plain :memory: creates a distinct DB per pooled connection.
	sqlDB.SetMaxOpenConns(1)

	if err := db.WithContext(ctx).AutoMigrate(&MenuItem{}, &SyncEvent{}); err != nil {
		return nil, fmt.Errorf("failed to migrate dummy database: %w", err)
	}

	client := dummydata.Client()
	for _, loc := range location.Locations() {
		if !loc.Description().Refactory {
			continue
		}
		if err := fetchAndSync(ctx, logger, db, client, loc); err != nil {
			return nil, fmt.Errorf("failed to sync dummy location %s: %w", loc, err)
		}
	}

	if err := RefreshComputedFields(ctx, logger, db); err != nil {
		return nil, err
	}

	syncEvent := SyncEvent{
		Start: DummySyncStop - 60,
		Stop:  DummySyncStop,
	}
	if err := db.WithContext(ctx).Create(&syncEvent).Error; err != nil {
		return nil, fmt.Errorf("failed to seed sync event: %w", err)
	}

	return db, nil
}
