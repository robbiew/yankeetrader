package store

import (
	"bytes"
	"math"
	"sync"
	"testing"

	"github.com/robbiew/yankeetrader/internal/game"
)

func TestDailyCloakMaintenanceAtomic(t *testing.T) {
	for _, tc := range []struct {
		name         string
		enabled      bool
		energy, want float64
		expired      int
	}{
		{"default", false, .1, .1, 0}, {"active", true, .1, .05, 0}, {"expired", true, .05, 0, 1}, {"partial", true, .01, 0, 1}, {"full", true, 1, .95, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, now := dailyAwardStore(t)
			if err := s.Update(func(w *game.World) error { w.DailyCloakDecay = tc.enabled; w.Players[2].Cloak = tc.energy; return nil }); err != nil {
				t.Fatal(err)
			}
			before := travelBytes(t, s)
			err := s.Update(func(w *game.World) error {
				_, e := w.RunMaintenance(now, func() float64 { return math.NaN() })
				return e
			})
			if err == nil || !bytes.Equal(before, travelBytes(t, s)) {
				t.Fatal("failed maintenance committed")
			}
			var wg sync.WaitGroup
			var results [2]game.MaintenanceReceipt
			for i := range results {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if err := s.Update(func(w *game.World) error {
						var e error
						results[i], e = w.RunMaintenance(now, func() float64 { return .5 })
						return e
					}); err != nil {
						t.Error(err)
					}
				}()
			}
			wg.Wait()
			if results[0].Ran == results[1].Ran {
				t.Fatal("must run once")
			}
			n := 0
			if tc.enabled {
				n = 1
			}
			if results[0].CloaksDecayed+results[1].CloaksDecayed != n || results[0].CloaksExpired+results[1].CloaksExpired != tc.expired {
				t.Fatal(results)
			}
			w, e := s.View()
			if e != nil {
				t.Fatal(e)
			}
			notices := 0
			for _, m := range w.Radio {
				if m.System == "cloak-expiry" {
					notices++
					if m.To != 2 || !m.Unread || m.From != 0 {
						t.Fatal("expiry privacy")
					}
				}
			}
			if notices != tc.expired {
				t.Fatal("wrong expiry notices", notices)
			}
			if w.Players[2].Cloak != tc.want || w.Players[1].RetiredAt.IsZero() || w.Players[2].StoredScore <= 0 {
				t.Fatal("maintenance composition")
			}
		})
	}
}

func TestQBDailyCloakSeasonContinuity(t *testing.T) {
	s, _, at := qbStore(t)
	err := s.Update(func(w *game.World) error { w.DailyCloakDecay = true; return nil })
	if err != nil {
		t.Fatal(err)
	}
	w, err := s.View()
	if err != nil {
		t.Fatal(err)
	}
	entry, err := w.PrepareGenesis(1, at)
	if err != nil {
		t.Fatal(err)
	}
	next, _, err := w.GenesisCandidate(entry, at, 77)
	if err != nil || !next.DailyCloakDecay {
		t.Fatal("Genesis", err)
	}
	next, err = w.AdministrativeCandidate(1, at, 77)
	if err != nil || !next.DailyCloakDecay {
		t.Fatal("admin", err)
	}
	w.Version = 34
	w.QBRecipe = nil
	if err := w.Upgrade(); err == nil {
		t.Fatal("legacy opt-in accepted")
	}
}
