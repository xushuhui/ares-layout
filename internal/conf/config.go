package conf

import (
	"encoding/json"
	"fmt"
	"os"
)

type Bootstrap struct {
	Server   Server   `json:"server"`
	Database Database `json:"database"`
	Redis    Redis    `json:"redis"`
}

type Server struct {
	Port string `json:"port"`
}

type Database struct {
	DSN string `json:"dsn"`
}

type Redis struct {
	Addr     string `json:"addr"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}

func LoadBootstrap() (*Bootstrap, error) {
	data, err := os.ReadFile("config/config.json")
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Bootstrap
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	return &cfg, nil
}
