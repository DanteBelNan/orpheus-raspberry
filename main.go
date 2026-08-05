package main

import (
	"log"
)

var deviceAPIKey string

func main() {
	cfg, err := NewConfigFromFile("config.json")
	if err != nil {
		log.Fatal(err)
	}
	err = cfg.Validate()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("orpheus starting - device: %s api: %s", cfg.DeviceID, cfg.APIBaseURL)
}
