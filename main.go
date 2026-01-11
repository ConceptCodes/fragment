package main

import (
	"context"

	"github.com/conceptcodes/fragment-go/cmd/api"
	"github.com/conceptcodes/fragment-go/config"
	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/conceptcodes/fragment-go/pkg/logger"
	db "github.com/conceptcodes/fragment-go/pkg/storage/postgres"
)

func main() {
	ctx := context.Background()
	cfg := config.LoadConfig()
	logger := logger.NewLogger(cfg)

	db, err := db.New(&logger, cfg).Connect()

	if err != nil {
		logger.Panic().Err(err).Msg("Failed to connect to database")
		return
	}

	eventLogRepo := repository.NewEventLogRepository(db)

	apiServer := api.NewApi(
		cfg,
		&logger,
		db,
		eventLogRepo,
		ctx,
	)

	if err := apiServer.Start(); err != nil {
		logger.Panic().Err(err).Msg("Failed to start API server")
		return
	}

	logger.Info().Msgf("Server started on port %s", cfg.Port)
}
