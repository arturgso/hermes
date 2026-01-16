package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	GoogleAPIKey string `mapstructure:"google_api_key"`
	Model        string `mapstructure:"model"`
	Prompt       string `mapstructure:"prompt"`
}

func Load() (*Config, error) {
	viper.SetConfigName(".commitgenrc")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("$HOME")

	viper.SetDefault("model", "gemini-2.5-flash-lite")
	viper.SetDefault("prompt", "Analyze the following git diff and commit history. Generate a Conventional Commit message. Output only the message.")

	viper.AutomaticEnv() // Read from env vars (e.g., GOOGLE_API_KEY)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Config file not found is okay if we have env vars
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode into struct: %w", err)
	}

	// Manual check for API Key if not in config or env
	if cfg.GoogleAPIKey == "" {
		cfg.GoogleAPIKey = os.Getenv("GOOGLE_API_KEY")
	}

	if cfg.GoogleAPIKey == "" {
		return nil, fmt.Errorf("GOOGLE_API_KEY is required. Set it in .commitgenrc or as an environment variable")
	}

	return &cfg, nil
}
