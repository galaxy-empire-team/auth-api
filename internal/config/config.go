package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Server Server `envconfig:"SERVER"`
	PgConn PgConn `envconfig:"PG"`
	App    App    `envconfig:"APP"`
	Cypher Cypher `envconfig:"CYPHER"`
}

func New() (Config, error) {
	var cfg Config

	err := envconfig.Process("", &cfg)
	if err != nil {
		return Config{}, fmt.Errorf("envconfig.Process(): %w", err)
	}

	return cfg, nil
}
