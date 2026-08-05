package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Config struct {
	DeviceID        string `json:"device_id"`
	APIBaseURL      string `json:"api_base_url"`
	ShutdownGPIOPin int    `json:"shutdown_gpio_pin"`
}

func NewConfig(data io.Reader) (*Config, error) {
	var cfg Config
	if err := json.NewDecoder(data).Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func NewConfigFromFile(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return NewConfig(f)
}

func (c *Config) Validate() error {
	if c.DeviceID == "" {
		return fmt.Errorf("device_id is required")
	}
	if c.APIBaseURL == "" {
		return fmt.Errorf("api_base_url is required")
	}
	return nil
}
