// Package config handles application configuration via environment variables.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

const sqliteDriver = "sqlite"

// Config holds all application configuration populated from environment variables.
type Config struct {
	Server ServerConfig
}

// ServerConfig holds kumabrainz server configuration.
type ServerConfig struct {
	Host         string `default:"127.0.0.1"`
	Port         int    `default:"20500"`
	MaxBodyBytes int64  `default:"67108864"  split_words:"true"`
	Dev          bool   `default:"false"`

	DB struct {
		Driver string `default:"sqlite"`
		Path   string `default:"./kumabrainz.db"`
	}

	Auth struct {
		TokenFile string `default:"token" split_words:"true"`
	}

	Logging struct {
		Dir string `default:"./data/logs"`
	} `envconfig:"LOG"`
}

// Load reads environment variables into a Config, validates it, and resolves relative paths against the executable directory.
func Load() (*Config, error) {
	var configuration Config
	if err := envconfig.Process("", &configuration); err != nil {
		return nil, fmt.Errorf("[config:Load] load env: %w", err)
	}

	if err := configuration.Validate(); err != nil {
		return nil, err
	}

	if err := configuration.resolvePaths(); err != nil {
		return nil, err
	}

	return &configuration, nil
}

// resolvePaths anchors relative paths to the executable directory so deployment is independent of the working directory.
func (configuration *Config) resolvePaths() error {
	needsExecutableDirectory := !filepath.IsAbs(configuration.Server.DB.Path) ||
		!filepath.IsAbs(configuration.Server.Auth.TokenFile) ||
		!filepath.IsAbs(configuration.Server.Logging.Dir)
	if !needsExecutableDirectory {
		return nil
	}

	executablePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("[config:resolvePaths] executable path: %w", err)
	}
	executableDirectory := filepath.Dir(executablePath)

	configuration.Server.DB.Path = resolvePath(executableDirectory, configuration.Server.DB.Path)
	configuration.Server.Auth.TokenFile = resolvePath(executableDirectory, configuration.Server.Auth.TokenFile)
	configuration.Server.Logging.Dir = resolvePath(executableDirectory, configuration.Server.Logging.Dir)

	return nil
}

func resolvePath(baseDirectory string, path string) string {
	if filepath.IsAbs(path) {
		return path
	}

	return filepath.Join(baseDirectory, path)
}

// Validate fails fast on invalid critical configuration.
func (configuration Config) Validate() error {
	if strings.TrimSpace(configuration.Server.Host) == "" {
		return fmt.Errorf("[config:Validate] SERVER_HOST is required")
	}

	if configuration.Server.Port < 1 || configuration.Server.Port > 65535 {
		return fmt.Errorf("[config:Validate] SERVER_PORT must be between 1 and 65535")
	}

	if configuration.Server.MaxBodyBytes <= 0 {
		return fmt.Errorf("[config:Validate] SERVER_MAX_BODY_BYTES must be positive")
	}

	if configuration.Server.DB.Driver != sqliteDriver {
		return fmt.Errorf("[config:Validate] unsupported SERVER_DB_DRIVER %q", configuration.Server.DB.Driver)
	}

	if strings.TrimSpace(configuration.Server.DB.Path) == "" {
		return fmt.Errorf("[config:Validate] SERVER_DB_PATH is required")
	}

	if strings.TrimSpace(configuration.Server.Auth.TokenFile) == "" {
		return fmt.Errorf("[config:Validate] SERVER_AUTH_TOKEN_FILE is required")
	}

	if strings.TrimSpace(configuration.Server.Logging.Dir) == "" {
		return fmt.Errorf("[config:Validate] SERVER_LOG_DIR is required")
	}

	return nil
}
