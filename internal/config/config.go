package config

import (
	"fmt"
	"os"
	"strings"

	"commitgen/internal/prompts"

	"github.com/spf13/viper"
)

type Config struct {
	GoogleAPIKey  string `mapstructure:"google_api_key"`
	Model         string `mapstructure:"model"`
	Prompt        string `mapstructure:"prompt"`
	Language      string `mapstructure:"language"`
	DetailLevel   string `mapstructure:"detail_level"`
	StageAllFiles bool   `mapstructure:"stage_all_files"`
}

func Load() (*Config, error) {
	viper.SetConfigName(".cgenrc")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("$HOME")

	defaultPrompt, err := prompts.DefaultBasePrompt()
	if err != nil {
		return nil, fmt.Errorf("error loading default prompt: %w", err)
	}

	viper.SetDefault("model", "gemini-2.5-flash-lite")
	viper.SetDefault("prompt", defaultPrompt)
	viper.SetDefault("language", "pt-BR")
	viper.SetDefault("detail_level", "Standard (header + concise body)")
	viper.SetDefault("stage_all_files", true)

	viper.AutomaticEnv() // Read from env vars (e.g., GOOGLE_API_KEY)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}

		viper.SetConfigName(".commitgenrc")
		if fallbackErr := viper.ReadInConfig(); fallbackErr != nil {
			if _, ok := fallbackErr.(viper.ConfigFileNotFoundError); !ok {
				return nil, fmt.Errorf("error reading config file: %w", fallbackErr)
			}
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode into struct: %w", err)
	}

	if cfg.GoogleAPIKey == "" {
		cfg.GoogleAPIKey = os.Getenv("GOOGLE_API_KEY")
	}

	if cfg.GoogleAPIKey == "" {
		return nil, fmt.Errorf("GOOGLE_API_KEY is required. Set it in .cgenrc/.commitgenrc or as an environment variable")
	}

	normalizedLanguage, err := normalizeLanguage(cfg.Language)
	if err != nil {
		return nil, err
	}
	cfg.Language = normalizedLanguage

	normalizedDetailLevel, err := normalizeDetailLevel(cfg.DetailLevel)
	if err != nil {
		return nil, err
	}
	cfg.DetailLevel = normalizedDetailLevel

	return &cfg, nil
}

func normalizeLanguage(language string) (string, error) {
	normalized := strings.TrimSpace(language)
	if normalized == "" {
		return "en-US", nil
	}

	normalized = strings.ToLower(strings.ReplaceAll(normalized, "_", "-"))
	normalized = strings.Split(normalized, ":")[0]
	normalized = strings.Split(normalized, ".")[0]

	switch normalized {
	case "en-us", "en":
		return "en-US", nil
	case "pt-br", "pt":
		return "pt-BR", nil
	default:
		return "", fmt.Errorf("invalid language %q. Supported values: en-US/en_us, pt-BR/pt_br", language)
	}
}

func normalizeDetailLevel(detailLevel string) (string, error) {
	normalized := strings.TrimSpace(detailLevel)
	if normalized == "" {
		return "Standard (header + concise body)", nil
	}

	normalized = strings.ToLower(strings.ReplaceAll(normalized, "_", " "))
	switch normalized {
	case "short", "short (just header)":
		return "Short (just header)", nil
	case "standard", "standard (header + concise body)":
		return "Standard (header + concise body)", nil
	case "detailed", "detailed (header + detailed body)":
		return "Detailed (header + detailed body)", nil
	default:
		return "", fmt.Errorf("invalid detail_level %q. Supported values: short, standard, detailed", detailLevel)
	}
}
