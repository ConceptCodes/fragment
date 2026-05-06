package config

import (
	"fmt"
	"log"
	neturl "net/url"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Timeout int
	Host    string
	Port    string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	Capacity int

	Env string
}

func LoadConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	viper.SetDefault("TIMEOUT", 30)
	viper.SetDefault("HOST", "0.0.0.0")
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("ENV", "production")
	viper.SetDefault("CAPACITY", 10)
	viper.SetDefault("DB_SSL_MODE", "disable")

	viper.AutomaticEnv()

	config := &Config{
		Timeout: viper.GetInt("TIMEOUT"),
		Host:    viper.GetString("HOST"),
		Port:    viper.GetString("PORT"),

		Env: viper.GetString("ENV"),

		Capacity: viper.GetInt("CAPACITY"),

		DBHost:     viper.GetString("DB_HOST"),
		DBPort:     viper.GetString("DB_PORT"),
		DBUser:     viper.GetString("DB_USER"),
		DBPassword: viper.GetString("DB_PASSWORD"),
		DBName:     viper.GetString("DB_NAME"),
		DBSSLMode:  viper.GetString("DB_SSL_MODE"),
	}

	// Check for DATABASE_URL (Railway provides this)
	databaseURL := viper.GetString("DATABASE_URL")
	if databaseURL != "" {
		// Parse DATABASE_URL to extract connection parameters
		// Format: postgres://username:password@host:port/database?sslmode=require
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName, config.DBSSLMode = parseDatabaseURL(databaseURL)
	} else {
		// Check for Railway-specific PostgreSQL variables
		if viper.GetString("PGHOST") != "" {
			config.DBHost = viper.GetString("PGHOST")
		}
		if viper.GetString("PGPORT") != "" {
			config.DBPort = viper.GetString("PGPORT")
		}
		if viper.GetString("PGUSER") != "" {
			config.DBUser = viper.GetString("PGUSER")
		}
		if viper.GetString("PGPASSWORD") != "" {
			config.DBPassword = viper.GetString("PGPASSWORD")
		}
		if viper.GetString("PGDATABASE") != "" {
			config.DBName = viper.GetString("PGDATABASE")
		}
		// Railway requires SSL for PostgreSQL
		if config.Env == "production" {
			config.DBSSLMode = "require"
		}
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return config, nil
}

func parseDatabaseURL(databaseURL string) (host, port, user, password, dbname, sslmode string) {
	parsed, err := neturl.Parse(databaseURL)
	if err != nil {
		return "", "", "", "", "", ""
	}

	if parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		return "", "", "", "", "", ""
	}

	host = parsed.Hostname()
	port = parsed.Port()
	if port == "" {
		port = "5432"
	}

	if parsed.User != nil {
		user = parsed.User.Username()
		password, _ = parsed.User.Password()
	}

	dbname = strings.TrimPrefix(parsed.EscapedPath(), "/")
	if unescaped, err := neturl.PathUnescape(dbname); err == nil {
		dbname = unescaped
	}

	sslmode = parsed.Query().Get("sslmode")
	if sslmode == "" {
		sslmode = "require"
	}

	return host, port, user, password, dbname, sslmode
}

func (c *Config) Validate() error {
	if c.Port == "" {
		return fmt.Errorf("PORT is required")
	}
	if c.DBHost == "" {
		return fmt.Errorf("DB_HOST is required")
	}
	if c.DBPort == "" {
		return fmt.Errorf("DB_PORT is required")
	}
	if c.DBUser == "" {
		return fmt.Errorf("DB_USER is required")
	}
	if c.DBName == "" {
		return fmt.Errorf("DB_NAME is required")
	}
	return nil
}
