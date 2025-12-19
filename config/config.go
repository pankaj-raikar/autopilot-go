// Package config provides configuration management for the autopilot tool.
package config

import "time"

// Config holds all configuration for the autopilot tool.
type Config struct {
	LinkedIn   LinkedInConfig   `mapstructure:"linkedin"`
	Browser    BrowserConfig    `mapstructure:"browser"`
	Stealth    StealthConfig    `mapstructure:"stealth"`
	RateLimits RateLimitsConfig `mapstructure:"rate_limits"`
	Schedule   ScheduleConfig   `mapstructure:"schedule"`
	Timing     TimingConfig     `mapstructure:"timing"`
	Storage    StorageConfig    `mapstructure:"storage"`
	Logging    LoggingConfig    `mapstructure:"logging"`
}

// BrowserConfig holds browser settings.
type BrowserConfig struct {
	Headless  bool   `mapstructure:"headless"`
	UserAgent string `mapstructure:"user_agent"`
	ProxyURL  string `mapstructure:"proxy_url"`
}

// TimingConfig holds timing settings.
type TimingConfig struct {
	CheckpointTimeout int `mapstructure:"checkpoint_timeout"` // in seconds
}

// LinkedInConfig holds LinkedIn-specific settings.
type LinkedInConfig struct {
	Email    string `mapstructure:"email"`    // WARNING: Sensitive data - never log this value
	Password string `mapstructure:"password"` // WARNING: Sensitive data - never log this value

	Headless bool `mapstructure:"headless"`
}

// StealthConfig holds anti-detection settings.
type StealthConfig struct {
	MinDelay        int     `mapstructure:"min_delay"`
	MaxDelay        int     `mapstructure:"max_delay"`
	TypingSpeedMin  int     `mapstructure:"typing_speed_min"`
	TypingSpeedMax  int     `mapstructure:"typing_speed_max"`
	TypoProbability float64 `mapstructure:"typo_probability"`
	MouseSpeed      float64 `mapstructure:"mouse_speed"`
	ScrollSpeed     float64 `mapstructure:"scroll_speed"`
}

// RateLimitsConfig holds rate limiting settings.
type RateLimitsConfig struct {
	DailyConnectionLimit   int `mapstructure:"daily_connection_limit"`
	WeeklyConnectionLimit  int `mapstructure:"weekly_connection_limit"`
	DailyMessageLimit      int `mapstructure:"daily_message_limit"`
	MinDelayBetweenActions int `mapstructure:"min_delay_between_actions"`
	MaxDelayBetweenActions int `mapstructure:"max_delay_between_actions"`
}

// ScheduleConfig holds scheduling settings.
type ScheduleConfig struct {
	BusinessHoursStart   int    `mapstructure:"business_hours_start"`
	BusinessHoursEnd     int    `mapstructure:"business_hours_end"`
	Timezone             string `mapstructure:"timezone"`
	TakeBreaks           bool   `mapstructure:"take_breaks"`
	BreakIntervalMinutes int    `mapstructure:"break_interval_minutes"`
	BreakDurationMinutes int    `mapstructure:"break_duration_minutes"`
}

// StorageConfig holds storage settings.
type StorageConfig struct {
	DatabasePath string `mapstructure:"database_path"`
	SessionPath  string `mapstructure:"session_path"`
	SessionDir   string `mapstructure:"session_dir"`
}

// LoggingConfig holds logging settings.
type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// Defaults returns a Config with sensible defaults.
func Defaults() *Config {
	return &Config{
		LinkedIn: LinkedInConfig{
			Headless: false,
		},
		Browser: BrowserConfig{
			Headless:  false,
			UserAgent: "",
			ProxyURL:  "",
		},
		Stealth: StealthConfig{
			MinDelay:        1000,
			MaxDelay:        3000,
			TypingSpeedMin:  80,
			TypingSpeedMax:  150,
			TypoProbability: 0.02,
			MouseSpeed:      2.0,
			ScrollSpeed:     1.5,
		},
		RateLimits: RateLimitsConfig{
			DailyConnectionLimit:   20,
			WeeklyConnectionLimit:  100,
			DailyMessageLimit:      50,
			MinDelayBetweenActions: 30,
			MaxDelayBetweenActions: 90,
		},
		Schedule: ScheduleConfig{
			BusinessHoursStart:   9,
			BusinessHoursEnd:     18,
			Timezone:             "America/Los_Angeles",
			TakeBreaks:           true,
			BreakIntervalMinutes: 45,
			BreakDurationMinutes: 10,
		},
		Storage: StorageConfig{
			DatabasePath: "./data/autopilot.db",
			SessionPath:  "./data/session.json",
			SessionDir:   "./data/sessions",
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
		},
		Timing: TimingConfig{
			CheckpointTimeout: 300, // 5 minutes in seconds
		},
	}
}

// GetMinDelay returns minimum delay as duration.
func (c *StealthConfig) GetMinDelay() time.Duration {
	return time.Duration(c.MinDelay) * time.Millisecond
}

// GetMaxDelay returns maximum delay as duration.
func (c *StealthConfig) GetMaxDelay() time.Duration {
	return time.Duration(c.MaxDelay) * time.Millisecond
}

// GetCheckpointTimeout returns checkpoint timeout as duration.
func (c *TimingConfig) GetCheckpointTimeout() time.Duration {
	return time.Duration(c.CheckpointTimeout) * time.Second
}

// LoadConfig loads configuration from a file path.
func LoadConfig(path string) (*Config, error) {
	loader := NewLoader(path)
	return loader.Load()
}
