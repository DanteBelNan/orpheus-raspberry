package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type PlayStatus int

const (
	StatusPlaying    PlayStatus = 200
	StatusRegistered PlayStatus = 201
	StatusPending    PlayStatus = 202
)

type Vinyl struct {
	Name   string
	Album  string
	ArtURL string
}

type PlayResult struct {
	Status PlayStatus
	Detail string
	Vinyl  *Vinyl
}

type HeartbeatRequest struct {
	DeviceID string `json:"device_id"`
}

type PlayRequest struct {
	DeviceID string `json:"device_id"`
	TagID    string `json:"tag_id"`
}

type PlayResponse struct {
	Detail string `json:"detail"`
}

type APIClient interface {
	Heartbeat() error
	Play(tagID string) (PlayResult, error)
}

type Client struct {
	baseURL   string
	deviceID  string
	deviceKey string
}

func NewClient(baseURL string, deviceID string, deviceKey string) *Client {
	return &Client{
		baseURL:   baseURL,
		deviceID:  deviceID,
		deviceKey: deviceKey,
	}
}

func (c *Client) Heartbeat() error {
	hbReq := HeartbeatRequest{DeviceID: c.deviceID}
	b, err := json.Marshal(hbReq)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", c.baseURL+"/devices/heartbeat", bytes.NewBuffer(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-Key", c.deviceKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}
	return nil
}

func (c *Client) Play(tagID string) (PlayResult, error) {
	pReq := PlayRequest{
		DeviceID: c.deviceID,
		TagID:    tagID,
	}
	b, err := json.Marshal(pReq)
	if err != nil {
		return PlayResult{}, err
	}
	req, err := http.NewRequest("POST", c.baseURL+"/play/", bytes.NewBuffer(b))
	if err != nil {
		return PlayResult{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-Key", c.deviceKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return PlayResult{}, err
	}
	defer resp.Body.Close()
	var respBody PlayResponse
	json.NewDecoder(resp.Body).Decode(&respBody)
	switch resp.StatusCode {
	case http.StatusOK:
		return PlayResult{Status: StatusPlaying}, nil
	case http.StatusCreated:
		return PlayResult{Status: StatusRegistered, Detail: respBody.Detail}, nil
	case http.StatusAccepted:
		return PlayResult{Status: StatusPending, Detail: respBody.Detail}, nil
	}
	return PlayResult{}, fmt.Errorf("bad status: %s", resp.Status)
}
