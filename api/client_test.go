package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) (*Client, func()) {
	t.Helper()
	server := httptest.NewServer(handler)
	client := NewClient(server.URL, "aa:bb:cc:dd:ee:ff", "test-key")
	return client, server.Close
}

// Heartbeat

func TestHeartbeat_success(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/devices/heartbeat" {
			t.Errorf("expected /devices/heartbeat, got %s", r.URL.Path)
		}
		if r.Header.Get("X-Device-Key") != "test-key" {
			t.Errorf("wrong X-Device-Key header")
		}
		var body HeartbeatRequest
		json.NewDecoder(r.Body).Decode(&body)
		if body.DeviceID != "aa:bb:cc:dd:ee:ff" {
			t.Errorf("expected device_id aa:bb:cc:dd:ee:ff, got %s", body.DeviceID)
		}
		w.WriteHeader(http.StatusOK)
	})
	defer teardown()

	if err := client.Heartbeat(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestHeartbeat_deviceNotFound(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"detail": "device not found"})
	})
	defer teardown()

	if err := client.Heartbeat(); err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

func TestHeartbeat_spotifyUnavailable(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})
	defer teardown()

	if err := client.Heartbeat(); err == nil {
		t.Fatal("expected error for 502, got nil")
	}
}

func TestHeartbeat_networkError(t *testing.T) {
	client := NewClient("http://127.0.0.1:1", "aa:bb:cc:dd:ee:ff", "test-key")
	if err := client.Heartbeat(); err == nil {
		t.Fatal("expected error for unreachable server, got nil")
	}
}

// Play

func TestPlay_playing(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/play/" {
			t.Errorf("expected /play/, got %s", r.URL.Path)
		}
		if r.Header.Get("X-Device-Key") != "test-key" {
			t.Errorf("wrong X-Device-Key header")
		}
		var body PlayRequest
		json.NewDecoder(r.Body).Decode(&body)
		if body.TagID != "04:A2:B3:C4" {
			t.Errorf("expected tag_id 04:A2:B3:C4, got %s", body.TagID)
		}
		if body.DeviceID != "aa:bb:cc:dd:ee:ff" {
			t.Errorf("expected device_id aa:bb:cc:dd:ee:ff, got %s", body.DeviceID)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "playing"})
	})
	defer teardown()

	result, err := client.Play("04:A2:B3:C4")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Status != StatusPlaying {
		t.Errorf("expected StatusPlaying, got %v", result.Status)
	}
}

func TestPlay_registered(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"status": "registered", "detail": "new vinyl created"})
	})
	defer teardown()

	result, err := client.Play("04:A2:B3:C4")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Status != StatusRegistered {
		t.Errorf("expected StatusRegistered, got %v", result.Status)
	}
	if result.Detail != "new vinyl created" {
		t.Errorf("expected detail 'new vinyl created', got %s", result.Detail)
	}
}

func TestPlay_pending(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"status": "pending", "detail": "vinyl has no album assigned"})
	})
	defer teardown()

	result, err := client.Play("04:A2:B3:C4")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Status != StatusPending {
		t.Errorf("expected StatusPending, got %v", result.Status)
	}
	if result.Detail != "vinyl has no album assigned" {
		t.Errorf("expected detail 'vinyl has no album assigned', got %s", result.Detail)
	}
}

func TestPlay_deviceNotFound(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"detail": "device not registered"})
	})
	defer teardown()

	_, err := client.Play("04:A2:B3:C4")
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

func TestPlay_spotifyUnavailable(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"detail": "spotify unavailable"})
	})
	defer teardown()

	_, err := client.Play("04:A2:B3:C4")
	if err == nil {
		t.Fatal("expected error for 502, got nil")
	}
}

func TestPlay_networkError(t *testing.T) {
	client := NewClient("http://127.0.0.1:1", "aa:bb:cc:dd:ee:ff", "test-key")
	_, err := client.Play("04:A2:B3:C4")
	if err == nil {
		t.Fatal("expected error for unreachable server, got nil")
	}
}

// GetAuth

func TestGetAuth_success(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/devices/auth" {
			t.Errorf("expected /devices/auth, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("device_id") != "aa:bb:cc:dd:ee:ff" {
			t.Errorf("expected device_id aa:bb:cc:dd:ee:ff, got %s", r.URL.Query().Get("device_id"))
		}
		if r.Header.Get("X-Device-Key") != "test-key" {
			t.Errorf("wrong X-Device-Key header")
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"access_token": "BQC_test_token",
			"device_name":  "Orpheus",
			"expires_at":   "2026-08-09T15:00:00Z",
		})
	})
	defer teardown()

	result, err := client.GetAuth()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.AccessToken != "BQC_test_token" {
		t.Errorf("expected access_token BQC_test_token, got %s", result.AccessToken)
	}
	if result.DeviceName != "Orpheus" {
		t.Errorf("expected device_name Orpheus, got %s", result.DeviceName)
	}
}

func TestGetAuth_deviceNotFound(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"detail": "device not registered"})
	})
	defer teardown()

	_, err := client.GetAuth()
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

func TestGetAuth_spotifyError(t *testing.T) {
	client, teardown := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})
	defer teardown()

	_, err := client.GetAuth()
	if err == nil {
		t.Fatal("expected error for 502, got nil")
	}
}

func TestGetAuth_networkError(t *testing.T) {
	client := NewClient("http://127.0.0.1:1", "aa:bb:cc:dd:ee:ff", "test-key")
	_, err := client.GetAuth()
	if err == nil {
		t.Fatal("expected error for unreachable server, got nil")
	}
}
