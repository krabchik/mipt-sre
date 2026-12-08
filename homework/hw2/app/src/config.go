package main

import (
	"os"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Version   string `envconfig:"APP_VERSION"`
	Port      string `envconfig:"APP_PUBLIC_PORT"`
	AdminPort string `envconfig:"APP_ADMIN_PORT"`
	Hostname  string
}

func NewConfig() (*Config, error) {
	cfg := &Config{}

	err := envconfig.Process("APP_", cfg)
	if err != nil {
		return nil, err
	}

	hostname, err := os.Hostname()
	if err != nil {
		return nil, err
	}

	cfg.Hostname = hostname

	return cfg, nil
}
