package qbmaint

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

type survivorPortFixture struct {
	Format      string
	Worlds      map[string]string
	Comparisons int `json:"native_block_comparisons"`
	Cases       []struct {
		Name, Family string
		Before       string `json:"before_sha256"`
		Days         []int
		Timers       []string `json:"timer_minutes"`
		SHA          string   `json:"expected_sha256"`
		Classes      [3]int   `json:"class_counts"`
		Promotions   int      `json:"rate_promotions"`
		Min          string   `json:"elapsed_min"`
		Max          string   `json:"elapsed_max"`
	}
}

func survivorPortLoad(t *testing.T) survivorPortFixture {
	t.Helper()
	b, e := os.ReadFile("testdata/survivor_ports.json")
	if e != nil {
		t.Fatal(e)
	}
	var d survivorPortFixture
	if e = json.Unmarshal(b, &d); e != nil {
		t.Fatal(e)
	}
	if d.Format != "qb-survivor-port-replay-v1" || len(d.Cases) != 60 || d.Comparisons != 360 {
		t.Fatal("coverage")
	}
	return d
}

func TestSurvivorGatewayNativePorts(t *testing.T) {
	d := survivorPortLoad(t)
	counts := map[string]int{}
	previous := map[string][]byte{}
	for _, c := range d.Cases {
		t.Run(c.Name, func(t *testing.T) {
			world := unpack(t, d.Worlds[c.Before])
			if digest(world) != c.Before {
				t.Fatal("before fingerprint")
			}
			parts := strings.Split(c.Name, "/")
			key := parts[0] + "/" + parts[1] + "/" + parts[3]
			if c.Days[0] == 310 {
				prior := previous[key]
				if !bytes.Equal(prior, world[PortStart:PortStart+PortCount*RecordSize]) {
					t.Fatal("modeled port handoff differs")
				}
				copy(world[PortStart:], prior)
			}
			s := EvolvedPortSchedule{Days: append([]int(nil), c.Days...)}
			for _, raw := range c.Timers {
				b, e := hex.DecodeString(raw)
				if e != nil || len(b) != 4 {
					t.Fatal("clock")
				}
				s.TimerMinutes = append(s.TimerMinutes, [4]byte(b))
			}
			saved := bytes.Clone(world)
			days := append([]int(nil), s.Days...)
			timers := append([][4]byte(nil), s.TimerMinutes...)
			replay := ReplaySurvivorPorts
			if c.Family == "gateway" {
				replay = ReplayGatewayPorts
			}
			block, stats, e := replay(world, s)
			if e != nil {
				t.Fatal(e)
			}
			if digest(block) != c.SHA {
				t.Fatal("complete native-qualified port block differs")
			}
			if stats.Ports != 1000 || stats.Bytes != 137000 || stats.Day != c.Days[0] || stats.ClassCounts != c.Classes || stats.RatePromotions != c.Promotions || stats.RNGDraws != 0 || hex.EncodeToString(stats.ElapsedMin[:]) != c.Min || hex.EncodeToString(stats.ElapsedMax[:]) != c.Max {
				t.Fatalf("stats %+v", stats)
			}
			if !bytes.Equal(world, saved) || !reflect.DeepEqual(days, s.Days) || !reflect.DeepEqual(timers, s.TimerMinutes) {
				t.Fatal("mutated input")
			}
			for i, b := range block {
				off := i % RecordSize
				if !(off >= 41 && off < 85 || off >= 101 && off < 105) && b != world[PortStart+i] {
					t.Fatal("unwritten field changed")
				}
			}
			if _, _, e = ReplayEvolvedPorts(world, s); e == nil {
				t.Fatal("historical API widened")
			}
			previous[key] = bytes.Clone(block)
			block[0] ^= 255
			if !bytes.Equal(world, saved) {
				t.Fatal("output aliases input")
			}
			counts[c.Family]++
		})
	}
	if counts["survivor"] != 24 || counts["gateway"] != 36 {
		t.Fatal(counts)
	}
}

func TestSurvivorPortRefusalAndBounds(t *testing.T) {
	changes := map[string]func([]byte, *EvolvedPortSchedule){
		"short dates":  func(w []byte, s *EvolvedPortSchedule) { s.Days = s.Days[:999] },
		"short timers": func(w []byte, s *EvolvedPortSchedule) { s.TimerMinutes = nil },
		"earlier profile": func(w []byte, s *EvolvedPortSchedule) {
			for i := range s.Days {
				s.Days[i] = 308
			}
		},
		"later profile": func(w []byte, s *EvolvedPortSchedule) {
			for i := range s.Days {
				s.Days[i] = 311
			}
		},
		"mixed dates":     func(w []byte, s *EvolvedPortSchedule) { s.Days[999] = 310 },
		"clock one":       func(w []byte, s *EvolvedPortSchedule) { s.TimerMinutes[999] = encode(1) },
		"negative clock":  func(w []byte, s *EvolvedPortSchedule) { s.TimerMinutes[0] = portSingleBytes(-.1) },
		"reversed clocks": func(w []byte, s *EvolvedPortSchedule) { s.TimerMinutes[0] = portSingleBytes(.2) },
	}
	for name, field := range map[string]struct{ offset, value int }{"geometry": {53, 50}, "date gap": {PortStart + 45, 307}, "rate high": {PortStart + 61, 70001}, "rate low": {PortStart + 61, 999}, "stock": {PortStart + 49, 1}, "late stock": {PortStart + 999*RecordSize + 49, 1}, "treasury": {PortStart + 89, 1}, "ask": {PortStart + 97, 1}, "zero coefficient": {PortStart + 73, 0}, "large coefficient": {PortStart + 73, 101}, "last minute": {PortStart + 101, 1}} {
		f := field
		changes[name] = func(w []byte, s *EvolvedPortSchedule) { v := encode(f.value); copy(w[f.offset:], v[:]) }
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			w, s := evolvedSynthetic(t, 309)
			change(w, &s)
			saved := bytes.Clone(w)
			b, stats, e := ReplaySurvivorPorts(w, s)
			if e == nil || b != nil || stats != (EvolvedPortStats{}) || !bytes.Equal(w, saved) {
				t.Fatal("not atomic refusal")
			}
		})
	}
	for _, day := range []int{309, 310} {
		w, s := evolvedSynthetic(t, day)
		// Synthetic boundary, not a new native observation: exact maximum rate.
		for i := 0; i < 1000; i++ {
			for j := 0; j < 3; j++ {
				o := PortStart + i*RecordSize
				rate, stock := encode(70000), encode(700000)
				copy(w[o+61+j*4:], rate[:])
				copy(w[o+49+j*4:], stock[:])
			}
		}
		b, stats, e := ReplaySurvivorPorts(w, s)
		if e != nil || len(b) != 137000 || stats.RatePromotions != 3000 {
			t.Fatalf("upper rate boundary: %v %+v", e, stats)
		}
	}
}

func TestGatewayPortGuard(t *testing.T) {
	d := survivorPortLoad(t)
	var w []byte
	for _, c := range d.Cases {
		if c.Family == "gateway" {
			w = unpack(t, d.Worlds[c.Before])
			break
		}
	}
	s := EvolvedPortSchedule{Days: make([]int, 1000), TimerMinutes: make([][4]byte, 1000)}
	for i := range s.Days {
		s.Days[i] = 309
	}
	if _, _, e := ReplayGatewayPorts(w, s); e != nil {
		t.Fatal(e)
	}
	for _, field := range []struct{ offset, value int }{{(4054-1)*137 + 73, 1}, {(4054-1)*137 + 85, 12}, {(50+3000)*137 + 93, 0}, {(50+2)*137 + 93, 3}} {
		copyWorld := bytes.Clone(w)
		v := encode(field.value)
		copy(copyWorld[field.offset:], v[:])
		b, stats, e := ReplayGatewayPorts(copyWorld, s)
		if e == nil || b != nil || stats != (EvolvedPortStats{}) {
			t.Fatal("gateway guard")
		}
	}
	bad := bytes.Clone(w)
	bad[(4054-1)*137] = 'X'
	if _, _, e := ReplayGatewayPorts(bad, s); e == nil {
		t.Fatal("name")
	}
	for _, short := range [][]byte{nil, w[:len(w)-1]} {
		if b, st, e := ReplayGatewayPorts(short, s); e == nil || b != nil || st != (EvolvedPortStats{}) {
			t.Fatal("geometry")
		}
		if b, st, e := ReplaySurvivorPorts(short, s); e == nil || b != nil || st != (EvolvedPortStats{}) {
			t.Fatal("geometry")
		}
	}
}

func TestSurvivorRawZeroClockResidues(t *testing.T) {
	// Synthetic raw-zero control, not an additional native observation.
	w, s := evolvedSynthetic(t, 309)
	old, current := [4]byte{7, 8, 9, 0}, [4]byte{1, 2, 3, 0}
	for i := range s.TimerMinutes {
		s.TimerMinutes[i] = current
		copy(w[PortStart+i*RecordSize+101:], old[:])
	}
	b, _, e := ReplaySurvivorPorts(w, s)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 1000; i++ {
		if !bytes.Equal(b[i*RecordSize+101:i*RecordSize+105], current[:]) {
			t.Fatal("source raw zero normalized")
		}
	}
}
