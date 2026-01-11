package logger

import (
	"os"
	"time"

	"github.com/conceptcodes/fragment-go/config"
	"github.com/conceptcodes/fragment-go/internal/constants"

	"github.com/rs/zerolog"
)

var (
	log *zerolog.Logger
)

func NewLogger(cfg *config.Config) zerolog.Logger {
	output := zerolog.ConsoleWriter{
		Out: os.Stdout,
		FormatTimestamp: func(i interface{}) string {
			parse, err := time.Parse(time.RFC3339, i.(string))
			if err != nil {
				log.Error().Err(err).Msg("Failed to parse timestamp")
				return i.(string)
			}
			return parse.Format(constants.TimeFormat)
		},
	}

	return zerolog.New(output).With().
		Timestamp().
		Str("service", "fragment").
		Str("environment", cfg.Env).
		Logger()
}
