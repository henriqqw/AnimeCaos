package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestPublish(t *testing.T) {
	forbidden := func(from, to string) error {
		return &os.LinkError{Op: "link", Old: from, New: to, Err: fs.ErrPermission}
	}
	for name, linker := range map[string]func(string, string) error{"hard link": os.Link, "without hard links": forbidden} {
		t.Run(name, func(t *testing.T) {
			link = linker
			t.Cleanup(func() { link = os.Link })
			dir := t.TempDir()
			temp, destination := filepath.Join(dir, "video.part"), filepath.Join(dir, "video.mp4")
			write := func(path, content string) {
				t.Helper()
				if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			expect := func(path, content string) {
				t.Helper()
				if got, err := os.ReadFile(path); err != nil || string(got) != content {
					t.Fatalf("%s = %q, %v; want %q", filepath.Base(path), got, err, content)
				}
			}

			write(temp, "first")
			if err := Publish(temp, destination); err != nil {
				t.Fatal(err)
			}
			expect(destination, "first")
			if _, err := os.Stat(temp); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("the temporary file stayed: %v", err)
			}

			write(temp, "second")
			if err := Publish(temp, destination); !errors.Is(err, fs.ErrExist) {
				t.Fatalf("an existing file was replaced: %v", err)
			}
			expect(destination, "first")
			expect(temp, "second")
		})
	}
}
