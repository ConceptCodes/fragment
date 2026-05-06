package redis

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

type Client struct {
	rdb *redis.Client
	log *zerolog.Logger
	ctx context.Context
}

type Config struct {
	URL          string
	PoolSize     int
	MinIdleConns int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func DefaultConfig() *Config {
	return &Config{
		PoolSize:     200,
		MinIdleConns: 50,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}
}

func NewClient(log *zerolog.Logger) (*Client, error) {
	return NewClientWithConfig(log, DefaultConfig())
}

func NewClientWithConfig(log *zerolog.Logger, config *Config) (*Client, error) {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		return nil, fmt.Errorf("REDIS_URL environment variable is required")
	}

	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse REDIS_URL: %w", err)
	}

	opt.PoolSize = config.PoolSize
	opt.MinIdleConns = config.MinIdleConns
	opt.DialTimeout = config.DialTimeout
	opt.ReadTimeout = config.ReadTimeout
	opt.WriteTimeout = config.WriteTimeout

	opt.MaxRetries = 3
	opt.MinRetryBackoff = 8 * time.Millisecond
	opt.MaxRetryBackoff = 512 * time.Millisecond

	rdb := redis.NewClient(opt)

	ctx := context.Background()
	client := &Client{
		rdb: rdb,
		log: log,
		ctx: ctx,
	}

	if err := client.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Info().
		Str("redis_url", redactRedisURL(redisURL)).
		Int("pool_size", config.PoolSize).
		Int("min_idle_conns", config.MinIdleConns).
		Msg("Redis client initialized successfully")

	return client, nil
}

func (c *Client) Ping() error {
	ctx, cancel := context.WithTimeout(c.ctx, 5*time.Second)
	defer cancel()

	_, err := c.rdb.Ping(ctx).Result()
	if err != nil {
		c.log.Error().Err(err).Msg("Redis ping failed")
		return err
	}

	c.log.Debug().Msg("Redis ping successful")
	return nil
}

func (c *Client) GetClient() *redis.Client {
	return c.rdb
}

func (c *Client) Close() error {
	if c.rdb != nil {
		return c.rdb.Close()
	}
	return nil
}

func (c *Client) HealthCheck() error {
	ctx, cancel := context.WithTimeout(c.ctx, 10*time.Second)
	defer cancel()

	if err := c.Ping(); err != nil {
		return fmt.Errorf("connectivity check failed: %w", err)
	}

	testKey := "health_check_test"
	testValue := "ok"

	if err := c.rdb.Set(ctx, testKey, testValue, time.Second).Err(); err != nil {
		return fmt.Errorf("SET operation failed: %w", err)
	}

	result, err := c.rdb.Get(ctx, testKey).Result()
	if err != nil {
		return fmt.Errorf("GET operation failed: %w", err)
	}

	if result != testValue {
		return fmt.Errorf("GET operation returned unexpected value: got %s, want %s", result, testValue)
	}

	if err := c.rdb.Del(ctx, testKey).Err(); err != nil {
		return fmt.Errorf("DEL operation failed: %w", err)
	}

	c.log.Info().Msg("Redis health check passed")
	return nil
}

func (c *Client) GetPoolStats() *redis.PoolStats {
	return c.rdb.PoolStats()
}

func (c *Client) LogPoolStats() {
	stats := c.GetPoolStats()
	c.log.Info().
		Uint32("hits", stats.Hits).
		Uint32("misses", stats.Misses).
		Uint32("total_conns", stats.TotalConns).
		Uint32("idle_conns", stats.IdleConns).
		Uint32("stale_conns", stats.StaleConns).
		Msg("Redis connection pool statistics")
}

// Publish sends a message to a Redis pub/sub channel.
func (c *Client) Publish(channel string, message []byte) error {
	ctx, cancel := context.WithTimeout(c.ctx, 5*time.Second)
	defer cancel()

	if err := c.rdb.Publish(ctx, channel, message).Err(); err != nil {
		c.log.Error().Err(err).Str("channel", channel).Msg("Failed to publish message to Redis")
		return fmt.Errorf("redis publish failed: %w", err)
	}
	return nil
}

// Subscribe creates a Redis pub/sub subscription for the given channels.
func (c *Client) Subscribe(channels ...string) *redis.PubSub {
	return c.rdb.Subscribe(c.ctx, channels...)
}

// Context returns the client's base context.
func (c *Client) Context() context.Context {
	return c.ctx
}

func redactRedisURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.User == nil {
		return rawURL
	}

	username := parsed.User.Username()
	if username == "" {
		parsed.User = url.UserPassword("redacted", "redacted")
	} else {
		parsed.User = url.UserPassword(username, "redacted")
	}
	return parsed.String()
}
