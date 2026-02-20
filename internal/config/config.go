package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Route struct {
	From  string `yaml:"from"`
	To    string `yaml:"to"`
	Label string `yaml:"label"`
}

type Config struct {
	Routes         []Route `yaml:"routes"`
	Adults         int     `yaml:"adults"`
	Currency       string  `yaml:"currency"`
	SearchDaysAhead []int  `yaml:"search_days_ahead"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if cfg.Adults == 0 {
		cfg.Adults = 1
	}
	if cfg.Currency == "" {
		cfg.Currency = "IDR"
	}
	if len(cfg.SearchDaysAhead) == 0 {
		cfg.SearchDaysAhead = []int{7, 14, 30}
	}

	return &cfg, nil
}
