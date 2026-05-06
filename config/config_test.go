package config

import (
	"os"
	"testing"
)

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      Config
		wantErr     bool
		errContains string
	}{
		{
			name: "valid config",
			config: Config{
				Port:     "8080",
				DBHost:   "localhost",
				DBPort:   "5432",
				DBUser:   "user",
				DBName:   "database",
				Capacity: 10,
				Timeout:  30,
			},
			wantErr: false,
		},
		{
			name: "missing port",
			config: Config{
				Port:   "",
				DBHost: "localhost",
				DBPort: "5432",
				DBUser: "user",
				DBName: "database",
			},
			wantErr:     true,
			errContains: "PORT is required",
		},
		{
			name: "missing db host",
			config: Config{
				Port:   "8080",
				DBHost: "",
				DBPort: "5432",
				DBUser: "user",
				DBName: "database",
			},
			wantErr:     true,
			errContains: "DB_HOST is required",
		},
		{
			name: "missing db port",
			config: Config{
				Port:   "8080",
				DBHost: "localhost",
				DBPort: "",
				DBUser: "user",
				DBName: "database",
			},
			wantErr:     true,
			errContains: "DB_PORT is required",
		},
		{
			name: "missing db user",
			config: Config{
				Port:   "8080",
				DBHost: "localhost",
				DBPort: "5432",
				DBUser: "",
				DBName: "database",
			},
			wantErr:     true,
			errContains: "DB_USER is required",
		},
		{
			name: "missing db name",
			config: Config{
				Port:   "8080",
				DBHost: "localhost",
				DBPort: "5432",
				DBUser: "user",
				DBName: "",
			},
			wantErr:     true,
			errContains: "DB_NAME is required",
		},
		{
			name:        "all missing",
			config:      Config{},
			wantErr:     true,
			errContains: "PORT is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				} else if tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("error %q should contain %q", err.Error(), tt.errContains)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	// Backup and restore environment variables
	originalEnv := map[string]string{}
	envVars := []string{
		"PORT", "HOST", "TIMEOUT", "ENV", "CAPACITY",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME",
	}

	for _, key := range envVars {
		originalEnv[key] = os.Getenv(key)
		os.Unsetenv(key)
	}
	defer func() {
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			} else {
				os.Unsetenv(key)
			}
		}
	}()

	tests := []struct {
		name    string
		envVars map[string]string
		wantErr bool
		setup   func()
		cleanup func()
	}{
		{
			name: "load with defaults",
			envVars: map[string]string{
				"DB_HOST": "localhost",
				"DB_PORT": "5432",
				"DB_USER": "test",
				"DB_NAME": "testdb",
			},
			wantErr: false,
		},
		{
			name: "load with custom values",
			envVars: map[string]string{
				"PORT":     "3000",
				"HOST":     "127.0.0.1",
				"TIMEOUT":  "60",
				"CAPACITY": "100",
				"DB_HOST":  "db.example.com",
				"DB_PORT":  "5433",
				"DB_USER":  "admin",
				"DB_NAME":  "production",
			},
			wantErr: false,
		},
		{
			name: "missing required db fields",
			envVars: map[string]string{
				"PORT": "8080",
				// Missing DB_HOST, DB_PORT, etc.
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment variables for this test
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			// Clean up after test
			defer func() {
				for key := range tt.envVars {
					os.Unsetenv(key)
				}
			}()

			config, err := LoadConfig()

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Verify defaults or custom values
			for key, expected := range tt.envVars {
				switch key {
				case "PORT":
					if config.Port != expected {
						t.Errorf("config.Port = %s; want %s", config.Port, expected)
					}
				case "HOST":
					if config.Host != expected {
						t.Errorf("config.Host = %s; want %s", config.Host, expected)
					}
				case "TIMEOUT":
					// Already validated by viper
				case "CAPACITY":
					// Already validated by viper
				case "DB_HOST":
					if config.DBHost != expected {
						t.Errorf("config.DBHost = %s; want %s", config.DBHost, expected)
					}
				case "DB_PORT":
					if config.DBPort != expected {
						t.Errorf("config.DBPort = %s; want %s", config.DBPort, expected)
					}
				case "DB_USER":
					if config.DBUser != expected {
						t.Errorf("config.DBUser = %s; want %s", config.DBUser, expected)
					}
				case "DB_NAME":
					if config.DBName != expected {
						t.Errorf("config.DBName = %s; want %s", config.DBName, expected)
					}
				}
			}

			// Verify defaults for unset values
			if _, ok := tt.envVars["PORT"]; !ok && config.Port != "8080" {
				t.Errorf("default config.Port = %s; want 8080", config.Port)
			}
			if _, ok := tt.envVars["HOST"]; !ok && config.Host != "0.0.0.0" {
				t.Errorf("default config.Host = %s; want 0.0.0.0", config.Host)
			}
			if _, ok := tt.envVars["TIMEOUT"]; !ok && config.Timeout != 30 {
				t.Errorf("default config.Timeout = %d; want 30", config.Timeout)
			}
			if _, ok := tt.envVars["CAPACITY"]; !ok && config.Capacity != 10 {
				t.Errorf("default config.Capacity = %d; want 10", config.Capacity)
			}
		})
	}
}

func TestLoadConfigWithDotEnv(t *testing.T) {
	// Create temporary .env file
	tmpDir := t.TempDir()
	envFile := tmpDir + "/.env"
	envContent := `PORT=9999
HOST=testhost
TIMEOUT=99
CAPACITY=50
DB_HOST=testdb
DB_PORT=9999
DB_USER=testuser
DB_NAME=testdbname
DB_PASSWORD=testpass
ENV=test`

	if err := os.WriteFile(envFile, []byte(envContent), 0644); err != nil {
		t.Fatalf("failed to create .env file: %v", err)
	}

	// Change to temp directory to load .env
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to change directory: %v", err)
	}

	config, err := LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	// Verify values from .env file
	if config.Port != "9999" {
		t.Errorf("config.Port = %s; want 9999", config.Port)
	}
	if config.Host != "testhost" {
		t.Errorf("config.Host = %s; want testhost", config.Host)
	}
	if config.Timeout != 99 {
		t.Errorf("config.Timeout = %d; want 99", config.Timeout)
	}
	if config.Capacity != 50 {
		t.Errorf("config.Capacity = %d; want 50", config.Capacity)
	}
	if config.DBHost != "testdb" {
		t.Errorf("config.DBHost = %s; want testdb", config.DBHost)
	}
	if config.DBPort != "9999" {
		t.Errorf("config.DBPort = %s; want 9999", config.DBPort)
	}
	if config.DBUser != "testuser" {
		t.Errorf("config.DBUser = %s; want testuser", config.DBUser)
	}
	if config.DBName != "testdbname" {
		t.Errorf("config.DBName = %s; want testdbname", config.DBName)
	}
}

func TestParseDatabaseURL(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		host     string
		port     string
		user     string
		password string
		dbname   string
		sslmode  string
	}{
		{
			name:     "standard railway url",
			url:      "postgres://fragment:secret@containers-us-west-1.railway.app:6543/railway?sslmode=require",
			host:     "containers-us-west-1.railway.app",
			port:     "6543",
			user:     "fragment",
			password: "secret",
			dbname:   "railway",
			sslmode:  "require",
		},
		{
			name:     "encoded password and database name",
			url:      "postgresql://user:p%40ss%3Aword@example.com/fragment%20prod",
			host:     "example.com",
			port:     "5432",
			user:     "user",
			password: "p@ss:word",
			dbname:   "fragment prod",
			sslmode:  "require",
		},
		{
			name: "unsupported scheme",
			url:  "mysql://user:pass@example.com/database",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host, port, user, password, dbname, sslmode := parseDatabaseURL(tt.url)

			if host != tt.host {
				t.Errorf("host = %q; want %q", host, tt.host)
			}
			if port != tt.port {
				t.Errorf("port = %q; want %q", port, tt.port)
			}
			if user != tt.user {
				t.Errorf("user = %q; want %q", user, tt.user)
			}
			if password != tt.password {
				t.Errorf("password = %q; want %q", password, tt.password)
			}
			if dbname != tt.dbname {
				t.Errorf("dbname = %q; want %q", dbname, tt.dbname)
			}
			if sslmode != tt.sslmode {
				t.Errorf("sslmode = %q; want %q", sslmode, tt.sslmode)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && (s[0:len(substr)] == substr || contains(s[1:], substr)))
}
