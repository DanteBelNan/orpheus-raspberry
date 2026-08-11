package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DanteBelNan/orpheus-raspberry/api"
	"github.com/DanteBelNan/orpheus-raspberry/audio"
	"github.com/DanteBelNan/orpheus-raspberry/gpio"
	"github.com/DanteBelNan/orpheus-raspberry/rfid"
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := api.NewClient(cfg.APIBaseURL, cfg.DeviceID, deviceAPIKey)
	reader := rfid.New()
	player := audio.New("sounds/")
	handler := NewTagHandler(client, player)

	go rfid.Run(ctx, reader, handler.Handle)

	gpioctrl := gpio.New()
	if err := gpioctrl.WatchShutdown(cfg.ShutdownGPIOPin, cancel); err != nil {
		log.Printf("gpio shutdown watcher failed: %v", err)
	}

	auth, err := getAuthWithRetry(ctx, client, 5*time.Second)
	if err != nil {
		log.Fatal(err)
	}
	spotifydMgr := &SpotifydManager{}
	spotifydMgr.Start(auth.AccessToken, auth.DeviceName)
	time.Sleep(3 * time.Second)
	client.Heartbeat()
	go watchSpotifyd(ctx, client, spotifydMgr)
	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down")
}
