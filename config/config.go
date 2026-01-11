package config

import (
	"log"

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

	Capacity int

	Env string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	viper.AutomaticEnv()

	return &Config{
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
	}
}
