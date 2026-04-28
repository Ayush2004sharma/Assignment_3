package main

import (
	"encoding/json"
	"os"
)

type Config struct {
	ServerURL string `json:"server_url"`
	Interval  int    `json:"interval"`
}

func LoadConfig() Config {
	data, err := os.ReadFile("config.json")
	if err != nil {
		panic("Failed to read config.json")
	}

	var cfg Config
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		panic("Invalid config format")
	}

	return cfg
}