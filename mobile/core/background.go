package mobile

import (
	"context"
	"errors"
	"slices"
	"strings"
)

// The kinds of work that need the network with the app out of the screen.
const (
	workLogin = "login"
	workManga = "manga"
	workSync  = "sync"
)

// background runs f outside the request that asked for it: the accounts sync
// of a finished episode must not hold the player, and a chapter download goes
// on after the screen that started it is gone. Close waits for f, which the
// engine context cancels, and nothing starts after Close. A failure reaches the
// interface as the event name.
func (e *Engine) background(work, name string, f func(context.Context) error) {
	e.mu.Lock()
	if !e.started || e.closed {
		e.mu.Unlock()
		return
	}
	root := e.root
	e.operationsWG.Add(1)
	e.mu.Unlock()
	finish := e.beginWork(work)
	go func() {
		defer e.operationsWG.Done()
		defer finish()
		if err := f(root); err != nil && root.Err() == nil && !errors.Is(err, context.Canceled) {
			e.emitEvent(name, map[string]string{"message": readableError(err)})
		}
	}()
}

// beginWork tells the host that work is under way until the returned function
// runs. Android cuts the network of an app a few seconds after it leaves the
// screen, unless a foreground service says that it is busy. The event only
// wakes the host up: what counts is BackgroundWork.
func (e *Engine) beginWork(kind string) (finish func()) {
	change := func(by int) {
		e.mu.Lock()
		before := e.work[kind]
		e.work[kind] = before + by
		if e.work[kind] == 0 {
			delete(e.work, kind)
		}
		after := e.work[kind]
		e.mu.Unlock()
		if (before == 0) != (after == 0) {
			e.emitEvent("host.work", map[string]bool{"active": after > 0})
		}
	}
	change(1)
	return func() { change(-1) }
}

// BackgroundWork gives the kinds of work under way, separated by commas. The
// host asks after each event, so an event lost to a full queue does not leave
// its service running.
func (e *Engine) BackgroundWork() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	kinds := make([]string, 0, len(e.work))
	for kind := range e.work {
		kinds = append(kinds, kind)
	}
	slices.Sort(kinds)
	return strings.Join(kinds, ",")
}
