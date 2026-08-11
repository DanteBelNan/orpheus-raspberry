//go:build dev

package gpio

import "testing"

func TestNoopController_WatchShutdown_returnsNoError(t *testing.T) {
	ctrl := New()
	if err := ctrl.WatchShutdown(17, func() {}); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestNoopController_WatchShutdown_doesNotCallTrigger(t *testing.T) {
	ctrl := New()
	called := false
	ctrl.WatchShutdown(17, func() { called = true })
	if called {
		t.Fatal("expected onTrigger not to be called in noop")
	}
}
