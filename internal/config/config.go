package config

import (
	"log"
	"os"
)

type Config struct {
	PORT                 string
	DB_URL               string
	APP_ENV              string
	ACCESS_TOKEN_SECRET  string
	REFRESH_TOKEN_SECRET string
}

func Load() *Config {

	cfg := &Config{
		PORT:                 getEnv("PORT", "8080"),
		DB_URL:               getEnv("DATABASE_URL", ""),
		APP_ENV:              getEnv("APP_ENV", ""),
		ACCESS_TOKEN_SECRET:  getEnv("ACCESS_TOKEN_SECRET", ""),
		REFRESH_TOKEN_SECRET: getEnv("REFRESH_TOKEN_SECRET", ""),
	}
	if cfg.APP_ENV == "" || cfg.DB_URL == "" || cfg.PORT == "" {
		log.Fatal("missing required  environmental variables")
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
