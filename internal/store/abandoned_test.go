package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/robbiew/yankeetrader/internal/game"
)

func TestSaveRemovesAbandonedStagedFiles(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	w, err := game.New(time.Now().UTC(), 36, 32)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Create(w); err != nil {
		t.Fatal(err)
	}
	staged, other := filepath.Join(s.Dir, ".world-123"), filepath.Join(s.Dir, "world-backup.json")
	for _, name := range []string{staged, other} {
		if err = os.WriteFile(name, []byte("partial"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Update(func(w *game.World) error { _, err := w.Join("one", "One"); return err }); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(staged); !os.IsNotExist(err) {
		t.Fatal("abandoned staged save remains", err)
	}
	if _, err = os.Stat(other); err != nil {
		t.Fatal("unrelated file removed", err)
	}
}
