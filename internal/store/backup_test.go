package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// putAt writes a record with a chosen updated time, as a backup carries it.
func putAt(t *testing.T, db *Store, bucket, key, value string, updated int64) {
	t.Helper()
	if _, err := db.DB.Exec(upsertRecord, bucket, key, []byte(value), updated); err != nil {
		t.Fatal(err)
	}
}

func recordAt(t *testing.T, db *Store, bucket, key string) (value string, updated int64, ok bool) {
	t.Helper()
	var raw []byte
	err := db.DB.QueryRow(`SELECT value,updated FROM records WHERE bucket=? AND key=?`, bucket, key).Scan(&raw, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, false
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(raw), updated, true
}

func TestRecordsReturnsOnlyTheAskedBuckets(t *testing.T) {
	db := openTestStore(t)
	putAt(t, db, "watchlist", "b", `{"n":2}`, 20)
	putAt(t, db, "history", "a", `{"n":1}`, 10)
	putAt(t, db, "watchlist", "a", `{"n":3}`, 30)
	putAt(t, db, "auth", "anilist", `{"token":"x"}`, 40)

	got, err := db.Records("history", "watchlist")
	if err != nil {
		t.Fatal(err)
	}
	want := []Record{
		{Bucket: "history", Key: "a", Updated: 10, Value: json.RawMessage(`{"n":1}`)},
		{Bucket: "watchlist", Key: "a", Updated: 30, Value: json.RawMessage(`{"n":3}`)},
		{Bucket: "watchlist", Key: "b", Updated: 20, Value: json.RawMessage(`{"n":2}`)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Records = %+v\nwant %+v", got, want)
	}
	if none, err := db.Records(); err != nil || len(none) != 0 {
		t.Fatalf("Records() = %v, %v; want empty", none, err)
	}
}

// The copy with the later updated time wins and keeps that time, so the
// history keeps the order it had where the backup was made.
func TestMergeKeepsTheNewerCopyAndItsTime(t *testing.T) {
	db := openTestStore(t)
	putAt(t, db, "history", "a", `{"v":"old"}`, 100)
	putAt(t, db, "history", "b", `{"v":"local"}`, 300)

	var saved []Change
	counts, err := db.Merge([]Record{
		{Bucket: "history", Key: "a", Updated: 200, Value: json.RawMessage(`{"v":"backup"}`)},
		{Bucket: "history", Key: "b", Updated: 200, Value: json.RawMessage(`{"v":"older"}`)},
		{Bucket: "history", Key: "c", Updated: 150, Value: json.RawMessage(`{"v":"new"}`)},
		{Bucket: "watchlist", Key: "x", Updated: 50, Value: json.RawMessage(`{}`)},
	}, nil, func(changes []Change) error { saved = changes; return nil })
	if err != nil {
		t.Fatal(err)
	}
	wantCounts := map[string]MergeCount{"history": {Added: 1, Updated: 1, Kept: 1}, "watchlist": {Added: 1}}
	if !reflect.DeepEqual(counts, wantCounts) {
		t.Fatalf("counts = %+v; want %+v", counts, wantCounts)
	}
	wantChanges := []Change{
		{Bucket: "history", Key: "a", Existed: true, Updated: 100, Value: json.RawMessage(`{"v":"old"}`), Written: 200},
		{Bucket: "history", Key: "c", Written: 150},
		{Bucket: "watchlist", Key: "x", Written: 50},
	}
	if !reflect.DeepEqual(saved, wantChanges) {
		t.Fatalf("changes = %+v\nwant %+v", saved, wantChanges)
	}
	if value, updated, _ := recordAt(t, db, "history", "a"); value != `{"v":"backup"}` || updated != 200 {
		t.Fatalf("a = %s @%d; want the backup copy @200", value, updated)
	}
	if value, updated, _ := recordAt(t, db, "history", "b"); value != `{"v":"local"}` || updated != 300 {
		t.Fatalf("b = %s @%d; want the local copy @300", value, updated)
	}
	list, err := db.List("history")
	if err != nil {
		t.Fatal(err)
	}
	order := []string{}
	for _, raw := range list {
		var v struct{ V string }
		_ = json.Unmarshal(raw, &v)
		order = append(order, v.V)
	}
	if !reflect.DeepEqual(order, []string{"local", "backup", "new"}) {
		t.Fatalf("history order = %v; want local, backup, new", order)
	}
}

func TestMergeWritesNothingWhenSaveFails(t *testing.T) {
	db := openTestStore(t)
	putAt(t, db, "history", "a", `{"v":"old"}`, 100)
	failure := errors.New("disco cheio")
	_, err := db.Merge([]Record{
		{Bucket: "history", Key: "a", Updated: 200, Value: json.RawMessage(`{"v":"backup"}`)},
		{Bucket: "history", Key: "b", Updated: 200, Value: json.RawMessage(`{}`)},
	}, nil, func([]Change) error { return failure })
	if !errors.Is(err, failure) {
		t.Fatalf("Merge error = %v; want %v", err, failure)
	}
	if value, updated, _ := recordAt(t, db, "history", "a"); value != `{"v":"old"}` || updated != 100 {
		t.Fatalf("a = %s @%d after a failed merge", value, updated)
	}
	if _, _, ok := recordAt(t, db, "history", "b"); ok {
		t.Fatal("b was written by a failed merge")
	}
}

// Undo returns each record to its state before the merge, unless the app
// changed or removed it since: then it stays as the user left it.
func TestUndoLeavesWhatChangedAfterTheMerge(t *testing.T) {
	db := openTestStore(t)
	putAt(t, db, "history", "replaced", `{"v":"old"}`, 100)
	putAt(t, db, "history", "edited", `{"v":"old"}`, 100)
	var changes []Change
	_, err := db.Merge([]Record{
		{Bucket: "history", Key: "replaced", Updated: 200, Value: json.RawMessage(`{"v":"backup"}`)},
		{Bucket: "history", Key: "edited", Updated: 200, Value: json.RawMessage(`{"v":"backup"}`)},
		{Bucket: "history", Key: "added", Updated: 200, Value: json.RawMessage(`{"v":"backup"}`)},
		{Bucket: "history", Key: "removed", Updated: 200, Value: json.RawMessage(`{"v":"backup"}`)},
	}, nil, func(c []Change) error { changes = c; return nil })
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Put("history", "edited", map[string]string{"v": "watched"}); err != nil {
		t.Fatal(err)
	}
	if err := db.Delete("history", "removed"); err != nil {
		t.Fatal(err)
	}

	restored, kept, err := db.Undo(changes)
	if err != nil || restored != 2 || kept != 2 {
		t.Fatalf("Undo = %d restored, %d kept, %v; want 2, 2, nil", restored, kept, err)
	}
	if value, updated, _ := recordAt(t, db, "history", "replaced"); value != `{"v":"old"}` || updated != 100 {
		t.Fatalf("replaced = %s @%d; want the old copy @100", value, updated)
	}
	if value, _, _ := recordAt(t, db, "history", "edited"); value != `{"v":"watched"}` {
		t.Fatalf("edited = %s; want the change made after the merge", value)
	}
	if _, _, ok := recordAt(t, db, "history", "added"); ok {
		t.Fatal("added survived the undo")
	}
	if _, _, ok := recordAt(t, db, "history", "removed"); ok {
		t.Fatal("removed came back with the undo")
	}
}

// A key merged twice gets two changes; undoing them from the last to the
// first returns to the state before the first.
func TestUndoOfAKeyMergedTwice(t *testing.T) {
	db := openTestStore(t)
	putAt(t, db, "history", "a", `{"v":0}`, 100)
	var changes []Change
	_, err := db.Merge([]Record{
		{Bucket: "history", Key: "a", Updated: 200, Value: json.RawMessage(`{"v":1}`)},
		{Bucket: "history", Key: "a", Updated: 300, Value: json.RawMessage(`{"v":2}`)},
		{Bucket: "history", Key: "n", Updated: 200, Value: json.RawMessage(`{"v":1}`)},
		{Bucket: "history", Key: "n", Updated: 300, Value: json.RawMessage(`{"v":2}`)},
	}, nil, func(c []Change) error { changes = c; return nil })
	if err != nil {
		t.Fatal(err)
	}
	if restored, kept, err := db.Undo(changes); err != nil || restored != 4 || kept != 0 {
		t.Fatalf("Undo = %d, %d, %v; want 4, 0, nil", restored, kept, err)
	}
	if value, updated, _ := recordAt(t, db, "history", "a"); value != `{"v":0}` || updated != 100 {
		t.Fatalf("a = %s @%d; want the first copy @100", value, updated)
	}
	if _, _, ok := recordAt(t, db, "history", "n"); ok {
		t.Fatal("n survived the undo")
	}
}
