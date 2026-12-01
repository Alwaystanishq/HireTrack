package config

import (
	"errors"
	"log"
	"os"
	"strings"
)

type Config struct {
	MongoURI  string
	JWTSecret string
	Port      string
}

func Load() Config {
	if err := loadEnvFile(".env"); err != nil {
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

func loadEnvFile(path string) error {
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(contents), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found || strings.TrimSpace(key) == "" {
			return errors.New("invalid .env entry")
		}
		key = strings.TrimSpace(key)
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, strings.Trim(strings.TrimSpace(value), "\"'")); err != nil {
				return err
			}
		}
	}
	return nil
}
