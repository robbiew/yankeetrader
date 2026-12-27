package qbmaint

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"testing"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

func TestActivePositions(t *testing.T) {
	for _, tc := range []struct {
		key                                string
		second, player, firstGroup, rounds int
	}{
		{"tie2", 2, 2, 20, 42}, {"tie6", 6, 2, 20, 45},
		{"high3", 3, 3, 20, 33}, {"high4", 4, 3, 10, 37}, {"below4", 4, 3, 10, 37},
	} {
		t.Run(tc.key, func(t *testing.T) {
			var d observation
			if tc.key == "tie6" {
				d = readObservations(t, "positions_tie6", "e8776872bed5036aafac77f4675153eef19d0bf0b96e73188a2d03a75493482c")["310"]
				if !maps.EqualFunc(d.Before, leaderFixture(t, "tie2").Before, bytes.Equal) {
					t.Fatal("clock control changed world")
				}
			} else {
				d = leaderFixture(t, tc.key)
			}
			row, err := ReplayLeaderPursuitAt(d.Before, tc.second)
			if err != nil {
				t.Fatal(err)
			}
			if len(row.Files) != 6 || len(d.After) != 6 {
				t.Fatal("incomplete files")
			}
			for name, want := range d.After {
				exactActive(t, name, row.Files[name], want)
			}
			verifyCivilPhases(t, d, row)
			stops := readCheckpoint(t, "positions", tc.key, "8e239d4279568d29d2e4d2b0f24fd261b5305c58de81c4a95f3f53778f3caac2")
			sample := func(site string, source int) []byte { return stops.sample(t, fmt.Sprintf("%s-1-%d", site, source)) }
			check := func(site string, source int, want [4]byte) {
				t.Helper()
				exactActive(t, site, sample(site, source), want[:])
			}
			state := func(site string, want uint32) {
				t.Helper()
				if got := binary.LittleEndian.Uint32(sample(site, 0x234)); got != want {
					t.Fatalf("%s state %#x want %#x", site, got, want)
				}
			}
			cache := 0x18f4 + 4*tc.player
			sector := int(portSingleValue(activeRaw(d.Before["YTDATA.DAT"][(tc.player-1)*RecordSize:], 57)))
			check("5a25", 0x7b8c, encode(tc.firstGroup))
			check("5a25", cache, encode(sector))
			state("5a25", row.BeforeFighters)
			attempts := 1
			if tc.key == "below4" {
				attempts = 0
			}
			for site, want := range map[string]int{"260e": attempts, "3cde": attempts, "5a25": tc.rounds} {
				b := stops.sample(t, site+"-65535-564")
				if string(b[2:]) != "C!" || 65535-int(binary.LittleEndian.Uint16(b)) != want {
					t.Fatal("unexpected hit count", site)
				}
			}
			if attempts == 0 {
				if row.arrival != (leaderArrival{}) {
					t.Fatal("fallback invoked a leader strike")
				}
				return
			}
			a := row.arrival
			if a.id != tc.player || a.target != sector {
				t.Fatalf("lost selection %+v", a)
			}
			check("3cde", 0x7b88, encode(a.id))
			check("3cde", 0x7b84, encode(a.target))
			check("3cde", 0x7b8c, encode(20))
			state("3cde", a.state)
			if tc.key == "high4" {
				// The first fighter draw identifies the opener. Check the
				// clean transcript separately for the outcome of each fight.
				group := 0
				var fights []int
				for _, line := range bytes.Split(d.Control["TRACE.BIN"], []byte("\n")) {
					if bytes.Contains(line, []byte("Group:")) {
						if _, err := fmt.Sscanf(string(line), "  -  Group: %d", &group); err != nil {
							t.Fatal(err)
						}
					}
					if bytes.Contains(line, []byte("R : lost")) {
						fights = append(fights, group)
						if group == 10 && !bytes.Contains(line, []byte("(Xannor Lost)")) || group == 11 && !bytes.Contains(line, []byte("(Player Killed)")) {
							t.Fatalf("unexpected group %d outcome: %s", group, line)
						}
					}
				}
				if group != 20 || len(fights) != 2 || fights[0] != 10 || fights[1] != 11 {
					t.Fatalf("last group %d, fights %v", group, fights)
				}

				if a.current != 0 || a.state == row.BeforeFighters {
					t.Fatal("group 11 kill must precede group 20 arrival")
				}
				check("3cde", cache, [4]byte{0, 0, 128, 0})
			} else {
				check("3cde", cache, encode(a.current))
				if a.state != row.BeforeFighters {
					t.Fatal("unexpected draw before combat")
				}
			}
			if tc.player == 2 {
				rng := qbrng.New(row.BeforeTop)
				rng.Float32()
				for _, site := range []string{"live", "cached", "neighbor"} {
					stops.check(t, site, rng.State())
				}
				roll := rng.Float32()
				for _, site := range []string{"selected", "redirected"} {
					stops.check(t, site, rng.State())
				}
				value := func(k string) int { return int(portSingleValue([4]byte(stops.sample(t, k)))) }
				live, cached, other := value("live"), value("cached"), value("neighbor")
				if live != 2559 || cached != live || other != 2321 {
					t.Fatal("unexpected cache inputs")
				}
				if value("selected") != leaderPosition(live, cached, roll) || value("redirected") != leaderPosition(live, other, roll) {
					t.Fatal("position comparison", roll)
				}
			}
		})
	}
	if leaderPosition(2559, 2321, .25) != 2559 {
		t.Fatal("strict position threshold")
	}
}
