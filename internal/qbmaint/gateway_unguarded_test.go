package qbmaint

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
)

func TestGatewayUnguardedMercenary(t *testing.T) {
	b, err := os.ReadFile("testdata/gateway_unguarded.json")
	if err != nil {
		t.Fatal(err)
	}
	var d friendlyFixture
	var events struct{ Cases []victoryExtra }
	if json.Unmarshal(b, &d) != nil || json.Unmarshal(b, &events) != nil || d.Format != "qb-gateway-unguarded-v1" || len(d.Cases) != 24 || d.Audit.Comparisons != 144 || d.Audit.Files != 864 || d.Audit.Witnesses != 1302 || d.Audit.Normalized != 0 {
		t.Fatal("unguarded inventory")
	}
	ports, planets, mobile := survivorPortLoad(t), gatewayPlanetCases(t), gatewayMobileLoad(t)
	seen := map[string]bool{}
	stops, holds, fatal, absent := 0, 0, 0, 0
	for j, c := range d.Cases {
		t.Run(c.Name, func(t *testing.T) {
			i := slices.IndexFunc(mobile, func(m occupiedRouteCase) bool { return m.Name == "gateway/"+c.Name })
			if i < 0 || seen[c.Name] {
				t.Fatal("missing or duplicate mobile case")
			}
			seen[c.Name] = true
			w, clocks := gatewayMobileStart(t, ports, planets[i], mobile[i])
			before, m, e := ReplayGatewayHomeMobile(w, clocks)
			if e != nil || digest(before) != c.Before || m.FinalState != c.State {
				t.Fatal("Go mobile handoff", e)
			}
			in := EvolvedTailInputs{State: m.FinalState}
			for _, h := range c.Helpers {
				in.Helpers = append(in.Helpers, ContinuationClock{Family: h.Family, Caller: h.Caller, Timer: planetRaw(t, h.Timer)})
			}
			saved := bytes.Clone(before)
			recipe, _ := json.Marshal(in)
			out, s, e := ReplayUnguardedGatewayMercenary(before, in)
			if e != nil {
				t.Fatal(e)
			}
			v := c.Statistics
			if digest(out) != c.SHA || s.InitialState != c.State || s.FinalState != c.Final || s.Draws != c.Draws || s.TargetDraws != v.Targets || s.InitialForce != v.Initial || s.FinalForce != v.Force || s.Losses != v.Losses || s.FinalForce+s.Losses != s.InitialForce+v.Pickup || !slices.Equal(s.FinalSectors, v.Final) || !slices.Equal(s.DesertionSectors, v.Physical) {
				t.Fatal("phase output or accounting")
			}
			if len(s.Seeds) != len(c.Seeds) || len(s.Activations) != v.Movement || len(s.Activations) != len(v.Activations) || len(s.EventOrder) != len(v.Events) || len(s.Battles) != 0 {
				t.Fatal("phase chronology")
			}
			for k, h := range s.Seeds {
				want := c.Seeds[k]
				if h.Clock != in.Helpers[k] || h.Clock.Caller != want.Caller || h.Clock.Timer != planetRaw(t, want.Timer) || h.OldState != want.Old || h.SeededState != want.Seed {
					t.Fatal("reseed", k)
				}
			}
			for k, a := range s.Activations {
				x := v.Activations[k]
				if a.Gate != planetRaw(t, c.Gates[k]) || a.Origin != x.Origin || a.Target != x.Target || a.Force != x.Force || a.Held != x.Held || a.StoppedForPickup != x.Stopped || a.FinalSector != x.Final || a.FinalForce != x.Remaining || !slices.Equal(a.Candidates, x.Candidates) || !slices.Equal(a.Route, x.Route) || !slices.Equal(a.Entered, x.Entered) {
					t.Fatal("movement", k)
				}
				if a.Held {
					holds++
				} else if a.FinalForce == 0 {
					fatal++
				}
			}
			if len(s.Activations) == 0 {
				absent++
			}
			for k, event := range v.Events {
				if event.Sector != 3000 || "mercenary-"+s.EventOrder[k] != event.Kind {
					t.Fatal("event order")
				}
				switch event.Kind {
				case "mercenary-pickup":
					stops++
					p := s.Pickup
					if p == nil || !event.Captured || p.Actor != event.Actor || p.Incoming != event.Actor || p.Amount != event.Pickup || p.Force != event.Force || p.Taking != (event.Pickup > 0) {
						t.Fatal("capture or taking")
					}
					at := 4053*RecordSize + 129
					if !bytes.Equal(out[at:at+4], []byte{0, 0, 128, 0}) {
						t.Fatal("pickup residue")
					}
				case "mercenary-mine":
					x := events.Cases[j].Statistics.Events[k]
					want := GatewayMineStats{InitialState: x.Initial, FinalState: x.Final, InitialForce: x.InitialForce, Force: x.Force, Losses: x.Losses, InitialMines: x.InitialMines, Mines: x.Mines, Spent: x.Spent, Draws: x.Draws, Rolls: x.Rolls}
					if len(s.Mines) != 1 || !reflect.DeepEqual(s.Mines[0], want) || x.Draws != 2*x.InitialMines || x.Spent != 1 || (x.Force == 0 && s.Pickup != nil) {
						t.Fatal("mine rolls or fatal stop")
					}
				default:
					t.Fatal("unsupported event")
				}
			}
			after, _ := json.Marshal(in)
			out[0] ^= 1
			if !bytes.Equal(saved, before) || !bytes.Equal(after, recipe) {
				t.Fatal("mutation or alias")
			}
			if _, _, e := ReplayGatewayVictoryMercenary(before, in); e == nil {
				t.Fatal("guarded profile widened")
			}
			if _, _, e := ReplayClearGatewayStockMercenary(before, in); e == nil {
				t.Fatal("stock profile widened")
			}
			if j == 0 || j == 1 || len(in.Helpers) == 4 || len(s.Activations) == 0 {
				checkUnguardedRefusals(t, before, in)
			}
		})
	}
	if stops != 9 || holds != 9 || fatal != 3 || absent != 3 {
		t.Fatal(stops, holds, fatal, absent)
	}
}

func checkUnguardedRefusals(t *testing.T, before []byte, in EvolvedTailInputs) {
	t.Helper()
	reject := func(w []byte, x EvolvedTailInputs) {
		t.Helper()
		saved := bytes.Clone(w)
		recipe, _ := json.Marshal(x)
		out, s, e := ReplayUnguardedGatewayMercenary(w, x)
		after, _ := json.Marshal(x)
		if e == nil || out != nil || !reflect.DeepEqual(s, GatewayMercenaryStats{}) || !bytes.Equal(w, saved) || !bytes.Equal(recipe, after) {
			t.Fatal("non-atomic refusal", e)
		}
	}
	for _, f := range [][3]int{{1, 81, 307}, {4054, 73, -1}, {4054, 117, 1}, {4054, 129, 2}, {3051, 129, 4}, {4054, 41, 308}, {52, 93, 3}, {3051, 93, 2}, {2419, 81, 42}, {2, 85, 1}, {3052, 89, 1}} {
		w := bytes.Clone(before)
		planetPut(w, f[0], f[1], float64(f[2]))
		reject(w, in)
	}
	x := in
	x.State = 1 << 24
	reject(before, x)
	x = in
	if len(in.Helpers) > 0 {
		x.Helpers = in.Helpers[:len(in.Helpers)-1]
		reject(before, x)
		x.Helpers = slices.Clone(in.Helpers)
		x.Helpers[len(x.Helpers)-1].Caller++
		reject(before, x)
	}
	x.Helpers = append(slices.Clone(in.Helpers), ContinuationClock{Family: 1, Caller: 0x48cf, Timer: encode(59)})
	reject(before, x)
}
