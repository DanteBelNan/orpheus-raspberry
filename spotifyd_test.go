package main

import (
	"os/exec"
	"testing"
	"time"
)

func TestSpotifydManager_IsAlive_returnsFalseWithNoCmd(t *testing.T) {
	mgr := &SpotifydManager{}
	if mgr.IsAlive() {
		t.Fatal("expected IsAlive false with nil cmd")
	}
}

func TestSpotifydManager_Stop_doesNotPanicWithNoCmd(t *testing.T) {
	mgr := &SpotifydManager{}
	mgr.Stop()
}

func TestSpotifydManager_Wait_returnsNilWithNoCmd(t *testing.T) {
	mgr := &SpotifydManager{}
	if err := mgr.Wait(); err != nil {
		t.Fatalf("expected nil with no cmd, got %v", err)
	}
}

func TestSpotifydManager_IsAlive_returnsTrueWhileRunning(t *testing.T) {
	mgr := &SpotifydManager{cmd: exec.Command("sleep", "60")}
	if err := mgr.cmd.Start(); err != nil {
		t.Skipf("cannot start sleep: %v", err)
	}
	defer mgr.Stop()

	if !mgr.IsAlive() {
		t.Error("expected IsAlive true while process is running")
	}
}

func TestSpotifydManager_Stop_killsRunningProcess(t *testing.T) {
	mgr := &SpotifydManager{cmd: exec.Command("sleep", "60")}
	if err := mgr.cmd.Start(); err != nil {
		t.Skipf("cannot start sleep: %v", err)
	}

	mgr.Stop()
	mgr.cmd.Wait() // reap zombie so Signal(0) reflects true exit
	time.Sleep(10 * time.Millisecond)

	if mgr.IsAlive() {
		t.Error("expected IsAlive false after Stop")
	}
}

func TestSpotifydManager_Wait_returnsWhenProcessExits(t *testing.T) {
	mgr := &SpotifydManager{cmd: exec.Command("sleep", "0")}
	if err := mgr.cmd.Start(); err != nil {
		t.Skipf("cannot start sleep: %v", err)
	}

	if err := mgr.Wait(); err != nil {
		t.Fatalf("unexpected error from Wait: %v", err)
	}
}
