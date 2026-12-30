//spellchecker:words main
package main

//spellchecker:words context signal time github glebarez sqlite zerolog feedeveryone gorm
import (
	"context"
	"os"
	"os/signal"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/rs/zerolog"
	"go.tkw01536.de/feedeveryone"
	"gorm.io/gorm"
)

var globalContext context.Context

func init() {
	globalContext, _ = signal.NotifyContext(context.Background(), os.Interrupt)
}

func main() {
	if len(os.Args) != 2 {
		panic("Usage: cmd/sync <path-to-db>")
	}

	output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.Stamp}
	log := zerolog.New(output).With().Timestamp().Logger()

	// open the database
	db, err := gorm.Open(sqlite.Open(os.Args[1]), &gorm.Config{})
	log.Err(err).Msg("opening database")
	if err != nil {
		panic(err)
	}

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
	}

	// do the migration
	{
		err := db.AutoMigrate(&feedeveryone.MenuItem{}, &feedeveryone.SyncEvent{})
		log.Err(err).Msg("migrating database")
		if err != nil {
			panic(err)
		}
	}

	// fetch all the items
	{
		failed := feedeveryone.FetchAndSyncAll(globalContext, &log, db)
		if failed {
			panic("failed to sync all locations")
		}
	}
}
