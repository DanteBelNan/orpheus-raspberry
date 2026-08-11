package main

import (
	"context"
	"log"
	"time"

	"github.com/DanteBelNan/orpheus-raspberry/api"
)

type spotifydController interface {
	Wait() error
	Start(token, deviceName string) error
}

func getAuthWithRetry(ctx context.Context, client api.APIClient, retryAfter time.Duration) (api.AuthResponse, error) {
	for {
		auth, err := client.GetAuth()
		if err == nil {
			return auth, nil
		}
		log.Printf("getAuth failed: %v, retrying in %s", err, retryAfter)
		select {
		case <-time.After(retryAfter):
		case <-ctx.Done():
			return api.AuthResponse{}, ctx.Err()
		}
	}
}

func watchSpotifyd(ctx context.Context, client api.APIClient, mgr spotifydController) {
	for {
		mgr.Wait()
		if ctx.Err() != nil {
			return
		}
		log.Printf("spotifyd died, restarting")
		auth, err := client.GetAuth()
		if err != nil {
			log.Printf("getAuth failed on restart: %v", err)
			continue
		}
		mgr.Start(auth.AccessToken, auth.DeviceName)
		client.Heartbeat()
	}
}
