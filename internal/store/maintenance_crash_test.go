package store

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/robbiew/yankeetrader/internal/game"
)

// Terminate a real process while it holds the store lock. The second stop is
// after replacement and before directory sync. This does not simulate power loss.
func TestMaintenanceProcessExit(t *testing.T) {
	const marker = "YT_STORE_TEST_EXIT_POINT"
	if point := os.Getenv(marker); point != "" {
		dir := os.Getenv("YT_STORE_TEST_DIR")
		if filepath.Base(dir) != "crash-world" {
			t.Fatal("missing isolated store")
		}
		s := Store{Dir: dir}
		s.syncDirectory = func(string) error {
			if point == "replaced" {
				os.Exit(42)
			}
			return nil
		}
		err := s.Update(func(w *game.World) error {
			r, err := w.RunMaintenance(w.Created.AddDate(0, 0, 1), func() float64 { return .5 })
			if err != nil || !r.Ran {
				t.Fatal("maintenance", err)
			}
			if point == "staged" {
				os.Exit(42)
			}
			return nil
		})
		t.Fatal("child missed exit point", err)
	}
	dir := filepath.Join(t.TempDir(), "crash-world")
	s := Store{Dir: dir}
	w, e := game.New(time.Now().UTC(), 36, 32)
	if e != nil {
		t.Fatal(e)
	}
	w.DailyCloakDecay = true
	p, e := w.Join("crash-test", "Tester")
	if e != nil {
		t.Fatal(e)
	}
	p.Cloak = 1
	if e = s.Create(w); e != nil {
		t.Fatal(e)
	}
	for _, point := range []string{"staged", "replaced"} {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMaintenanceProcessExit$")
		cmd.Env = append(os.Environ(), marker+"="+point, "YT_STORE_TEST_DIR="+dir)
		output, err := cmd.CombinedOutput()
		cancel()
		if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 42 {
			t.Fatalf("%s: %v %s", point, err, output)
		}
		saved, e := s.View()
		if e != nil {
			t.Fatal(e)
		}
		expected, stamp := 1.0, w.LastMaintenance
		if point == "replaced" {
			expected = .95
			stamp = w.Created.AddDate(0, 0, 1).Format("2006-01-02")
		}
		if saved.Players[p.ID].Cloak != expected || saved.LastMaintenance != stamp {
			t.Fatal("inconsistent save", point)
		}
	}
}
