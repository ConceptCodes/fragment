package db

import (
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/conceptcodes/fragment-go/config"
	"github.com/conceptcodes/fragment-go/internal/constants"
	"github.com/conceptcodes/fragment-go/internal/models"
)

type PostgresClient struct {
	cfg *config.Config
	log *zerolog.Logger
}

func New(log *zerolog.Logger, cfg *config.Config) *PostgresClient {
	return &PostgresClient{
		cfg: cfg,
		log: log,
	}
}

func (p *PostgresClient) Connect() (*gorm.DB, error) {
	client, err := gorm.Open(postgres.New(postgres.Config{
		DSN: fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
			p.cfg.DBHost,
			p.cfg.DBUser,
			p.cfg.DBPassword,
			p.cfg.DBName,
			p.cfg.DBPort,
			p.cfg.DBSSLMode,
		),
	}), &gorm.Config{
		Logger: logger.New(
			p.log,
			logger.Config{
				LogLevel:             logger.Info,
				Colorful:             p.cfg.Env == constants.LocalEnv,
				ParameterizedQueries: true,
			},
		),
	})

	if err != nil {
		p.log.Error().Err(err).Msg("Failed to connect to database")
		return nil, err
	}

	// Configure the underlying connection pool.
	sqlDB, err := client.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	p.log.Debug().Msg("Connected to DB")

	return client, nil
}

func (p *PostgresClient) Migrate(db *gorm.DB) error {
	if p.cfg.Env == constants.ProdEnv {
		p.log.Info().Msg("Skipping AutoMigrate in production; apply schema changes via the migrations tool before deploying")
		return nil
	}

	return db.AutoMigrate(
		&models.Session{},
		&models.Event{},
		&models.Message{},
		&models.ExecutionLog{},
		&models.ChatMessage{},
		&models.CodeVersion{},
		&models.TerminalCommand{},
		&models.FileTreeNode{},
		&models.IDEState{},
		&models.AdminUser{},
		&models.BlockedIP{},
	)
}
