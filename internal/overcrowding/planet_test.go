package overcrowding

import (
	"math"
	"testing"
)

func TestStrictThresholdsAndPriority(t *testing.T) {
	rolls := [3]float32{.5, 0, .5}
	if Select(200000, 2000000, rolls) != Quiet {
		t.Fatal("equality must be quiet")
	}
	above := math.Nextafter32(200000, math.MaxFloat32)
	if Select(above, 2000000, rolls) != Plague || Select(above, math.Nextafter32(2000000, math.MaxFloat32), rolls) != CivilWar {
		t.Fatal("threshold or priority")
	}
	// Playable precision must survive extraction of the shared rule.
	if Select(math.Nextafter(200000, math.Inf(1)), 0, [3]float64{.5, 0, .5}) != Plague {
		t.Fatal("rounded a playable rate to SINGLE")
	}
}

func TestDamageOrderAndCaps(t *testing.T) {
	rates, stock := [3]float32{0, 100, 100}, [3]float32{1, 900, 50}
	draws := []float32{.25, .5, .75}
	Damage(&rates, &stock, func() float32 { v := draws[0]; draws = draws[1:]; return v })
	if len(draws) != 0 || rates != [3]float32{0, 50, 75} || stock != [3]float32{0, 500, 50} {
		t.Fatal(rates, stock, draws)
	}
}
