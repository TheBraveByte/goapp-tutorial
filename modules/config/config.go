package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/joho/godotenv"
)

const minKeyLength = 32

type Config struct {
	MongoURI string
	Key      []byte
	Addr     string
}

// Load reads .env if there is one. Variables that are already set win over it.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	cfg := Config{
		MongoURI: os.Getenv("MONGODB_URI"),
		Key:      []byte(os.Getenv("GOAPP_KEY")),
		Addr:     ":" + cmp.Or(os.Getenv("PORT"), "8080"),
	}
	if cfg.MongoURI == "" {
		return Config{}, errors.New("MONGODB_URI is not set")
	}
	if len(cfg.Key) < minKeyLength {
		return Config{}, fmt.Errorf("GOAPP_KEY must have at least %d characters", minKeyLength)
	}
	return cfg, nil
}
