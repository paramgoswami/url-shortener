package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	Redis    RedisConfig    `json:"redis"`
	JWT      JWTConfig      `json:"jwt"`
	Cors     CorsConfig     `json:"cors"`
}

type ServerConfig struct {
	Port string `json:"port"`
	Host string `json:"host"`
}

type DatabaseConfig struct {
	URL string `json:"url"`
}

type RedisConfig struct {
	URL string `json:"url"`
}

type JWTConfig struct {
	Secret          string `json:"secret"`
	ExpirationHours int    `json:"expiration_hours"`
}

type CorsConfig struct {
	AllowedOrigins []string `json:"allowed_origins"`
}

var ApplicationConfig *Config

func Load(configPath string) error {
	if configPath == "" {
		configPath = "config/config.json"
	}
	file, err := os.Open(configPath)
	if err != nil {
		return fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	ApplicationConfig = &Config{}

	if err := decoder.Decode(ApplicationConfig); err != nil {
		return fmt.Errorf("failed to decode config file: %w", err)
	}

	// Validate required fields
	if err := ApplicationConfig.Validate(); err != nil {
		return fmt.Errorf("config validation failed: %w", err)
	}

	return nil
}

func (c *Config) Validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("database.url is required")
	}
	if c.Redis.URL == "" {
		return fmt.Errorf("redis.url is required")
	}
	if c.JWT.Secret == "" {
		return fmt.Errorf("jwt.secret is required")
	}
	return nil
}
