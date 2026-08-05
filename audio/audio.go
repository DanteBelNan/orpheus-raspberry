package audio

type Sound int

const (
	SoundChime Sound = iota
	SoundPending
	SoundError
)

type AudioPlayer interface {
	Play(sound Sound) error
}
