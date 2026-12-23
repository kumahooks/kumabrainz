package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kumabrainz/internal/core/config"
)

func validConfig() config.Config {
	configuration := config.Config{}
	configuration.Server.Host = "127.0.0.1"
	configuration.Server.Port = 20500
	configuration.Server.MaxBodyBytes = 64 << 20
	configuration.Server.DB.Driver = "sqlite"
	configuration.Server.DB.Path = "./dist/kumabrainz.db"
	configuration.Server.Auth.TokenFile = "./token"
	configuration.Server.Logging.Dir = "./data/logs"

	return configuration
}

func TestLoad_Defaults(t *testing.T) {
	for _, key := range []string{
		"SERVER_HOST",
		"SERVER_PORT",
		"SERVER_MAX_BODY_BYTES",
		"SERVER_DEV",
		"SERVER_DB_DRIVER",
		"SERVER_DB_PATH",
		"SERVER_AUTH_TOKEN_FILE",
		"SERVER_LOG_DIR",
	} {
		original, existed := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(key, original)
				return
			}
			_ = os.Unsetenv(key)
		})
	}

	t.Setenv("PATH", "/usr/bin")

	configuration, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	executablePath, err := os.Executable()
	if err != nil {
		t.Fatalf("executable path: %v", err)
	}
	executableDirectory := filepath.Dir(executablePath)
	expectedDBPath := filepath.Join(executableDirectory, "kumabrainz.db")
	expectedTokenPath := filepath.Join(executableDirectory, "token")
	expectedLogDir := filepath.Join(executableDirectory, "data", "logs")

	if configuration.Server.Host != "127.0.0.1" {
		t.Fatalf("host: got %q, want %q", configuration.Server.Host, "127.0.0.1")
	}
	if configuration.Server.Port != 20500 {
		t.Fatalf("port: got %d, want %d", configuration.Server.Port, 20500)
	}
	if configuration.Server.MaxBodyBytes != 67108864 {
		t.Fatalf("max body bytes: got %d, want %d", configuration.Server.MaxBodyBytes, 67108864)
	}
	if configuration.Server.Dev {
		t.Fatalf("dev: got %t, want false", configuration.Server.Dev)
	}
	if configuration.Server.DB.Driver != "sqlite" {
		t.Fatalf("db driver: got %q, want %q", configuration.Server.DB.Driver, "sqlite")
	}
	if configuration.Server.DB.Path != expectedDBPath {
		t.Fatalf("db path: got %q, want %q", configuration.Server.DB.Path, expectedDBPath)
	}
	if configuration.Server.Auth.TokenFile != expectedTokenPath {
		t.Fatalf("token path: got %q, want %q", configuration.Server.Auth.TokenFile, expectedTokenPath)
	}
	if configuration.Server.Logging.Dir != expectedLogDir {
		t.Fatalf("log dir: got %q, want %q", configuration.Server.Logging.Dir, expectedLogDir)
	}
}

func TestLoad_ReadsServerEnvironment(t *testing.T) {
	t.Setenv("SERVER_HOST", "0.0.0.0")
	t.Setenv("SERVER_PORT", "8080")
	t.Setenv("SERVER_MAX_BODY_BYTES", "1024")
	t.Setenv("SERVER_DEV", "false")
	t.Setenv("SERVER_DB_DRIVER", "sqlite")
	t.Setenv("SERVER_DB_PATH", "/tmp/kumabrainz.db")
	t.Setenv("SERVER_AUTH_TOKEN_FILE", "/tmp/token")
	t.Setenv("SERVER_LOG_DIR", "/tmp/kumabrainz-logs")

	configuration, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if configuration.Server.Host != "0.0.0.0" {
		t.Fatalf("host: got %q, want %q", configuration.Server.Host, "0.0.0.0")
	}
	if configuration.Server.Port != 8080 {
		t.Fatalf("port: got %d, want %d", configuration.Server.Port, 8080)
	}
	if configuration.Server.MaxBodyBytes != 1024 {
		t.Fatalf("max body bytes: got %d, want %d", configuration.Server.MaxBodyBytes, 1024)
	}
	if configuration.Server.Dev {
		t.Fatalf("dev: got %t, want false", configuration.Server.Dev)
	}
	if configuration.Server.DB.Driver != "sqlite" {
		t.Fatalf("db driver: got %q, want %q", configuration.Server.DB.Driver, "sqlite")
	}
	if configuration.Server.DB.Path != "/tmp/kumabrainz.db" {
		t.Fatalf("db path: got %q, want %q", configuration.Server.DB.Path, "/tmp/kumabrainz.db")
	}
	if configuration.Server.Auth.TokenFile != "/tmp/token" {
		t.Fatalf("token path: got %q, want %q", configuration.Server.Auth.TokenFile, "/tmp/token")
	}
	if configuration.Server.Logging.Dir != "/tmp/kumabrainz-logs" {
		t.Fatalf("log dir: got %q, want %q", configuration.Server.Logging.Dir, "/tmp/kumabrainz-logs")
	}
}

func TestValidate_ValidConfig_ReturnsNil(t *testing.T) {
	configuration := validConfig()

	if err := configuration.Validate(); err != nil {
		t.Fatalf("valid config should pass Validate, got: %v", err)
	}
}

func TestValidate_InvalidConfig_Fails(t *testing.T) {
	tests := []struct {
		name          string
		mutate        func(*config.Config)
		errorContains string
	}{
		{
			name: "empty host",
			mutate: func(configuration *config.Config) {
				configuration.Server.Host = " "
			},
			errorContains: "HOST",
		},
		{
			name: "port out of range",
			mutate: func(configuration *config.Config) {
				configuration.Server.Port = 0
			},
			errorContains: "PORT",
		},
		{
			name: "non-positive max body",
			mutate: func(configuration *config.Config) {
				configuration.Server.MaxBodyBytes = 0
			},
			errorContains: "MAX_BODY_BYTES",
		},
		{
			name: "unsupported driver",
			mutate: func(configuration *config.Config) {
				configuration.Server.DB.Driver = "postgres"
			},
			errorContains: "DB_DRIVER",
		},
		{
			name: "empty database path",
			mutate: func(configuration *config.Config) {
				configuration.Server.DB.Path = ""
			},
			errorContains: "DB_PATH",
		},
		{
			name: "empty token file",
			mutate: func(configuration *config.Config) {
				configuration.Server.Auth.TokenFile = ""
			},
			errorContains: "TOKEN_FILE",
		},
		{
			name: "empty log dir",
			mutate: func(configuration *config.Config) {
				configuration.Server.Logging.Dir = ""
			},
			errorContains: "LOG_DIR",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			configuration := validConfig()
			test.mutate(&configuration)

			err := configuration.Validate()
			if err == nil {
				t.Fatalf("Validate: got nil, want error containing %q", test.errorContains)
			}
			if !strings.Contains(err.Error(), test.errorContains) {
				t.Fatalf("Validate: got %q, want error containing %q", err.Error(), test.errorContains)
			}
		})
	}
}
