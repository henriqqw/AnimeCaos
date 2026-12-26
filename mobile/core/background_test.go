package mobile

import (
	"context"
	"testing"
	"time"
)

func TestBackgroundWorkFollowsWhatIsUnderWay(t *testing.T) {
	e := NewEngine()
	if err := e.Start(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	drainEngineEvents(e)

	login := e.beginWork(workLogin)
	release := make(chan struct{})
	for range 2 {
		e.background(workSync, "sync.failed", func(context.Context) error { <-release; return nil })
	}
	if got := e.BackgroundWork(); got != "login,sync" {
		t.Fatalf("trabalho = %q, quero login,sync", got)
	}
	if n := countEvents(drainEngineEvents(e), "host.work"); n != 2 {
		t.Fatalf("%d avisos ao host, quero um por tipo de trabalho", n)
	}
	login()
	if got := e.BackgroundWork(); got != "sync" {
		t.Fatalf("trabalho = %q depois do login", got)
	}
	close(release)
	for deadline := time.Now().Add(2 * time.Second); e.BackgroundWork() != ""; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("trabalho não terminou: %q", e.BackgroundWork())
		}
	}
	if n := countEvents(drainEngineEvents(e), "host.work"); n != 2 {
		t.Fatalf("%d avisos do fim, quero 2", n)
	}
}

func countEvents(events []testEventEnvelope, name string) (count int) {
	for _, event := range events {
		if event.Name == name {
			count++
		}
	}
	return count
}
