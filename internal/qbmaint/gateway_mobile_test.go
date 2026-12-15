package qbmaint

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func gatewayMobileLoad(t *testing.T) []occupiedRouteCase {
	t.Helper()
	b, err := os.ReadFile("testdata/gateway_mobile.json")
	if err != nil {
		t.Fatal(err)
	}
	var d occupiedRouteFixture
	if err = json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	if d.Format != "qb-gateway-mobile-v1" || len(d.Cases) != 36 || d.Comparisons != 216 || d.Witnesses != 1962 {
		t.Fatal("gateway mobile inventory")
	}
	return d.Cases
}

func gatewayMobileStart(t *testing.T, ports survivorPortFixture, p planetCase, c occupiedRouteCase) ([]byte, ContinuationInputs) {
	t.Helper()
	w := gatewayAfterPorts(t, ports, p)
	before, ps, err := ReplayGatewayPlanets(w, planetInputs(t, p))
	if err != nil || p.Name != c.Name || digest(before) != c.BeforeSHA || ps.FinalState != c.State {
		t.Fatal("Go planet handoff", p.Name, c.Name, err)
	}
	in := continuationInputs(t, c.continuationCase)
	in.State = ps.FinalState
	return before, in
}

func TestGatewayMobile(t *testing.T) {
	ports, planets := survivorPortLoad(t), gatewayPlanetCases(t)
	victory, _ := victoryLoad(t)
	joined := 0
	routes, events, noTravel := 0, 0, 0
	for i, c := range gatewayMobileLoad(t) {
		t.Run(c.Name, func(t *testing.T) {
			before, in := gatewayMobileStart(t, ports, planets[i], c)
			saved := bytes.Clone(before)
			recipe, _ := json.Marshal(in)
			out, s, err := ReplayGatewayHomeMobile(before, in)
			if err != nil {
				t.Fatal(err)
			}
			noTravel += checkMobilePhase(t, c, before, out, s)
			routes += len(s.Routes)
			events += len(s.Events)
			total := 0
			for _, g := range s.Cache {
				total += g.Strength
			}
			if total != c.Normalized || !reflect.DeepEqual(s.ClearedSectors, c.Cleared) {
				t.Fatal("physical pointer cache")
			}
			for _, o := range []int{81, 85, 93, 129} {
				at := 3050*RecordSize + o
				if !bytes.Equal(before[at:at+4], out[at:at+4]) {
					t.Fatal("premature gateway change", o)
				}
			}
			for _, v := range victory.Cases {
				if c.Name != "gateway/"+v.Name {
					continue
				}
				tail := EvolvedTailInputs{State: s.FinalState}
				for _, h := range v.Helpers {
					tail.Helpers = append(tail.Helpers, ContinuationClock{Family: h.Family, Caller: h.Caller, Timer: planetRaw(t, h.Timer)})
				}
				next, receipt, err := ReplayGatewayVictoryMercenary(out, tail)
				if err != nil || digest(out) != v.Before || s.FinalState != v.State || digest(next) != v.SHA || receipt.FinalState != v.Final {
					t.Fatal("guarded Mercenary handoff", err)
				}
				joined++
			}
			after, _ := json.Marshal(in)
			out[0] ^= 1
			if !bytes.Equal(saved, before) || !bytes.Equal(recipe, after) {
				t.Fatal("mutation or alias")
			}
		})
	}
	if joined != 12 {
		t.Fatal("guarded handoffs", joined)
	}
	if routes != 684 || events != 324 || noTravel != 18 {
		t.Fatal(routes, events, noTravel)
	}
}

func TestGatewayMobileRefusals(t *testing.T) {
	ports, planets := survivorPortLoad(t), gatewayPlanetCases(t)
	cases := gatewayMobileLoad(t)
	for i := 0; i < 2; i++ {
		c := cases[i]
		before, in := gatewayMobileStart(t, ports, planets[i], c)
		if _, _, err := ReplayEvolvedOccupiedHomeMobile(before, in); err == nil {
			t.Fatal("earlier admission widened")
		}
		tests := map[string]func([]byte, *ContinuationInputs){
			"pointer to gateway": func(w []byte, _ *ContinuationInputs) { planetPut(w, 53, 105, 3000) },
			"wrong slot":         func(w []byte, _ *ContinuationInputs) { planetPut(w, 3051, 93, 2) },
			"duplicate link":     func(w []byte, _ *ContinuationInputs) { planetPut(w, 52, 93, 3) },
			"wrong day":          func(w []byte, _ *ContinuationInputs) { planetPut(w, 1, 81, 306) },
			"unknown owner":      func(w []byte, _ *ContinuationInputs) { planetPut(w, 4054, 73, -1) },
			"bank":               func(w []byte, _ *ContinuationInputs) { planetPut(w, 4054, 117, 1) },
			"stock":              func(w []byte, _ *ContinuationInputs) { planetPut(w, 4054, 129, 40) },
			"ground":             func(w []byte, _ *ContinuationInputs) { planetPut(w, 4054, 77, 500000) },
			"orphan":             func(w []byte, _ *ContinuationInputs) { planetPut(w, 52, 81, 37); planetPut(w, 52, 85, -1) },
			"unexpected guard":   func(w []byte, _ *ContinuationInputs) { planetPut(w, 3051, 81, 37); planetPut(w, 3051, 85, -1) },
			"late caller":        func(_ []byte, x *ContinuationInputs) { x.Helpers[len(x.Helpers)-1].Caller++ },
			"exhaustion":         func(_ []byte, x *ContinuationInputs) { x.Helpers = x.Helpers[:len(x.Helpers)-1] },
			"unused":             func(_ []byte, x *ContinuationInputs) { x.Helpers = append(x.Helpers, x.Helpers[0]) },
		}
		if i == 0 {
			tests["late exhausted Base"] = func(w []byte, _ *ContinuationInputs) { planetPut(w, 4150, 77, 2) }
			tests["entered mine"] = func(w []byte, _ *ContinuationInputs) { planetPut(w, 51+c.Base, 129, 1) }
			tests["screened home"] = func(w []byte, _ *ContinuationInputs) { planetPut(w, 51+c.Base, 81, 1); planetPut(w, 51+c.Base, 85, -2) }
		}
		for name, change := range tests {
			t.Run(c.Name+"/"+name, func(t *testing.T) {
				w := bytes.Clone(before)
				x := continuationInputs(t, c.continuationCase)
				change(w, &x)
				saved := bytes.Clone(w)
				recipe, _ := json.Marshal(x)
				out, s, err := ReplayGatewayHomeMobile(w, x)
				after, _ := json.Marshal(x)
				if err == nil || out != nil || !reflect.DeepEqual(s, EvolvedOccupiedMobileStats{}) || !bytes.Equal(w, saved) || !bytes.Equal(recipe, after) {
					t.Fatal("non-atomic refusal", err)
				}
			})
		}
	}
}
