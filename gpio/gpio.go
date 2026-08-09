package gpio

type GPIOController interface {
	WatchShutdown(pin int, onTrigger func()) error
}
