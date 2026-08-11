//go:build dev

package gpio

import "log"

type NoopController struct{}

func New() GPIOController {
	return &NoopController{}
}

func (c *NoopController) WatchShutdown(pin int, _ func()) error {
	log.Printf("[gpio] shutdown watcher registered on pin %d (noop)", pin)
	return nil
}
