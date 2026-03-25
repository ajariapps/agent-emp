package config

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	ServerURL      string        `mapstructure:"server_url"`
	Hostname       string        `mapstructure:"hostname"`
	APIToken       string        `mapstructure:"api_token"`
	HeartbeatInterval time.Duration `mapstructure:"heartbeat_interval"`
	ScreenshotInterval time.Duration `mapstructure:"screenshot_interval"`
	ActivityInterval  time.Duration `mapstructure:"activity_interval"`
	IdleThreshold     int           `mapstructure:"idle_threshold"` // in seconds
	UpdateCheckInterval time.Duration `mapstructure:"update_check_interval"`
	LogLevel        string        `mapstructure:"log_level"`
}

func Load(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	// Set defaults
	viper.SetDefault("server_url", "http://localhost:8080")
	viper.SetDefault("heartbeat_interval", "30s")
	viper.SetDefault("screenshot_interval", "300s")
	viper.SetDefault("activity_interval", "60s")
	viper.SetDefault("idle_threshold", 300) // 5 minutes
	viper.SetDefault("update_check_interval", "3600s") // 1 hour
	viper.SetDefault("log_level", "info")

	// Read config file if exists
	if _, err := os.Stat(configPath); err == nil {
		if err := viper.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Override with environment variables
	viper.SetEnvPrefix("AGENT")
	viper.AutomaticEnv()

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate config
	if config.ServerURL == "" {
		return nil, fmt.Errorf("server_url is required")
	}

	return &config, nil
}

func GetHostname() (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "", fmt.Errorf("failed to get hostname: %w", err)
	}
	return hostname, nil
}

func (c *Config) GetHeartbeatInterval() time.Duration {
	if c.HeartbeatInterval == 0 {
		return 30 * time.Second
	}
	return c.HeartbeatInterval
}

func (c *Config) GetScreenshotInterval() time.Duration {
	if c.ScreenshotInterval == 0 {
		return 5 * time.Minute
	}
	return c.ScreenshotInterval
}

func (c *Config) GetActivityInterval() time.Duration {
	if c.ActivityInterval == 0 {
		return 1 * time.Minute
	}
	return c.ActivityInterval
}
