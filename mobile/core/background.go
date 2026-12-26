package mobile

import (
	"context"
	"errors"
)

// background runs f outside the request that asked for it: the accounts sync
// of a finished episode must not hold the player, and a chapter download goes
// on after the screen that started it is gone. Close waits for f, which the
// engine context cancels, and nothing starts after Close. A failure reaches the
// interface as the event name.
func (e *Engine) background(name string, f func(context.Context) error) {
	e.mu.Lock()
	if !e.started || e.closed {
		e.mu.Unlock()
		return
	}
	root := e.root
	e.operationsWG.Add(1)
	e.mu.Unlock()
	go func() {
		defer e.operationsWG.Done()
		if err := f(root); err != nil && root.Err() == nil && !errors.Is(err, context.Canceled) {
			e.emitEvent(name, map[string]string{"message": readableError(err)})
		}
	}()
}
