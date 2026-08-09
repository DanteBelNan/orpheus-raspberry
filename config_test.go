package main

import (
	"os"
	"strings"
	"testing"
)

func TestNewConfig_valid(t *testing.T) {
	r := strings.NewReader(`{
	"device_id": "aa:bb:cc:dd:ee:ff",
	"api_base_url": "https://127.0.0.1:8000",
	"shutdown_gpio_pin": 17
	}`)

	cfg, err := NewConfig(r)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DeviceID != "aa:bb:cc:dd:ee:ff" {
		t.Fatal("Device ID should be aa:bb:cc:dd:ee:ff")
	}
	if cfg.APIBaseURL != "https://127.0.0.1:8000" {
		t.Fatal("API URL should be https://127.0.0.1:8000")
	}
	if cfg.ShutdownGPIOPin != 17 {
		t.Fatal("ShutdownGPIOPin should be 17")
	}
}

func TestNewConfig_invalidJSON(t *testing.T) {
	r := strings.NewReader(`{invalid json`)
	_, err := NewConfig(r)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestNewConfigFromFile_valid(t *testing.T) {
	f, err := os.CreateTemp("", "config-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.WriteString(`{"device_id":"aa:bb","api_base_url":"http://127.0.0.1:8000","shutdown_gpio_pin":17}`)
	f.Close()

	cfg, err := NewConfigFromFile(f.Name())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config: %v", err)
	}
}

func TestNewConfigFromFile_notFound(t *testing.T) {
	_, err := NewConfigFromFile("/nonexistent/config.json")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestNewConfig_missingDeviceID(t *testing.T) {
	r := strings.NewReader(`{
		"api_base_url": "http://127.0.0.1:8000",
		"shutdown_gpio_pin": 17
	}`)

	cfg, err := NewConfig(r)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for missing device_id, got nil")
	}
}

func TestNewConfig_missingAPIBaseURL(t *testing.T) {
	r := strings.NewReader(`{
		"device_id": "aa:bb:cc:dd:ee:ff",
		"shutdown_gpio_pin": 17
	}`)

	cfg, err := NewConfig(r)
	if err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error for missing api_base_url, got nil")
	}
}
