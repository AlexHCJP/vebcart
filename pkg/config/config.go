package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	SecretKey []byte
}

func NewConfig() *Config {
	godotenv.Load(".env")

	return &Config{
		SecretKey: []byte(os.Getenv("SECRET_KEY")),
	}
}

var AppConfig = NewConfig()
