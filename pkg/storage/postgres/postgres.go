package db

import (
	"fmt"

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
		DSN: fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
			p.cfg.DBHost,
			p.cfg.DBUser,
			p.cfg.DBPassword,
			p.cfg.DBName,
			p.cfg.DBPort,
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
		p.log.Fatal().Msgf("Failed to connect to database: %v", err)
	}
	p.log.Debug().Msg("Connected to DB")

	return client, nil
}

func (p *PostgresClient) Migrate(db *gorm.DB) error {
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
	)
}
