package rfid

import "context"

type RFIDReader interface {
	WaitForTag(ctx context.Context) (string, error)
	WaitForRemoval(ctx context.Context) error
}

func Run(ctx context.Context, rfidReader RFIDReader, onTag func(string)) {
	for {
		tag, err := rfidReader.WaitForTag(ctx)
		if err != nil {
			return
		}
		onTag(tag)
		if err := rfidReader.WaitForRemoval(ctx); err != nil {
			return
		}
	}
}
