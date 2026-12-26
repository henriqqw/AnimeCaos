package store

import "testing"

func TestPutIfAbsentKeepsWhatIsThere(t *testing.T) {
	db := openTestStore(t)
	wrote, err := db.PutIfAbsent("activity_log", "k", map[string]int{"n": 1})
	if err != nil || !wrote {
		t.Fatalf("first write = %v, %v", wrote, err)
	}
	wrote, err = db.PutIfAbsent("activity_log", "k", map[string]int{"n": 2})
	if err != nil || wrote {
		t.Fatalf("second write = %v, %v", wrote, err)
	}
	var v map[string]int
	if err := db.Get("activity_log", "k", &v); err != nil || v["n"] != 1 {
		t.Fatalf("value = %v, %v", v, err)
	}
}
