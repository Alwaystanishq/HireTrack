package config

import (
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI  string
	JWTSecret string
	Port      string
}

func Load() Config {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	cfg := Config{
		MongoURI:  os.Getenv("MONGODB_URI"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		Port:      os.Getenv("PORT"),
	}
	if cfg.MongoURI == "" || cfg.JWTSecret == "" {
		log.Fatal("MONGODB_URI and JWT_SECRET must be set")
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	return cfg
}
