package qbmaint

import (
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

func activeCapture(t *testing.T, kind, name string) ([]byte, []byte, map[string][]byte) {
	t.Helper()
	dir := "../../research/yt-" + kind + "/dos/" + name + "/"
	load := func(file string) []byte {
		f, err := os.Open(dir + file + ".dat.gz")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		z, err := gzip.NewReader(f)
		if err != nil {
			t.Fatal(err)
		}
		defer z.Close()
		b, err := io.ReadAll(z)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var side map[string]struct{ Hex string }
	data, err := os.ReadFile(dir + "sidefiles.json")
	if err != nil || json.Unmarshal(data, &side) != nil {
		t.Fatal("side files", err)
	}
	files := map[string][]byte{}
	for file, info := range side {
		b, err := hex.DecodeString(info.Hex)
		if err != nil {
			t.Fatal(err)
		}
		files[file] = b
	}
	return load("before"), load("after"), files
}
func exactActive(t *testing.T, name string, a, b []byte) {
	t.Helper()
	if bytes.Equal(a, b) {
		return
	}
	i := 0
	for i < min(len(a), len(b)) && a[i] == b[i] {
		i++
	}
	t.Errorf("%s byte %d got %q want %q", name, i, a[i:min(i+18, len(a))], b[i:min(i+18, len(b))])
}
func TestShipRoute(t *testing.T) {
	// Outcome-constrained hypothesis at the candidate helper. Its choice and
	// the subsequent 50 checks precede the first arrival.
	stream := qbrng.New(68)
	stream.RandomizeMBF(portSingleBytes(.05))
	for range 51 {
		stream.Float32()
	}
	if stream.State() != 0x460899 {
		t.Fatal("candidate stream")
	}

	for _, name := range strings.Fields("kill-assets kill-team-captain weak-ship strong-ship shields-only fighters-only fighters-499 fighters-500 fighters-5000 fighters-5001 shields-499 shields-500 shields-5000 shields-5001 staged-5000 two-ships two-unarmed two-ships-first-unarmed unarmed cloak-0.33 cloak-0.66 cloak-one-00 cloak-diagnostic-hidden hq-ship no-ship origin-ship no-missiles many-missiles dead--1 dead-2 dead-3 two-ships-first-dead") {
		t.Run(name, func(t *testing.T) {
			b, a, f := activeCapture(t, "xannor-ships", name)
			original := bytes.Clone(b)
			r, err := ReplayShipRoute(b, stream.State(), portSingleBytes(.21))
			if err != nil {
				t.Fatal(err)
			}
			exactActive(t, "players", r.Players, a[RecordSize:51*RecordSize])
			exactActive(t, "score", r.Board, f["YTSCORE.ASC"])
			exactActive(t, "news", r.News, f["YTNEWS.DAT"])
			exactActive(t, "radio", r.Radio, f["YTRMSG.DAT"])
			if activeRaw(a[52*RecordSize:], 105) != encode(r.GroupSector) {
				t.Error("position")
			}
			for off, raw := range r.WorldFields {
				if raw != activeRaw(a, off) {
					t.Errorf("field %d got %x want %x", off, raw, activeRaw(a, off))
				}
			}
			if name == "kill-team-captain" {
				if r.WorldFields[51*RecordSize+109] != [4]byte{0, 0, 128, 0} || activeRaw(a[51*RecordSize:], 77) != activeRaw(b[51*RecordSize:], 77) {
					t.Error("team roster or retained captain")
				}
			}
			if name == "kill-assets" && len(r.WorldFields) != 10 {
				t.Error("estate fields", len(r.WorldFields))
			}
			exactActive(t, "input", b, original)
			b[10] ^= 1
			if out, e := ReplayShipRoute(b, 0, [4]byte{}); e == nil || out.Players != nil {
				t.Fatal("unknown input")
			}
		})
	}
}

func TestPlayerLottery(t *testing.T) {
	for _, name := range strings.Fields("lottery-all-clock-0 lottery-all-clock-4 lottery-all-clock-8 lottery-all-dead-recent lottery-all-dead-old lottery-cloaked-players lottery-dirty-free-slots lottery-selected-sector-mined lottery-full-planets lottery-selected-player-empty lottery-empty-players lottery-selected-sector-occupied") {
		t.Run(name, func(t *testing.T) {
			b, a, f := activeCapture(t, "maintenance-lottery", name)
			// Inferred centisecond schedules, independent of the Go replay.
			in := LotterySchedule{Low: 67, NewsClock: "00:00:00", ScoreClock: "00:00:00"}
			top, first, rest, award := .05, .05, .10, .16
			switch name {
			case "lottery-all-clock-4":
				in.NewsClock = "04:00:00"
				in.ScoreClock = in.NewsClock
				top, first, rest, award = 14400.06, 14400.06, 14400.06, 14400.06
			case "lottery-all-clock-8":
				in.NewsClock = "08:00:00"
				in.ScoreClock = in.NewsClock
				top, first, rest, award = 28800.02, 28800.02, 28800.02, 28800.07
			case "lottery-all-dead-old":
				in.ScoreClock = "00:00:01"
				top, first, rest, award = 1.15, 1.15, 1.20, 1.26
			case "lottery-cloaked-players":
				first = .10
			case "lottery-full-planets":
				in.Low = 227
				top, first = .10, .10
			}
			in.Top, in.First, in.Remaining, in.Selection = portSingleBytes(float32(top)), portSingleBytes(float32(first)), portSingleBytes(float32(rest)), portSingleBytes(float32(award))
			r, e := ReplayPlayerLottery(b, in)
			if e != nil {
				t.Fatal(e)
			}
			exactActive(t, "players", r.Players, a[RecordSize:51*RecordSize])
			exactActive(t, "score", r.Board, f["YTSCORE.ASC"])
			exactActive(t, "radio", r.Radio, f["YTRMSG.DAT"])
			exactActive(t, "news", r.News, f["YTNEWS.DAT"])
			if r.Winner > 0 {
				if r.WorldFields[(50+r.Sector)*RecordSize+93] != encode(r.Slot) {
					t.Fatal("missing award link")
				}

				exactActive(t, "planet", r.Planet, a[(4050+r.Slot)*RecordSize:(4051+r.Slot)*RecordSize])
				if activeRaw(a[(50+r.Sector)*RecordSize:], 93) != encode(r.Slot) || r.Draws != 1+19*56+1+12 {
					t.Error("link or draws")
				}
				if !bytes.HasSuffix(f["YTNEWS.DAT"], append(r.LotteryNews, 26)) {
					t.Error("award news")
				}
			} else if bytes.Contains(f["YTNEWS.DAT"], []byte("SUPER LOTTERY")) {
				t.Error("missing award")
			}
		})
	}
}

func TestActiveAdmission(t *testing.T) {
	b, _, _ := activeCapture(t, "xannor-ships", "kill-assets")
	orig := bytes.Clone(b)
	for _, state := range []uint32{0x1000000, 0x460899} {
		if r, e := ReplayShipRoute(b, state, [4]byte{}); e == nil || r.Players != nil || r.WorldFields != nil {
			t.Fatal("invalid state or estate schedule leaked work")
		}
	}
	exactActive(t, "failed route mutated input", b, orig)
	b, _, _ = activeCapture(t, "maintenance-lottery", "lottery-all-clock-0")
	in := LotterySchedule{NewsClock: "00:00:00", ScoreClock: "00:00:00", Top: portSingleBytes(.15)}
	if r, e := ReplayPlayerLottery(b, in); e == nil || r.Players != nil {
		t.Fatal("decreasing clock")
	}
	in.Top = [4]byte{}
	in.ScoreClock = "bad"
	if r, e := ReplayPlayerLottery(b, in); e == nil || r.News != nil || r.Planet != nil {
		t.Fatal("invalid publication")
	}
}

func TestLotteryRejectionStages(t *testing.T) {
	for name, count := range map[string]int{"lottery-all-clock-0": 1, "lottery-selected-player-empty": 2, "lottery-full-planets": 3, "lottery-selected-sector-occupied": 4} {
		b, _, _ := activeCapture(t, "maintenance-lottery", name)
		players, e := ReplayPlayerRecords(b, 298)
		if e != nil {
			t.Fatal(e)
		}
		state := uint32(0x7dac5d)
		if count == 1 {
			state = 0
		}
		s := activeStream{rng: qbrng.New(state)}
		r := ActiveResult{Players: players}
		timer := portSingleBytes(.16)
		r.award(b, &s, [3][4]byte{timer, timer, timer})
		if s.draws != count || r.Planet != nil || r.Radio != nil || r.WorldFields != nil {
			t.Errorf("%s consumed %d draws", name, s.draws)
		}
	}
}
