package config

import (
	"encoding/json"
	"fmt"
	"os"
	"url-shortener/backend/internal/constants"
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
	URL          string `json:"url"`
	TTLInSeconds int    `json:"ttl_in_seconds"`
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
		return fmt.Errorf("%w: %v", constants.ErrConfigFileOpenFailed, err)
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	ApplicationConfig = &Config{}

	if err := decoder.Decode(ApplicationConfig); err != nil {
		return fmt.Errorf("%w: %v", constants.ErrConfigDecodeFailed, err)
	}

	// Validate required fields
	if err := ApplicationConfig.Validate(); err != nil {
		return fmt.Errorf("%w: %v", constants.ErrConfigValidationFailed, err)
	}

	return nil
}

func (c *Config) Validate() error {
	if c.Database.URL == "" {
		return constants.ErrConfigDatabaseURLRequired
	}
	if c.Redis.URL == "" {
		return constants.ErrConfigRedisURLRequired
	}
	if c.JWT.Secret == "" {
		return constants.ErrConfigJWTSecretRequired
	}
	if c.Redis.TTLInSeconds <= 0 {
		return constants.ErrConfigRedisTTLInSecondsNonZero
	}
	return nil
}
