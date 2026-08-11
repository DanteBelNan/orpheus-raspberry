package main

import (
	"fmt"
	"testing"

	"github.com/DanteBelNan/orpheus-raspberry/api"
	"github.com/DanteBelNan/orpheus-raspberry/audio"
)

// mocks

type mockAPIClient struct {
	result api.PlayResult
	err    error
}

func (m *mockAPIClient) Heartbeat() error { return nil }
func (m *mockAPIClient) GetAuth() (api.AuthResponse, error) {
	return api.AuthResponse{}, nil
}
func (m *mockAPIClient) Play(tagID string) (api.PlayResult, error) {
	return m.result, m.err
}

type mockAudioPlayer struct {
	played []audio.Sound
}

func (m *mockAudioPlayer) Play(sound audio.Sound) error {
	m.played = append(m.played, sound)
	return nil
}

// helpers

func newHandler(result api.PlayResult, err error) (*TagHandler, *mockAudioPlayer) {
	client := &mockAPIClient{result: result, err: err}
	player := &mockAudioPlayer{}
	return NewTagHandler(client, player), player
}

// tests

func TestHandle_playing_noSound(t *testing.T) {
	handler, player := newHandler(api.PlayResult{Status: api.StatusPlaying}, nil)
	handler.Handle("04:AA:BB")

	if len(player.played) != 0 {
		t.Errorf("expected no sound for StatusPlaying, got %v", player.played)
	}
}

func TestHandle_registered_playsChime(t *testing.T) {
	handler, player := newHandler(api.PlayResult{Status: api.StatusRegistered, Detail: "new vinyl"}, nil)
	handler.Handle("04:AA:BB")

	if len(player.played) != 1 || player.played[0] != audio.SoundChime {
		t.Errorf("expected SoundChime, got %v", player.played)
	}
}

func TestHandle_pending_playsPending(t *testing.T) {
	handler, player := newHandler(api.PlayResult{Status: api.StatusPending, Detail: "no album"}, nil)
	handler.Handle("04:AA:BB")

	if len(player.played) != 1 || player.played[0] != audio.SoundPending {
		t.Errorf("expected SoundPending, got %v", player.played)
	}
}

func TestHandle_apiError_playsError(t *testing.T) {
	handler, player := newHandler(api.PlayResult{}, fmt.Errorf("connection refused"))
	handler.Handle("04:AA:BB")

	if len(player.played) != 1 || player.played[0] != audio.SoundError {
		t.Errorf("expected SoundError, got %v", player.played)
	}
}
