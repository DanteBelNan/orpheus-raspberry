package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/DanteBelNan/orpheus-raspberry/api"
)

// mocks

type bootMockClient struct {
	getAuthResults []bootGetAuthResult
	getAuthCalls   int
	heartbeatCount int
}

type bootGetAuthResult struct {
	auth api.AuthResponse
	err  error
}

func (m *bootMockClient) GetAuth() (api.AuthResponse, error) {
	idx := m.getAuthCalls
	m.getAuthCalls++
	if idx >= len(m.getAuthResults) {
		return api.AuthResponse{}, fmt.Errorf("unexpected GetAuth call #%d", idx+1)
	}
	return m.getAuthResults[idx].auth, m.getAuthResults[idx].err
}

func (m *bootMockClient) Heartbeat() error {
	m.heartbeatCount++
	return nil
}

func (m *bootMockClient) Play(tagID string) (api.PlayResult, error) {
	return api.PlayResult{}, nil
}

type mockSpotifyd struct {
	crashCh    chan struct{}
	started    int
	startToken string
	startName  string
}

func newMockSpotifyd() *mockSpotifyd {
	return &mockSpotifyd{crashCh: make(chan struct{}, 10)}
}

func (m *mockSpotifyd) Wait() error {
	<-m.crashCh
	return nil
}

func (m *mockSpotifyd) Start(token, deviceName string) error {
	m.started++
	m.startToken = token
	m.startName = deviceName
	return nil
}

func (m *mockSpotifyd) crash() { m.crashCh <- struct{}{} }

// getAuthWithRetry tests

func TestGetAuthWithRetry_successOnFirstTry(t *testing.T) {
	client := &bootMockClient{
		getAuthResults: []bootGetAuthResult{
			{auth: api.AuthResponse{AccessToken: "token123", DeviceName: "Orpheus"}, err: nil},
		},
	}
	auth, err := getAuthWithRetry(context.Background(), client, time.Millisecond)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if auth.AccessToken != "token123" {
		t.Errorf("expected token123, got %s", auth.AccessToken)
	}
	if auth.DeviceName != "Orpheus" {
		t.Errorf("expected Orpheus, got %s", auth.DeviceName)
	}
}

func TestGetAuthWithRetry_retriesOnFailureThenSucceeds(t *testing.T) {
	client := &bootMockClient{
		getAuthResults: []bootGetAuthResult{
			{err: fmt.Errorf("temporary error")},
			{err: fmt.Errorf("still failing")},
			{auth: api.AuthResponse{AccessToken: "token_after_retry"}, err: nil},
		},
	}
	auth, err := getAuthWithRetry(context.Background(), client, time.Millisecond)
	if err != nil {
		t.Fatalf("expected no error after retries, got %v", err)
	}
	if client.getAuthCalls != 3 {
		t.Errorf("expected 3 GetAuth calls, got %d", client.getAuthCalls)
	}
	if auth.AccessToken != "token_after_retry" {
		t.Errorf("expected token_after_retry, got %s", auth.AccessToken)
	}
}

func TestGetAuthWithRetry_returnsOnContextCancel(t *testing.T) {
	client := &bootMockClient{
		getAuthResults: []bootGetAuthResult{
			{err: fmt.Errorf("always failing")},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := getAuthWithRetry(ctx, client, time.Millisecond)
	if err == nil {
		t.Fatal("expected error on context cancel, got nil")
	}
}

func TestGetAuthWithRetry_contexCancelDuringRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	client := &bootMockClient{
		getAuthResults: []bootGetAuthResult{
			{err: fmt.Errorf("fail")},
		},
	}

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	_, err := getAuthWithRetry(ctx, client, time.Second)
	if err == nil {
		t.Fatal("expected error when context cancelled during retry wait")
	}
}

// watchSpotifyd tests

func TestWatchSpotifyd_restartsOnCrash(t *testing.T) {
	mgr := newMockSpotifyd()
	client := &bootMockClient{
		getAuthResults: []bootGetAuthResult{
			{auth: api.AuthResponse{AccessToken: "new_token", DeviceName: "Orpheus"}, err: nil},
			{auth: api.AuthResponse{AccessToken: "new_token", DeviceName: "Orpheus"}, err: nil},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		watchSpotifyd(ctx, client, mgr)
		close(done)
	}()

	mgr.crash()
	time.Sleep(30 * time.Millisecond)

	cancel()
	mgr.crash()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("watchSpotifyd did not exit")
	}

	if mgr.started < 1 {
		t.Errorf("expected at least 1 Start call, got %d", mgr.started)
	}
	if mgr.startToken != "new_token" {
		t.Errorf("expected new_token, got %s", mgr.startToken)
	}
	if client.heartbeatCount < 1 {
		t.Errorf("expected at least 1 Heartbeat call, got %d", client.heartbeatCount)
	}
}

func TestWatchSpotifyd_skipsRestartOnAuthFailure(t *testing.T) {
	mgr := newMockSpotifyd()
	client := &bootMockClient{
		getAuthResults: []bootGetAuthResult{
			{err: fmt.Errorf("auth unavailable")},
			{err: fmt.Errorf("auth unavailable")},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		watchSpotifyd(ctx, client, mgr)
		close(done)
	}()

	mgr.crash()
	time.Sleep(30 * time.Millisecond)

	cancel()
	mgr.crash()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("watchSpotifyd did not exit")
	}

	if mgr.started != 0 {
		t.Errorf("expected 0 Start calls on auth failure, got %d", mgr.started)
	}
	if client.heartbeatCount != 0 {
		t.Errorf("expected 0 Heartbeat calls on auth failure, got %d", client.heartbeatCount)
	}
}

func TestWatchSpotifyd_exitsOnContextCancel(t *testing.T) {
	mgr := newMockSpotifyd()
	client := &bootMockClient{}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		watchSpotifyd(ctx, client, mgr)
		close(done)
	}()

	cancel()
	mgr.crash()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("watchSpotifyd did not exit after context cancel")
	}
}
