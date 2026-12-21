package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	_ "modernc.org/sqlite"
	_ "github.com/gotd/td/telegram"
	_ "github.com/go-telegram/bot"
	_ "github.com/google/uuid"
	"github.com/joho/godotenv"

	"github.com/goads/tgads/internal/behavior"
	"github.com/goads/tgads/internal/bot"
	"github.com/goads/tgads/internal/config"
	"github.com/goads/tgads/internal/db"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("⚠️  .env: %v", err)
	}
	if err := config.Init(); err != nil {
		log.Fatalf("❌ config: %v", err)
	}
	if err := db.Init(config.DataDir()); err != nil {
		log.Fatalf("❌ db: %v", err)
	}
	defer db.Close()
	db.StartBatchWriter()

	if err := behavior.Seed(); err != nil {
		log.Fatalf("❌ seed behavior: %v", err)
	}

	log.Println("✅ tgads bot — starting")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := bot.Run(ctx); err != nil {
		log.Fatalf("❌ bot: %v", err)
	}
	log.Println("🤖 Bot stopped")
}
