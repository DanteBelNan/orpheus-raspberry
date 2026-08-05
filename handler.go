package main

import (
	"log"

	"github.com/DanteBelNan/orpheus-raspberry/api"
	"github.com/DanteBelNan/orpheus-raspberry/audio"
)

type TagHandler struct {
	client api.APIClient
	audio  audio.AudioPlayer
}

func NewTagHandler(client api.APIClient, audio audio.AudioPlayer) *TagHandler {
	return &TagHandler{client: client, audio: audio}
}

func (h *TagHandler) Handle(tagID string) {
	result, err := h.client.Play(tagID)
	if err != nil {
		h.audio.Play(audio.SoundError)
		log.Printf("error playing tag %s: %v", tagID, err)
		return
	}
	log.Printf("tag %s -> status %d: %s", tagID, result.Status, result.Detail)

	switch result.Status {
	case api.StatusRegistered:
		h.audio.Play(audio.SoundChime)
	case api.StatusPending:
		h.audio.Play(audio.SoundPending)
	}
}
