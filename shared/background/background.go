package background

import (
	"log/slog"
	"runtime/debug"
	"sync"
)

type Background struct {
	sync.WaitGroup
}

func (bg *Background) Go(fn func()) {
	bg.WaitGroup.Go(func() {
		defer func() {
			pv := recover()
			if pv != nil {
				slog.Error("panic value from background", "pv", pv, "stack", string(debug.Stack()))
			}
		}()

		fn()
	})
}
