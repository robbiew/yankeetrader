package store

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/robbiew/yankeetrader/internal/game"
)

// os.Open does not share delete access, like most backup and scanning tools.
func TestSaveWaitsForReader(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	w, err := game.New(time.Now().UTC(), 36, 32)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Create(w); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.Dir, "world.json")
	join := func(identity string) error {
		return s.Update(func(w *game.World) error { _, err := w.Join(identity, identity); return err })
	}

	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	timer := time.AfterFunc(300*time.Millisecond, func() { reader.Close() })
	defer timer.Stop()
	if err = join("Brief"); err != nil {
		t.Fatal("save failed during a brief read:", err)
	}

	old := replaceWait
	replaceWait = 50 * time.Millisecond
	defer func() { replaceWait = old }()
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	reader, err = os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	err = join("Blocked")
	reader.Close()
	if err == nil {
		t.Fatal("save reported success while the world could not be replaced")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("failed save changed the world", err)
	}
	if left, _ := filepath.Glob(filepath.Join(s.Dir, ".world-*")); len(left) != 0 {
		t.Fatal("failed save left staged files", left)
	}
}
