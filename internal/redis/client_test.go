package redis

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	assert.Equal(t, 200, config.PoolSize, "PoolSize should be 200 for 1,000 users")
	assert.Equal(t, 50, config.MinIdleConns, "MinIdleConns should be 50")
	assert.Equal(t, 5*time.Second, config.DialTimeout, "DialTimeout should be 5 seconds")
	assert.Equal(t, 3*time.Second, config.ReadTimeout, "ReadTimeout should be 3 seconds")
	assert.Equal(t, 3*time.Second, config.WriteTimeout, "WriteTimeout should be 3 seconds")
}

func TestNewClientMissingEnvVar(t *testing.T) {
	logger := zerolog.New(os.Stdout)

	client, err := NewClient(&logger)
	assert.Error(t, err, "Should return error when REDIS_URL is missing")
	assert.Nil(t, client, "Client should be nil when error occurs")
	assert.Contains(t, err.Error(), "REDIS_URL environment variable is required", "Error message should mention missing env var")
}

func TestNewClientWithInvalidURL(t *testing.T) {
	logger := zerolog.New(os.Stdout)

	os.Setenv("REDIS_URL", "invalid-url")
	defer os.Unsetenv("REDIS_URL")

	client, err := NewClient(&logger)
	assert.Error(t, err, "Should return error for invalid URL")
	assert.Nil(t, client, "Client should be nil when error occurs")
	assert.Contains(t, err.Error(), "failed to parse REDIS_URL", "Error message should mention URL parsing")
}

func TestConfigConnectionPool(t *testing.T) {
	config := DefaultConfig()

	assert.Equal(t, 200, config.PoolSize, "Connection pool should support 1,000 users")
	assert.Equal(t, 50, config.MinIdleConns, "Should maintain 50 idle connections")

	assert.True(t, config.PoolSize >= config.MinIdleConns, "PoolSize should be >= MinIdleConns")
	assert.True(t, config.PoolSize > config.MinIdleConns, "PoolSize should be > MinIdleConns for efficiency")
}

func TestClientMethods(t *testing.T) {
	logger := zerolog.New(os.Stdout)

	client := &Client{
		rdb: nil,
		log: &logger,
		ctx: context.Background(),
	}

	assert.Nil(t, client.GetClient(), "GetClient should return nil when rdb is nil")
	assert.NoError(t, client.Close(), "Close should not error on nil client")
}

func TestConfigTimeouts(t *testing.T) {
	config := DefaultConfig()

	assert.Equal(t, 5*time.Second, config.DialTimeout, "Dial timeout should be reasonable")
	assert.Equal(t, 3*time.Second, config.ReadTimeout, "Read timeout should be reasonable")
	assert.Equal(t, 3*time.Second, config.WriteTimeout, "Write timeout should be reasonable")

	assert.True(t, config.DialTimeout > config.ReadTimeout, "Dial timeout should be longer than read timeout")
	assert.True(t, config.DialTimeout > config.WriteTimeout, "Dial timeout should be longer than write timeout")
}

func TestClientStructure(t *testing.T) {
	logger := zerolog.New(os.Stdout)
	ctx := context.Background()

	client := &Client{
		rdb: nil,
		log: &logger,
		ctx: ctx,
	}

	assert.NotNil(t, client.log, "Logger should be set")
	assert.Equal(t, ctx, client.ctx, "Context should be set")
}

func TestConfigFields(t *testing.T) {
	config := &Config{
		URL:          "redis://localhost:6379",
		PoolSize:     100,
		MinIdleConns: 10,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
	}

	assert.Equal(t, "redis://localhost:6379", config.URL)
	assert.Equal(t, 100, config.PoolSize)
	assert.Equal(t, 10, config.MinIdleConns)
	assert.Equal(t, 2*time.Second, config.DialTimeout)
	assert.Equal(t, 1*time.Second, config.ReadTimeout)
	assert.Equal(t, 1*time.Second, config.WriteTimeout)
}

func TestNewClientWithConfig(t *testing.T) {
	logger := zerolog.New(os.Stdout)

	os.Setenv("REDIS_URL", "redis://invalid:6379")
	defer os.Unsetenv("REDIS_URL")

	config := DefaultConfig()
	client, err := NewClientWithConfig(&logger, config)

	assert.Error(t, err, "Should return error for invalid Redis URL")
	assert.Nil(t, client, "Client should be nil when error occurs")
}

func TestConnectionPoolSizing(t *testing.T) {
	config := DefaultConfig()

	userCount := 1000
	expectedPoolSize := 200
	expectedMinIdle := 50

	assert.Equal(t, expectedPoolSize, config.PoolSize,
		"Pool size %d should support %d users", expectedPoolSize, userCount)
	assert.Equal(t, expectedMinIdle, config.MinIdleConns,
		"Min idle connections %d should maintain baseline performance", expectedMinIdle)

	ratio := float64(config.PoolSize) / float64(userCount)
	assert.True(t, ratio >= 0.15 && ratio <= 0.25,
		"Pool-to-user ratio %.2f should be efficient (15-25%%)", ratio)
}

func TestRedisURLParsing(t *testing.T) {
	testCases := []struct {
		name        string
		url         string
		expectError bool
	}{
		{
			name:        "Valid Redis URL",
			url:         "redis://localhost:6379",
			expectError: false,
		},
		{
			name:        "Valid Redis URL with password",
			url:         "redis://:password@localhost:6379",
			expectError: false,
		},
		{
			name:        "Invalid URL format",
			url:         "not-a-url",
			expectError: true,
		},
		{
			name:        "HTTP URL",
			url:         "http://localhost:6379",
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			logger := zerolog.New(os.Stdout)

			os.Setenv("REDIS_URL", tc.url)
			defer os.Unsetenv("REDIS_URL")

			config := DefaultConfig()
			client, err := NewClientWithConfig(&logger, config)

			if tc.expectError {
				assert.Error(t, err, "Should return error for invalid URL: %s", tc.url)
				assert.Nil(t, client, "Client should be nil for invalid URL")
			} else {
				if err != nil {
					assert.Contains(t, err.Error(), "connect", "Should be connection error, not parsing error")
				}
			}
		})
	}
}

func TestRedactRedisURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{
			name: "password without username",
			url:  "redis://:secret@localhost:6379",
			want: "redis://redacted:redacted@localhost:6379",
		},
		{
			name: "username and password",
			url:  "redis://user:secret@host.railway.app:6379/0",
			want: "redis://user:redacted@host.railway.app:6379/0",
		},
		{
			name: "no credentials",
			url:  "redis://localhost:6379",
			want: "redis://localhost:6379",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, redactRedisURL(tt.url))
		})
	}
}

func TestRailwayEnvironmentVariable(t *testing.T) {
	logger := zerolog.New(os.Stdout)

	railwayURL := "redis://user:pass@host.railway.app:6379"
	os.Setenv("REDIS_URL", railwayURL)
	defer os.Unsetenv("REDIS_URL")

	config := DefaultConfig()
	client, err := NewClientWithConfig(&logger, config)

	if err != nil {
		assert.NotContains(t, err.Error(), "REDIS_URL environment variable is required",
			"Should not complain about missing env var when it's set")
		assert.NotContains(t, err.Error(), "failed to parse REDIS_URL",
			"Should successfully parse Railway Redis URL")
	}

	if client != nil {
		assert.NoError(t, client.Close(), "Should be able to close client")
	}
}

func TestConnectionPoolConfiguration(t *testing.T) {
	config := DefaultConfig()

	assert.Greater(t, config.PoolSize, 0, "Pool size must be positive")
	assert.Greater(t, config.MinIdleConns, 0, "Min idle connections must be positive")
	assert.LessOrEqual(t, config.MinIdleConns, config.PoolSize, "Min idle cannot exceed pool size")

	assert.Greater(t, config.DialTimeout, time.Duration(0), "Dial timeout must be positive")
	assert.Greater(t, config.ReadTimeout, time.Duration(0), "Read timeout must be positive")
	assert.Greater(t, config.WriteTimeout, time.Duration(0), "Write timeout must be positive")
}
