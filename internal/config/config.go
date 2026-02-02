package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds the application configuration
type Config struct {
	WaveSpeed WaveSpeedConfig `yaml:"wavespeed"`
}

// WaveSpeedConfig holds WaveSpeed API configuration
type WaveSpeedConfig struct {
	APIKey  string `yaml:"api_key"`
	Model   string `yaml:"model"`
	BaseURL string `yaml:"base_url"`
}

// Load loads configuration from a YAML file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate configuration
	if cfg.WaveSpeed.APIKey == "" {
		return nil, fmt.Errorf("wavespeed.api_key is required")
	}
	if cfg.WaveSpeed.Model == "" {
		cfg.WaveSpeed.Model = "wavespeed-ai/z-image/turbo"
	}
	if cfg.WaveSpeed.BaseURL == "" {
		cfg.WaveSpeed.BaseURL = "https://api.wavespeed.ai/api/v3"
	}

	return &cfg, nil
}
