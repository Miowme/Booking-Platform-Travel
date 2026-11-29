package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	AppPort              string
	DBHost               string
	DBPort               string
	DBUser               string
	DBPassword           string
	DBName               string
	DBSSLMode            string
	RedisAddr            string
	RedisPassword        string
	RedisDB              int
	SearchCacheTTLSecond int
}

func Load() (*Config, error) {
	redisDB, err := strconv.Atoi(os.Getenv("REDIS_DB"))
	if err != nil || redisDB < 0 {
		redisDB = 0
	}

	ttlSec, err := strconv.Atoi(os.Getenv("SEARCH_CACHE_TTL_SECONDS"))
	if err != nil || ttlSec <= 0 {
		ttlSec = 90
	}

	cfg := &Config{
		AppPort:              os.Getenv("INVENTORY_PORT"),
		DBHost:               os.Getenv("DB_HOST"),
		DBPort:               os.Getenv("DB_PORT"),
		DBUser:               os.Getenv("DB_USER"),
		DBPassword:           os.Getenv("DB_PASSWORD"),
		DBName:               os.Getenv("INVENTORY_DB_NAME"),
		DBSSLMode:            os.Getenv("DB_SSLMODE"),
		RedisAddr:            os.Getenv("REDIS_ADDR"),
		RedisPassword:        os.Getenv("REDIS_PASSWORD"),
		RedisDB:              redisDB,
		SearchCacheTTLSecond: ttlSec,
	}

	if cfg.AppPort == "" {
		cfg.AppPort = "8082"
	}
	if cfg.RedisAddr == "" {
		cfg.RedisAddr = "localhost:6379"
	}
	if cfg.DBHost == "" || cfg.DBName == "" || cfg.DBUser == "" {
		return nil, fmt.Errorf("database environment variables are incomplete")
	}

	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}