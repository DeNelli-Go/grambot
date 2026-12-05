// Grambot is a group management bot for Telegram, in the spirit of the
// classic tgbot, built directly on MTProto with go-gram: no Bot API server.
//
//	export GRAMBOT_API_ID=123456 GRAMBOT_API_HASH=abcdef... GRAMBOT_BOT_TOKEN=123:ABC...
//	grambot
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/shamilhabeebnelli/grambot/internal/core"
	"github.com/shamilhabeebnelli/grambot/internal/modules"
	"github.com/shamilhabeebnelli/grambot/internal/store"
)

func main() {
	apiID, _ := strconv.Atoi(os.Getenv("GRAMBOT_API_ID"))
	if apiID == 0 || os.Getenv("GRAMBOT_API_HASH") == "" || os.Getenv("GRAMBOT_BOT_TOKEN") == "" {
		log.Fatal("set GRAMBOT_API_ID, GRAMBOT_API_HASH and GRAMBOT_BOT_TOKEN")
	}
	sf := os.Getenv("GRAMBOT_SESSION")
	if sf == "" {
		sf = "grambot.session"
	}
	db := os.Getenv("GRAMBOT_DB")
	if db == "" {
		db = "grambot.json"
	}

	var st *store.Store
	var err error
	if dsn := os.Getenv("GRAMBOT_DATABASE_URL"); dsn != "" {
		// Postgres (Neon). The JSON file at db is imported once if the database is empty.
		st, err = store.OpenPostgres(dsn, db)
		log.Print("storage: postgres")
	} else {
		st, err = store.Open(db)
		log.Print("storage: json file ", db)
	}
	if err != nil {
		log.Fatal(err)
	}
	b, err := core.New(core.Config{
		APIID:             apiID,
		APIHash:           os.Getenv("GRAMBOT_API_HASH"),
		Token:             os.Getenv("GRAMBOT_BOT_TOKEN"),
		SessionFile:       sf,
		SessionPassphrase: os.Getenv("GRAMBOT_SESSION_PASSPHRASE"),
		Store:             st,
		Owners:            owners(os.Getenv("GRAMBOT_OWNERS")),
	})
	if err != nil {
		log.Fatal(err)
	}
	modules.Register(b)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if port := os.Getenv("PORT"); port != "" {
		go func() {
			if err := serveHealth(ctx, ":"+port); err != nil {
				log.Printf("health endpoint: %v", err)
			}
		}()
	}
	log.Printf("grambot is up as @%s", b.Me().Username)
	if err := b.Run(ctx); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}

func owners(s string) map[int64]bool {
	out := map[int64]bool{}
	for _, f := range strings.Split(s, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(f), 10, 64); err == nil && id != 0 {
			out[id] = true
		}
	}
	return out
}
