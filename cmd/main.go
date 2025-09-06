package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/joho/godotenv/autoload"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/valentineejk/erc20-indexer/config"
	"github.com/valentineejk/erc20-indexer/internal/handler"
	"github.com/valentineejk/erc20-indexer/internal/indexer"
	"github.com/valentineejk/erc20-indexer/internal/repository/database"
)

func main() {

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("failed to load config: %v\n", err)
		return
	}

	log.Info().Msgf("config: %+v", cfg)
	db, err := pgxpool.New(ctx, cfg.DB)
	if err != nil {
		fmt.Printf("failed to connect to pg: %v\n", err)
		return
	}
	defer db.Close()

	// repo := memory.New()
	repo := database.NewRepository(db)
	indexer := indexer.New(cfg, repo)
	handlr := handler.NewHandler(repo)

	go func() {
		http.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
			events, err := handlr.LastEvents(r.Context(), 10)
			if err != nil {
				log.Error().Err(err).Msg("failed to handle events")
			}

			json.NewEncoder(w).Encode(events)
		})
		log.Info().Msg("starting HTTP server")
		http.ListenAndServe(":8080", nil)
	}()

	log.Info().Msg("starting indexer")

	if err := indexer.StartIndexer(ctx); err != nil {
		log.Error().Err(err).Msg("failed to start indexer")
	}

	log.Info().Msg("indexer stopped")

}
