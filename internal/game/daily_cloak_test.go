package game

import (
	"math"
	"testing"
)

func TestDailyCloakMailCapacityAndOrdering(t *testing.T) {
	w, err := New(clock, 36, 32)
	if err != nil {
		t.Fatal(err)
	}
	w.DailyCloakDecay = true
	for _, name := range []string{"First", "Second"} {
		p, err := w.Join(name, name)
		if err != nil {
			t.Fatal(err)
		}
		p.Cloak = .05
	}
	w.NextRadio = math.MaxUint64 - 1
	changed, expired := w.decayDailyCloaks(clock)
	if changed != 2 || expired != 2 || len(w.Radio) != 1 || w.Radio[0].To != 1 || w.NextRadio != math.MaxUint64 {
		t.Fatal("last available message ID must go to the first ship")
	}
	if err := w.Validate(); err != nil {
		t.Fatal(err)
	}
	entries, e := w.RadioHistory(2, 0, 6, false)
	if e != nil || len(entries) != 0 {
		t.Fatal("other ship saw expiry", e)
	}
	w.Radio[0].Text = "spoofed"
	if w.Validate() == nil {
		t.Fatal("accepted changed system message")
	}
}

func TestDailyCloakWholePointPurchases(t *testing.T) {
	w, e := New(clock, 36, 32)
	if e != nil {
		t.Fatal(e)
	}
	p, e := w.Join("captain", "Captain")
	if e != nil {
		t.Fatal(e)
	}
	w.DailyCloakDecay = true
	for n := 1; n <= 100; n++ {
		p.Cloak = float64(n) / 100
		w.decayDailyCloaks(clock)
		if got := cloakCapacity(p); got != int64(100-max(0, n-5)) {
			t.Fatalf("%d initial points left capacity %d", n, got)
		}
	}
}
