package backup

import "testing"

func TestPreferencesUndoKeepsWhatChangedSince(t *testing.T) {
	before := Preferences{UIScale: 1, Theme: "light", Concurrent: 2, Audio: "legendado"}
	after := Preferences{UIScale: 1.25, Theme: "dark", Concurrent: 2, Audio: "dublado", Autoplay: true}
	current := after
	current.Theme = "system"
	got := current.undo(before, after)
	want := Preferences{UIScale: 1, Theme: "system", Concurrent: 2, Audio: "legendado"}
	if got != want {
		t.Fatalf("undo = %+v; want %+v", got, want)
	}
}
