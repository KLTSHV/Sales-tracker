package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	DatabaseURL string
	Port        string
	Debug       bool
}

type tomlConfig struct {
	DatabaseURL string `toml:"database_url"`
	Port        string `toml:"port"`
	Debug       *bool  `toml:"debug"`
}

func MustLoadConfig() Config {
	cfg := Config{
		Port:  "8080",
		Debug: true,
	}

	if path := os.Getenv("CONFIG_TOML"); path != "" {
		var tc tomlConfig
		if _, err := toml.DecodeFile(path, &tc); err != nil {
			log.Fatalf("read CONFIG_TOML=%s: %v", path, err)
		}
		if tc.DatabaseURL != "" {
			cfg.DatabaseURL = tc.DatabaseURL
		}
		if tc.Port != "" {
			cfg.Port = tc.Port
		}
		if tc.Debug != nil {
			cfg.Debug = *tc.Debug
		}
	}

	if v := os.Getenv("DATABASE_URL"); v != "" {
		cfg.DatabaseURL = v
	}
	cfg.Port = getenv("PORT", cfg.Port)
	cfg.Debug = getenvBool("DEBUG", cfg.Debug)

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required (set in .env or config.toml)")
	}
	return cfg
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func getenvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		log.Fatalf("env %s must be bool: %v", key, err)
	}
	return b
}

func _(_ time.Duration) {}
