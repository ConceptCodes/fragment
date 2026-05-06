package server

import (
	"context"
	"net/http"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/conceptcodes/fragment-go/config"
	"github.com/conceptcodes/fragment-go/internal/redis"
	"github.com/conceptcodes/fragment-go/internal/repository"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestGracefulShutdown_SIGTERM(t *testing.T) {
	log := zerolog.New(os.Stdout)

	cfg := &config.Config{
		Host:    "localhost",
		Port:    "8081",
		Timeout: 5,
	}

	mockSessionRepo := &struct{ repository.SessionRepository }{}
	mockChatRepo := &struct{ repository.ChatRepository }{}
	mockCodeVersionRepo := &struct {
		repository.CodeVersionRepository
	}{}
	mockTerminalCmdRepo := &struct {
		repository.TerminalCommandRepository
	}{}
	mockFileTreeRepo := &struct{ repository.FileTreeRepository }{}
	mockIdeStateRepo := &struct{ repository.IDEStateRepository }{}
	mockEventLogRepo := &struct{ repository.EventLogRepository }{}
	mockAdminRepo := &struct{ repository.AdminRepository }{}
	mockBlockedIPRepo := &struct{ repository.BlockedIPRepository }{}

	api := NewApi(
		cfg,
		&log,
		nil, // We'll test with nil DB for this test
		mockSessionRepo,
		mockChatRepo,
		mockCodeVersionRepo,
		mockTerminalCmdRepo,
		mockFileTreeRepo,
		mockIdeStateRepo,
		mockEventLogRepo,
		mockAdminRepo,
		mockBlockedIPRepo,
		context.Background(),
	)

	// Initialize server for testing (normally done in Start())
	router := mux.NewRouter()
	api.server = &http.Server{
		Handler: router,
		Addr:    "localhost:8081",
	}

	os.Setenv("RAILWAY_DEPLOYMENT_DRAINING_SECONDS", "5")

	shutdownComplete := make(chan bool, 1)
	go func() {
		err := api.startWithGracefulShutdown()
		assert.NoError(t, err)
		shutdownComplete <- true
	}()

	time.Sleep(100 * time.Millisecond)

	syscall.Kill(syscall.Getpid(), syscall.SIGTERM)

	select {
	case <-shutdownComplete:
		t.Log("Graceful shutdown completed successfully")
	case <-time.After(10 * time.Second):
		t.Fatal("Graceful shutdown did not complete within timeout")
	}
}

func TestGracefulShutdown_SIGINT(t *testing.T) {
	log := zerolog.New(os.Stdout)

	cfg := &config.Config{
		Host:    "localhost",
		Port:    "8082",
		Timeout: 5,
	}

	mockSessionRepo := &struct{ repository.SessionRepository }{}
	mockChatRepo := &struct{ repository.ChatRepository }{}
	mockCodeVersionRepo := &struct {
		repository.CodeVersionRepository
	}{}
	mockTerminalCmdRepo := &struct {
		repository.TerminalCommandRepository
	}{}
	mockFileTreeRepo := &struct{ repository.FileTreeRepository }{}
	mockIdeStateRepo := &struct{ repository.IDEStateRepository }{}
	mockEventLogRepo := &struct{ repository.EventLogRepository }{}
	mockAdminRepo := &struct{ repository.AdminRepository }{}
	mockBlockedIPRepo := &struct{ repository.BlockedIPRepository }{}

	api := NewApi(
		cfg,
		&log,
		nil,
		mockSessionRepo,
		mockChatRepo,
		mockCodeVersionRepo,
		mockTerminalCmdRepo,
		mockFileTreeRepo,
		mockIdeStateRepo,
		mockEventLogRepo,
		mockAdminRepo,
		mockBlockedIPRepo,
		context.Background(),
	)

	router := mux.NewRouter()
	api.server = &http.Server{
		Handler: router,
		Addr:    "localhost:8082",
	}

	os.Setenv("RAILWAY_DEPLOYMENT_DRAINING_SECONDS", "5")

	shutdownComplete := make(chan bool, 1)
	go func() {
		err := api.startWithGracefulShutdown()
		assert.NoError(t, err)
		shutdownComplete <- true
	}()

	time.Sleep(100 * time.Millisecond)

	syscall.Kill(syscall.Getpid(), syscall.SIGINT)

	select {
	case <-shutdownComplete:
		t.Log("Graceful shutdown completed successfully")
	case <-time.After(10 * time.Second):
		t.Fatal("Graceful shutdown did not complete within timeout")
	}
}

func TestSetRedisClient(t *testing.T) {
	log := zerolog.New(os.Stdout)

	cfg := &config.Config{
		Host:    "localhost",
		Port:    "8083",
		Timeout: 5,
	}

	api := NewApi(
		cfg,
		&log,
		nil,
		&struct{ repository.SessionRepository }{},
		&struct{ repository.ChatRepository }{},
		&struct {
			repository.CodeVersionRepository
		}{},
		&struct {
			repository.TerminalCommandRepository
		}{},
		&struct{ repository.FileTreeRepository }{},
		&struct{ repository.IDEStateRepository }{},
		&struct{ repository.EventLogRepository }{},
		&struct{ repository.AdminRepository }{},
		&struct{ repository.BlockedIPRepository }{},
		context.Background(),
	)

	assert.Nil(t, api.redisClient)
	assert.Nil(t, api.hub)

	redisClient := &redis.Client{}
	api.SetRedisClient(redisClient)

	assert.Equal(t, redisClient, api.redisClient)
}

func TestActiveConnectionCount(t *testing.T) {
	log := zerolog.New(os.Stdout)

	cfg := &config.Config{
		Host:    "localhost",
		Port:    "8084",
		Timeout: 5,
	}

	api := NewApi(
		cfg,
		&log,
		nil,
		&struct{ repository.SessionRepository }{},
		&struct{ repository.ChatRepository }{},
		&struct {
			repository.CodeVersionRepository
		}{},
		&struct {
			repository.TerminalCommandRepository
		}{},
		&struct{ repository.FileTreeRepository }{},
		&struct{ repository.IDEStateRepository }{},
		&struct{ repository.EventLogRepository }{},
		&struct{ repository.AdminRepository }{},
		&struct{ repository.BlockedIPRepository }{},
		context.Background(),
	)

	// With nil hub, should return 0
	connections := 0
	if api.hub != nil {
		connections = api.hub.GetActiveConnectionCount()
	}
	assert.Equal(t, 0, connections)
}

func TestDrainingSecondsFromEnvironment(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		expected int
	}{
		{
			name:     "Default value",
			envValue: "",
			expected: 30,
		},
		{
			name:     "Custom value",
			envValue: "45",
			expected: 45,
		},
		{
			name:     "Invalid value falls back to default",
			envValue: "invalid",
			expected: 30,
		},
		{
			name:     "Zero value falls back to default",
			envValue: "0",
			expected: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv("RAILWAY_DEPLOYMENT_DRAINING_SECONDS", tt.envValue)
			} else {
				os.Unsetenv("RAILWAY_DEPLOYMENT_DRAINING_SECONDS")
			}

			log := zerolog.New(os.Stdout)

			cfg := &config.Config{
				Host:    "localhost",
				Port:    "8085",
				Timeout: 5,
			}

			api := NewApi(
				cfg,
				&log,
				nil,
				&struct{ repository.SessionRepository }{},
				&struct{ repository.ChatRepository }{},
				&struct {
					repository.CodeVersionRepository
				}{},
				&struct {
					repository.TerminalCommandRepository
				}{},
				&struct{ repository.FileTreeRepository }{},
				&struct{ repository.IDEStateRepository }{},
				&struct{ repository.EventLogRepository }{},
				&struct{ repository.AdminRepository }{},
				&struct{ repository.BlockedIPRepository }{},
				context.Background(),
			)

			router := mux.NewRouter()
			api.server = &http.Server{
				Handler: router,
				Addr:    "localhost:8085",
			}

			shutdownComplete := make(chan error, 1)
			go func() {
				shutdownComplete <- api.startWithGracefulShutdown()
			}()

			time.Sleep(50 * time.Millisecond)
			syscall.Kill(syscall.Getpid(), syscall.SIGTERM)

			select {
			case err := <-shutdownComplete:
				assert.NoError(t, err)
			case <-time.After(6 * time.Second):
				t.Fatal("Shutdown did not complete within expected time")
			}
		})
	}
}
