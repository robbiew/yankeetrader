package game

import (
	"math/rand"
	"testing"
	"time"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

// Use the three observed pre-gate states from the DOS civil controls. This
// exercises the live transaction with whole units and exact credit debits.
// Subsequent phases use an independent source, not the DOS helper schedule.
func TestCivilWarMaintenanceNativeRolls(t *testing.T) {
	for _, tc := range []struct {
		state                   uint32
		ground, remaining, bank int64
	}{
		{0xdc759b, 5052805, 1577417, 17347749},
		{0xb02c9b, 5052806, 4191520, 19480440},
		{0x30849b, 5052806, 2426512, 6866733},
	} {
		w, p := eventWorld(t)
		p.Production = [3]float64{140000, 140000, 135633}
		p.Ground, p.Bank = tc.ground, 28333284
		w.LastMaintenance = day(clock.Add(-24 * time.Hour))
		native := qbrng.New(tc.state)
		later := rand.New(rand.NewSource(42))
		n := 0
		draw := func() float64 {
			n++
			if n <= 9 {
				return float64(native.Float32())
			}
			return later.Float64()
		}
		if _, err := w.RunMaintenance(clock, draw); err != nil {
			t.Fatal(err)
		}
		if n < 9 || p.Ground != tc.remaining || p.Bank != tc.bank || len(w.News) == 0 || w.News[0].Kind != NewsCivilWar {
			t.Fatalf("gate %x after %d draws, ground %d bank %d events %v", tc.state, n, p.Ground, p.Bank, w.News)
		}
		if err := w.Validate(); err != nil {
			t.Fatal(err)
		}
		for _, when := range []time.Time{clock, clock.Add(-24 * time.Hour)} {
			if _, err := w.RunMaintenance(when, nil); err != nil {
				t.Fatal(err)
			}
		}
		if p.Bank != tc.bank || p.Ground != tc.remaining {
			t.Fatal("repeated damage")
		}
	}
}

// Replay the three ordered gates from the neutral planet / Base control
// in an ordinary playable world. The empty bank still consumes its draw.
func TestCivilWarPairNativeOrder(t *testing.T) {
	w, quiet := eventWorld(t)
	for id := 4; id >= 3; id-- {
		p := *quiet
		p.ID, p.Sector, p.Generation = id, id, uint64(id)
		p.Name = "Neutral"
		p.Ground, p.Bank = 5050000, 0
		if id == 4 {
			p.Name = "Base"
			p.Bank = 28333284
		}
		w.Planets[id] = &p
		w.Sectors[id].Planet = id
	}
	rng := qbrng.New(0xa90a05)
	states := map[int]uint32{3: 0x6f28ce, 12: 0x1a3c1}
	calls := 0
	w.overcrowding(clock, func() float64 {
		if state, ok := states[calls]; ok && rng.State() != state {
			t.Fatal("gate", calls, rng.State())
		}
		calls++
		return float64(rng.Float32())
	})
	if calls != 21 || rng.State() != 0xabe648 || w.Planets[3].Bank != 0 || w.Planets[4].Bank >= 28333284 || len(w.News) != 2 {
		t.Fatal(calls, rng.State(), w.News)
	}
	for i, name := range []string{"Neutral", "Base"} {
		ev := w.News[i]
		if ev.Kind != NewsCivilWar || ev.PlanetName != name || ev.Outcome != "" {
			t.Fatal(ev)
		}
	}
	if err := w.Validate(); err != nil {
		t.Fatal(err)
	}
}
