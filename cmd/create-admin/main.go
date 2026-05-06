package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/conceptcodes/fragment-go/config"
	"github.com/conceptcodes/fragment-go/internal/models"
	"github.com/conceptcodes/fragment-go/pkg/logger"
	db "github.com/conceptcodes/fragment-go/pkg/storage/postgres"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

func main() {
	// Load config
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	// Initialize logger
	log := logger.NewLogger(cfg)

	// Connect to DB
	dbClient := db.New(&log, cfg)
	gormDB, err := dbClient.Connect()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}

	// Read input
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter Admin Email: ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	fmt.Print("Enter Admin Password: ")
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to read password")
	}
	password := string(bytePassword)
	fmt.Println() // Print newline after password input

	if email == "" || password == "" {
		log.Fatal().Msg("Email and password are required")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to hash password")
	}

	// Create admin user
	admin := models.AdminUser{
		Email:        email,
		PasswordHash: string(hashedPassword),
	}

	if err := gormDB.Create(&admin).Error; err != nil {
		log.Fatal().Err(err).Msg("Failed to create admin user")
	}

	log.Info().Str("email", email).Msg("Admin user created successfully")
}
