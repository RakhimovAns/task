package config

import (
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	RestServerPort int `env:"REST_SERVER_PORT" env-default:"8080"`
}

func New() *Config {
	cfg := Config{}
	err := cleanenv.ReadConfig("./configs/local.env", &cfg)
	if err != nil {
		return nil
	}

	return &cfg
}

var cfg = New()
