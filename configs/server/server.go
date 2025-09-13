package server

import (
	"github.com/caarlos0/env/v11"
	"log"
)

type Config struct {
	Port string `env:"SERVER_PORT"`
}

func LoadFromEnv() Config {
	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		log.Fatal("Error parsing server config:", err)
	}

	return cfg
}
