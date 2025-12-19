// Package config provides configuration loading.
package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// Loader handles loading configuration.
type Loader struct {
	configPath string
}

// NewLoader creates a new config loader.
func NewLoader(configPath string) *Loader {
	return &Loader{configPath: configPath}
}

// Load loads configuration from files and environment.
func (l *Loader) Load() (*Config, error) {
	// Load .env file if exists
	_ = godotenv.Load()

	// Start with defaults
	cfg := Defaults()

	// Setup viper
	v := viper.New()
	v.SetConfigFile(l.configPath)
	v.SetConfigType("yaml")

	// Read config file if exists
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			// Only error if file exists but can't be read
			if _, statErr := os.Stat(l.configPath); statErr == nil {
				return nil, fmt.Errorf("reading config: %w", err)
			}
		}
	}

	// Unmarshal into config
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	// Override with environment variables
	l.loadEnvOverrides(cfg)

	// Validate
	if err := l.validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// loadEnvOverrides applies environment variable overrides.
func (l *Loader) loadEnvOverrides(cfg *Config) {
	if email := os.Getenv("LINKEDIN_EMAIL"); email != "" {
		cfg.LinkedIn.Email = email
	}
	if password := os.Getenv("LINKEDIN_PASSWORD"); password != "" {
		cfg.LinkedIn.Password = password
	}
	if headless := os.Getenv("LINKEDIN_HEADLESS"); headless != "" {
		cfg.LinkedIn.Headless = strings.ToLower(headless) == "true"
	}
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		cfg.Logging.Level = level
	}
}

// validate validates the configuration.
func (l *Loader) validate(cfg *Config) error {
	if cfg.LinkedIn.Email == "" {
		return fmt.Errorf("LINKEDIN_EMAIL is required")
	}
	if cfg.LinkedIn.Password == "" {
		return fmt.Errorf("LINKEDIN_PASSWORD is required")
	}
	return nil
}
