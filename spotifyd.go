package main

import (
	"os"
	"os/exec"
	"syscall"
)

type SpotifydManager struct {
	cmd *exec.Cmd
}

func (s *SpotifydManager) Start(token string, deviceName string) error {
	s.cmd = exec.Command("spotifyd",
		"--no-daemon",
		"--token", token,
		"--device-name", deviceName,
	)
	s.cmd.Stdout = os.Stdout
	s.cmd.Stderr = os.Stderr
	return s.cmd.Start()
}

func (s *SpotifydManager) Stop() {
	if s.cmd != nil && s.cmd.Process != nil {
		s.cmd.Process.Kill()
	}
}

func (s *SpotifydManager) IsAlive() bool {
	if s.cmd == nil || s.cmd.Process == nil {
		return false
	}
	return s.cmd.Process.Signal(syscall.Signal(0)) == nil
}

func (s *SpotifydManager) Wait() error {
	if s.cmd == nil {
		return nil
	}
	return s.cmd.Wait()
}
