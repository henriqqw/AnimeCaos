package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// Record is one row of the records table, as a backup file carries it.
type Record struct {
	Bucket  string          `json:"bucket"`
	Key     string          `json:"key"`
	Updated int64           `json:"updated"`
	Value   json.RawMessage `json:"value"`
}

// Change is the state a record had before Merge wrote it: its value and
// updated time, or that it did not exist. Written is the updated time Merge
// gave the record; Undo puts the old state back only while the record still
// carries that time.
type Change struct {
	Bucket  string          `json:"bucket"`
	Key     string          `json:"key"`
	Existed bool            `json:"existed"`
	Updated int64           `json:"updated,omitempty"`
	Value   json.RawMessage `json:"value,omitempty"`
	Written int64           `json:"written"`
}

// MergeCount says, for one bucket, how many records Merge added, how many it
// replaced with a newer copy and how many it kept because the copy here was as
// new or newer.
type MergeCount struct {
	Added   int `json:"added"`
	Updated int `json:"updated"`
	Kept    int `json:"kept"`
}

const upsertRecord = `INSERT INTO records VALUES(?,?,?,?) ON CONFLICT(bucket,key) DO UPDATE SET value=excluded.value,updated=excluded.updated`

// Records returns the records of the given buckets, ordered by bucket and key.
func (s *Store) Records(buckets ...string) ([]Record, error) {
	out := []Record{}
	if len(buckets) == 0 {
		return out, nil
	}
	args := make([]any, len(buckets))
	for i, bucket := range buckets {
		args[i] = bucket
	}
	rows, e := s.sql().Query(`SELECT bucket,key,updated,value FROM records WHERE bucket IN (?`+strings.Repeat(",?", len(buckets)-1)+`) ORDER BY bucket,key`, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var r Record
		var value []byte
		if e = rows.Scan(&r.Bucket, &r.Key, &r.Updated, &value); e != nil {
			return nil, e
		}
		r.Value = json.RawMessage(value)
		out = append(out, r)
	}
	return out, rows.Err()
}

// Merge writes, in one transaction, each record that is missing here or that
// newer prefers to the copy here; with a nil newer, the later updated time
// wins. A written record keeps its own updated time, so lists ordered by it
// keep the order the records had where they came from. Before committing,
// Merge hands save the changes it made, in the order it made them; when save
// fails, nothing is written.
func (s *Store) Merge(records []Record, newer func(here, incoming Record) bool, save func([]Change) error) (map[string]MergeCount, error) {
	if newer == nil {
		newer = func(here, incoming Record) bool { return incoming.Updated > here.Updated }
	}
	tx, e := s.DB.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	counts := map[string]MergeCount{}
	changes := []Change{}
	for _, incoming := range records {
		count := counts[incoming.Bucket]
		here := Record{Bucket: incoming.Bucket, Key: incoming.Key}
		var value []byte
		e = tx.QueryRow(`SELECT updated,value FROM records WHERE bucket=? AND key=?`, incoming.Bucket, incoming.Key).Scan(&here.Updated, &value)
		here.Value = json.RawMessage(value)
		change := Change{Bucket: incoming.Bucket, Key: incoming.Key, Written: incoming.Updated}
		switch {
		case errors.Is(e, sql.ErrNoRows):
			count.Added++
		case e != nil:
			return nil, e
		case !newer(here, incoming):
			count.Kept++
			counts[incoming.Bucket] = count
			continue
		default:
			change.Existed, change.Updated, change.Value = true, here.Updated, here.Value
			count.Updated++
		}
		if _, e = tx.Exec(upsertRecord, incoming.Bucket, incoming.Key, []byte(incoming.Value), incoming.Updated); e != nil {
			return nil, e
		}
		counts[incoming.Bucket] = count
		changes = append(changes, change)
	}
	if save != nil {
		if e = save(changes); e != nil {
			return nil, e
		}
	}
	return counts, tx.Commit()
}

// Undo puts back, in one transaction, the state changes describes, walking it
// from the last change to the first. A record that no longer carries the
// updated time Merge gave it, or that is gone, was changed after the merge and
// stays as it is. Undo returns how many records it put back and how many it
// left.
func (s *Store) Undo(changes []Change) (restored, kept int, err error) {
	tx, e := s.DB.Begin()
	if e != nil {
		return 0, 0, e
	}
	defer tx.Rollback()
	for i := len(changes) - 1; i >= 0; i-- {
		c := changes[i]
		var updated int64
		e = tx.QueryRow(`SELECT updated FROM records WHERE bucket=? AND key=?`, c.Bucket, c.Key).Scan(&updated)
		if errors.Is(e, sql.ErrNoRows) {
			kept++
			continue
		}
		if e != nil {
			return 0, 0, e
		}
		if updated != c.Written {
			kept++
			continue
		}
		if c.Existed {
			_, e = tx.Exec(upsertRecord, c.Bucket, c.Key, []byte(c.Value), c.Updated)
		} else {
			_, e = tx.Exec(`DELETE FROM records WHERE bucket=? AND key=?`, c.Bucket, c.Key)
		}
		if e != nil {
			return 0, 0, e
		}
		restored++
	}
	if e = tx.Commit(); e != nil {
		return 0, 0, e
	}
	return restored, kept, nil
}
