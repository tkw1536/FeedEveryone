//spellchecker:words feedeveryone
package feedeveryone

//spellchecker:words context http time github zerolog feedeveryone internal location plan gorm
import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"go.tkw01536.de/feedeveryone/internal/location"
	"go.tkw01536.de/feedeveryone/internal/plan"
	"gorm.io/gorm"
)

// FetchAndSyncAll fetches and syncs all items into the database.
// It then updates computed fields.
// Returns a boolean indicating failure.
func FetchAndSyncAll(ctx context.Context, logger *zerolog.Logger, db *gorm.DB) (failed bool) {
	var se SyncEvent
	se.Begin()
	defer func() {
		se.Finish()

		res := se.Store(ctx, db)
		logger.Err(res).Msg("logging sync event")
	}()

	for _, loc := range location.Locations() {
		if FetchAndSync(ctx, logger, db, loc) != nil {
			failed = true
		}
	}

	if err := RefreshComputedFields(ctx, logger, db); err != nil {
		failed = true
	}

	return failed
}

// FetchAndSync is like calling Fetch() and then Sync() for the given location.
func FetchAndSync(ctx context.Context, logger *zerolog.Logger, db *gorm.DB, loc location.Location) error {
	return fetchAndSync(ctx, logger, db, http.DefaultClient, loc)
}

func fetchAndSync(ctx context.Context, logger *zerolog.Logger, db *gorm.DB, client plan.ClientLike, loc location.Location) error {
	german, err := plan.Fetch(ctx, client, loc, false)
	logger.Err(err).Str("location", string(loc)).Bool("english", false).Msg("fetching data")
	if err != nil {
		return fmt.Errorf("failed to fetch german plan for %s: %w", loc, err)
	}

	english, err := plan.Fetch(ctx, client, loc, true)
	logger.Err(err).Str("location", string(loc)).Bool("english", true).Msg("fetching data")
	if err != nil {
		return fmt.Errorf("failed to fetch english plan for %s: %w", loc, err)
	}

	return Sync(logger, db, german, english)
}

// Sync synchronizes the given german and english plans into the database
// Any previous content for the existing days and locations is erased.
func Sync(logger *zerolog.Logger, db *gorm.DB, german, english plan.Plan) error {
	if err := db.Transaction(func(tx *gorm.DB) error {
		location, timestamps, items := Merge(logger, german, english)
		times := make([]time.Time, len(timestamps))
		for i, day := range timestamps {
			times[i] = day.Time()
		}

		// delete existing items
		{
			res := tx.
				Where("Day IN ? AND Location = ?", timestamps, location).
				Delete(&MenuItem{})

			logger.Err(res.Error).Int64("count", res.RowsAffected).Str("location", string(location)).Times("timestamps", times).Msg("cleared previous entries")
			if res.Error != nil {
				return res.Error
			}
		}

		if len(items) == 0 {
			logger.Info().Str("location", string(location)).Times("timestamps", times).Msg("no new rows found")
			return nil
		}
		{
			res := tx.Model(&MenuItem{}).Create(&items)
			logger.Err(res.Error).Int64("count", res.RowsAffected).Str("location", string(location)).Times("timestamps", times).Msg("inserted new rows")
			if res.Error != nil {
				return res.Error
			}
		}
		return nil
	}); err != nil {
		return fmt.Errorf("failed to sync transaction: %w", err)
	}
	return nil
}

// RefreshComputedFields refreshes all computed fields in the database.
func RefreshComputedFields(ctx context.Context, logger *zerolog.Logger, db *gorm.DB) error {
	pageSize := 100

	if err := db.Transaction(func(tx *gorm.DB) error {
		var items []MenuItem

		res := tx.Model(MenuItem{}).FindInBatches(&items, pageSize, func(tx *gorm.DB, batch int) error {
			for i := range items {
				items[i].UpdateComputedFields(logger)
			}

			res := tx.Save(&items)
			logger.Debug().Err(res.Error).Int("batch", batch).Int("count", len(items)).Msg("refreshing computed fields batch")
			return res.Error
		})
		logger.Info().Err(res.Error).Int("rowsAffected", int(res.RowsAffected)).Msg("refreshed computed fields")
		return res.Error
	}); err != nil {
		return fmt.Errorf("failed to refresh computed fields: %w", err)
	}
	return nil
}
