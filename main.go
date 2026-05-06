package main

import (
	"context"
	"os"

	"github.com/conceptcodes/fragment-go/cmd/server"
	"github.com/conceptcodes/fragment-go/config"
	"github.com/conceptcodes/fragment-go/internal/redis"
	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/conceptcodes/fragment-go/pkg/logger"
	db "github.com/conceptcodes/fragment-go/pkg/storage/postgres"
)

func main() {
	ctx := context.Background()
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}
	logger := logger.NewLogger(cfg)

	dbClient := db.New(&logger, cfg)
	gormDB, err := dbClient.Connect()

	if err != nil {
		logger.Panic().Err(err).Msg("Failed to connect to database")
		return
	}

	if err := dbClient.Migrate(gormDB); err != nil {
		logger.Panic().Err(err).Msg("Failed to migrate database")
		return
	}

	eventLogRepo := repository.NewEventLogRepository(gormDB)
	sessionRepo := repository.NewSessionRepository(gormDB)
	chatRepo := repository.NewChatRepository(gormDB)
	codeVersionRepo := repository.NewCodeVersionRepository(gormDB)
	terminalCmdRepo := repository.NewTerminalCommandRepository(gormDB)
	fileTreeRepo := repository.NewFileTreeRepository(gormDB)
	ideStateRepo := repository.NewIDEStateRepository(gormDB)
	adminRepo := repository.NewAdminRepository(gormDB)
	blockedIPRepo := repository.NewBlockedIPRepository(gormDB)

	var redisClient *redis.Client
	if os.Getenv("REDIS_URL") != "" {
		var err error
		redisClient, err = redis.NewClient(&logger)
		if err != nil {
			logger.Warn().Err(err).Msg("Failed to initialize Redis, proceeding without Redis")
			redisClient = nil
		}
	}

	apiServer := server.NewApi(
		cfg,
		&logger,
		gormDB,
		sessionRepo,
		chatRepo,
		codeVersionRepo,
		terminalCmdRepo,
		fileTreeRepo,
		ideStateRepo,
		eventLogRepo,
		adminRepo,
		blockedIPRepo,
		ctx,
	)

	apiServer.SetRedisClient(redisClient)

	if err := apiServer.Start(); err != nil {
		logger.Panic().Err(err).Msg("Failed to start API server")
		return
	}

	logger.Info().Msgf("Server started on port %s", cfg.Port)
}
