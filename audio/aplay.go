package audio

import (
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
)

type AplayPlayer struct {
	soundsDir string
}

func New(soundsDir string) AudioPlayer {
	return &AplayPlayer{soundsDir: soundsDir}
}

var soundFiles = map[Sound]string{
	SoundChime:   "chime.wav",
	SoundPending: "pending.wav",
	SoundError:   "error.wav",
}

func (p *AplayPlayer) Play(sound Sound) error {
	file, ok := soundFiles[sound]
	if !ok {
		return fmt.Errorf("unknown sound %d", sound)
	}
	path := filepath.Join(p.soundsDir, file)
	log.Printf("[audio] playing sound %s", file)
	if err := exec.Command("aplay", path).Run(); err != nil {
		log.Printf("[audio] failed to play sound %s: %v", file, err)
	}
	return nil
}
