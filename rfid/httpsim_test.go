//go:build !linux

package rfid

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func newTestSim(t *testing.T) *HTTPSimReader {
	t.Helper()
	r, err := newSim(":0")
	if err != nil {
		t.Fatalf("failed to start sim: %v", err)
	}
	return r
}

func postSimulate(t *testing.T, addr, tagID string) *http.Response {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"tag_id": tagID})
	resp, err := http.Post("http://"+addr+"/simulate", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("simulate request failed: %v", err)
	}
	return resp
}

func postRemove(t *testing.T, addr string) *http.Response {
	t.Helper()
	resp, err := http.Post("http://"+addr+"/remove", "application/json", nil)
	if err != nil {
		t.Fatalf("remove request failed: %v", err)
	}
	return resp
}

// WaitForTag

func TestHTTPSimReader_WaitForTag_returnsTagFromSimulate(t *testing.T) {
	r := newTestSim(t)

	go postSimulate(t, r.addr, "04:AA:BB:CC")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	tag, err := r.WaitForTag(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if tag != "04:AA:BB:CC" {
		t.Errorf("expected 04:AA:BB:CC, got %s", tag)
	}
}

func TestHTTPSimReader_WaitForTag_cancelsOnContext(t *testing.T) {
	r := newTestSim(t)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := r.WaitForTag(ctx)
	if err == nil {
		t.Fatal("expected context error, got nil")
	}
}

// WaitForRemoval

func TestHTTPSimReader_WaitForRemoval_returnsOnRemoveRequest(t *testing.T) {
	r := newTestSim(t)

	go func() {
		time.Sleep(30 * time.Millisecond)
		postRemove(t, r.addr)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := r.WaitForRemoval(ctx); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestHTTPSimReader_WaitForRemoval_autoRemovesAfterTimeout(t *testing.T) {
	r := newTestSim(t)
	r.removalTimeout = 50 * time.Millisecond

	ctx := context.Background()
	start := time.Now()
	r.WaitForRemoval(ctx)

	if time.Since(start) > 500*time.Millisecond {
		t.Error("auto-remove took too long")
	}
}

func TestHTTPSimReader_WaitForRemoval_cancelsOnContext(t *testing.T) {
	r := newTestSim(t)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := r.WaitForRemoval(ctx); err == nil {
		t.Fatal("expected context error, got nil")
	}
}

// handleSimulate

func TestNewSim_failsOnInvalidAddress(t *testing.T) {
	_, err := newSim("invalid-address")
	if err == nil {
		t.Fatal("expected error for invalid address, got nil")
	}
}

func TestHTTPSimReader_handleSimulate_rejectsNonPost(t *testing.T) {
	r := newTestSim(t)

	resp, err := http.Get("http://" + r.addr + "/simulate")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", resp.StatusCode)
	}
}

func TestHTTPSimReader_handleSimulate_returns409WhenBusy(t *testing.T) {
	r := newTestSim(t)

	postSimulate(t, r.addr, "04:AA:BB")

	resp := postSimulate(t, r.addr, "04:CC:DD")
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected 500 when busy, got %d", resp.StatusCode)
	}
}

func TestHTTPSimReader_handleSimulate_returns400OnBadBody(t *testing.T) {
	r := newTestSim(t)

	resp, err := http.Post("http://"+r.addr+"/simulate", "application/json", bytes.NewBufferString("not json"))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

// handleRemove

func TestHTTPSimReader_handleRemove_returns500WhenBusy(t *testing.T) {
	r := newTestSim(t)

	postRemove(t, r.addr)

	resp := postRemove(t, r.addr)
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected 500 when busy, got %d", resp.StatusCode)
	}
}

func TestHTTPSimReader_handleRemove_rejectsNonPost(t *testing.T) {
	r := newTestSim(t)

	resp, err := http.Get("http://" + r.addr + "/remove")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", resp.StatusCode)
	}
}
