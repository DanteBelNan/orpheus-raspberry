package rfid

import (
	"context"
	"testing"
	"time"
)

type mockReader struct {
	tags []string
	pos  int
}

func (m *mockReader) WaitForTag(ctx context.Context) (string, error) {
	if m.pos >= len(m.tags) {
		<-ctx.Done()
		return "", ctx.Err()
	}
	tag := m.tags[m.pos]
	m.pos++
	return tag, nil
}

func (m *mockReader) WaitForRemoval(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func TestRun_callsOnTagForEachTag(t *testing.T) {
	reader := &mockReader{tags: []string{"04:AA:BB", "04:CC:DD"}}
	received := make([]string, 0)
	ctx, cancel := context.WithCancel(context.Background())

	go Run(ctx, reader, func(tagID string) {
		received = append(received, tagID)
		if len(received) == 2 {
			cancel()
		}
	})

	select {
	case <-ctx.Done():
		time.Sleep(10 * time.Millisecond)
	case <-time.After(2 * time.Second):
		t.Fatal("timeout: Run did not process all tags")
	}

	if len(received) != 2 {
		t.Fatalf("expected 2 tags, got %d", len(received))
	}
	if received[0] != "04:AA:BB" {
		t.Errorf("expected first tag 04:AA:BB, got %s", received[0])
	}
	if received[1] != "04:CC:DD" {
		t.Errorf("expected second tag 04:CC:DD, got %s", received[1])
	}
}

func TestRun_stopsOnContextCancel(t *testing.T) {
	reader := &mockReader{tags: []string{}}
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		Run(ctx, reader, func(tagID string) {})
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not stop after context was cancelled")
	}
}

func TestRun_stopsOnWaitForRemovalError(t *testing.T) {
	reader := &mockReader{tags: []string{"04:AA:BB"}}
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		Run(ctx, reader, func(tagID string) {
			cancel()
		})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not stop after WaitForRemoval error")
	}
}

func TestRun_passesCorrectTagID(t *testing.T) {
	const expectedTag = "04:FF:EE:DD"
	reader := &mockReader{tags: []string{expectedTag}}
	ctx, cancel := context.WithCancel(context.Background())

	var received string
	go Run(ctx, reader, func(tagID string) {
		received = tagID
		cancel()
	})

	select {
	case <-ctx.Done():
		time.Sleep(10 * time.Millisecond)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for tag")
	}

	if received != expectedTag {
		t.Errorf("expected %s, got %s", expectedTag, received)
	}
}
