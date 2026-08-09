package audio

import "testing"

func TestPlay_unknownSound_returnsError(t *testing.T) {
	p := New("sounds/")
	if err := p.Play(Sound(99)); err == nil {
		t.Fatal("expected error for unknown sound, got nil")
	}
}

func TestPlay_chime_returnsNil(t *testing.T) {
	p := New("sounds/")
	if err := p.Play(SoundChime); err != nil {
		t.Fatalf("expected nil for SoundChime, got %v", err)
	}
}

func TestPlay_pending_returnsNil(t *testing.T) {
	p := New("sounds/")
	if err := p.Play(SoundPending); err != nil {
		t.Fatalf("expected nil for SoundPending, got %v", err)
	}
}

func TestPlay_error_returnsNil(t *testing.T) {
	p := New("sounds/")
	if err := p.Play(SoundError); err != nil {
		t.Fatalf("expected nil for SoundError, got %v", err)
	}
}
