package qbmaint

import (
	"bytes"
	"encoding/json"
	"github.com/robbiew/yankeetrader/internal/qbrng"
	"os"
	"reflect"
	"strings"
	"testing"
)

func gatewayPlanetCases(t *testing.T) []planetCase {
	t.Helper()
	b, err := os.ReadFile("testdata/gateway_planets.json")
	if err != nil {
		t.Fatal(err)
	}
	var d planetFixture
	if err = json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	if d.Format != "qb-gateway-planet-v1" || len(d.Cases) != 36 || d.Comparisons != 216 || d.Witnesses != 1962 {
		t.Fatal("gateway coverage")
	}
	return d.Cases
}

// Feed the actual Go port block into the phase without storing another world.
func gatewayAfterPorts(t *testing.T, ports survivorPortFixture, c planetCase) []byte {
	t.Helper()
	for _, p := range ports.Cases {
		if p.Name != c.Name {
			continue
		}
		w := unpack(t, ports.Worlds[p.Before])
		s := EvolvedPortSchedule{Days: p.Days}
		for _, v := range p.Timers {
			s.TimerMinutes = append(s.TimerMinutes, planetRaw(t, v))
		}
		block, st, err := ReplayGatewayPorts(w, s)
		if err != nil || st.RNGDraws != 0 {
			t.Fatalf("ports: %v %+v", err, st)
		}
		copy(w[PortStart:], block)
		if digest(w) != c.BeforeSHA {
			t.Fatal("Go port handoff")
		}
		return w
	}
	t.Fatal("missing gateway schedule")
	return nil
}

func TestGatewayPlanetEconomy(t *testing.T) {
	ports := survivorPortLoad(t)
	for _, c := range gatewayPlanetCases(t) {
		t.Run(c.Name, func(t *testing.T) {
			w := gatewayAfterPorts(t, ports, c)
			saved := bytes.Clone(w)
			in := planetInputs(t, c)
			out, s, err := ReplayGatewayPlanets(w, in)
			if err != nil {
				t.Fatal(err)
			}
			if digest(out) != c.SHA || len(s.Rows) != 4 || len(c.Rows) != 4 || s.InitialState != c.State || s.FinalState != c.Final || s.Draws != 12 || s.Draws != c.Draws {
				t.Fatal("phase output or state mismatch")
			}
			rng := qbrng.New(c.State)
			for i, row := range s.Rows {
				want := c.Rows[i]
				if row.Day != want.Day || row.Record != want.Record || row.Elapsed != planetRaw(t, want.Elapsed) || row.Ground != want.Ground {
					t.Fatal("planet row", row)
				}
				for j := range row.CargoRates {
					if row.CargoRates[j] != planetRaw(t, want.Rates[j]) || row.EventDraws[j] != planetRaw(t, want.Draws[j]) || row.EventDraws[j] != portSingleBytes(rng.Float32()) {
						t.Fatal("rate or draw", row)
					}
				}
			}
			if rng.State() != s.FinalState {
				t.Fatal("RNG continuation")
			}
			value := func(b []byte, o int) float64 { a := 4053*RecordSize + o; return portSingleValue([4]byte(b[a : a+4])) }
			growth := 0.0
			if s.Rows[1].Day == 310 {
				growth = 3
			}
			if value(out, 129) != value(w, 129)+growth || value(out, 45) < 1 {
				t.Fatal("cache stock or clamp", value(out, 129), value(w, 129))
			}
			if _, _, err := ReplayEvolvedOccupiedPlanets(w, in); err == nil {
				t.Fatal("earlier profile widened")
			}
			out[0] ^= 1
			if !bytes.Equal(saved, w) || !reflect.DeepEqual(in, planetInputs(t, c)) {
				t.Fatal("input changed")
			}
		})
	}
}

func TestGatewayPlanetRefusals(t *testing.T) {
	ports := survivorPortLoad(t)
	for _, c := range gatewayPlanetCases(t)[:2] {
		before := gatewayAfterPorts(t, ports, c)
		reject := func(w []byte, in EvolvedPlanetInputs) {
			t.Helper()
			saved := bytes.Clone(w)
			out, s, err := ReplayGatewayPlanets(w, in)
			if err == nil || out != nil || !reflect.DeepEqual(s, EvolvedPlanetStats{}) || !bytes.Equal(w, saved) {
				t.Fatal("expected atomic rejection", err)
			}
		}
		in := planetInputs(t, c)
		for _, f := range [][3]int{{1, 81, 307}, {4054, 73, -1}, {4054, 85, 12}, {4054, 77, 500001}, {4054, 117, 1}, {4054, 129, 40}, {4054, 101, 5}, {4054, 45, 2}, {4054, 57, 1}, {4054, 125, 1}, {4053, 85, 1}, {4151, 45, 0}, {3051, 93, 0}, {52, 93, 3}, {2, 85, 1}} {
			w := bytes.Clone(before)
			planetPut(w, f[0], f[1], float64(f[2]))
			reject(w, in)
		}
		reject(before[:100], in)
		in.Clocks[1].Record = 4053
		reject(before, in)
		in = planetInputs(t, c)
		in.Clocks[3].TimerMinutes = encode(1)
		reject(before, in)
		in = planetInputs(t, c)
		in.State = 1 << 24
		reject(before, in)
	}
}

func TestGatewayPlanetLateEventAtomic(t *testing.T) {
	c := gatewayPlanetCases(t)[0]
	w := gatewayAfterPorts(t, survivorPortLoad(t), c)
	in := planetInputs(t, c)
	last := in.Clocks[len(in.Clocks)-1].Record
	for _, o := range []int{45, 49, 53} {
		planetPut(w, last, o, 200000)
	}
	found := false
	for seed := uint32(0); seed < 100000; seed++ {
		r := qbrng.New(seed)
		for i := 0; i < 3*(len(in.Clocks)-1); i++ {
			r.Float32()
		}
		a, b := r.Float32(), r.Float32()
		if float32(a*606000) > float32(float32(b*1000000)+100000) {
			in.State = seed
			found = true
			break
		}
	}
	if !found {
		t.Fatal("real LCG event control")
	}
	saved := bytes.Clone(w)
	out, s, e := ReplayGatewayPlanets(w, in)
	if e == nil || !strings.Contains(e.Error(), "selected event") || out != nil || !reflect.DeepEqual(s, EvolvedPlanetStats{}) || !bytes.Equal(w, saved) {
		t.Fatal("late event must refuse whole phase", e)
	}
}
