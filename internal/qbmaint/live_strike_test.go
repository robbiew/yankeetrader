package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

func checkLiveStrike(t *testing.T, key string, data []byte, arrival leaderArrival, seeds []ContinuationSeed) {
	t.Helper()
	raw, err := os.ReadFile("testdata/live_strike.json")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "1d9ec8e3bddde93f4fdae7597c05d24604bd840a2f99049e12d35f4e7fa8b650" {
		t.Fatal("live strike fixture", err)
	}
	var fixtures map[string]strikeTiming
	if err := json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatal(err)
	}
	want := fixtures[key]
	packed, err := os.ReadFile("testdata/strike_launch.gz")
	if err != nil {
		t.Fatal(err)
	}
	reader, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	raw, err = io.ReadAll(reader)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "bcd43a9b562c2fc5126df72bb76efe2d187e613b82bb54748ec1e73e9776704a" {
		t.Fatal("launch trace", err)
	}
	path, err := decodeAwardWork(raw[:len(raw)-64])
	if err != nil {
		t.Fatal(err)
	}
	a, positions, err := strikeLaunch(path)
	if err != nil {
		t.Fatal(err)
	}
	// Validate the timer and reseed at each helper from its launch position.
	var seed uint32
	ordinal := 0
	for i, e := range path {
		if e.family() == 0 {
			continue
		}
		if ordinal >= len(seeds) {
			t.Fatal("missing helper")
		}
		c := seeds[ordinal]
		timer := (&deletionClock{cycles: positions[i]}).read()
		rng := qbrng.New(c.OldState)
		rng.RandomizeMBF(timer)
		if c.Clock.Family != e.family() || c.Clock.Timer != timer || rng.State() != c.SeededState {
			t.Fatal("launch helper", ordinal, c, timer)
		}
		seed = rng.State()
		ordinal++
	}
	if seeds[ordinal-1].Clock.Caller != 0x3284 {
		t.Fatal("last candidate")
	}
	var buf []byte
	for _, v := range positions {
		buf = binary.LittleEndian.AppendUint32(buf, uint32(v))
	}
	digest := sha256.Sum256(buf)
	offset := len(raw) - 64
	if key == "hunt2559" {
		offset += 32
	}
	if !bytes.Equal(digest[:], raw[offset:offset+32]) {
		t.Fatal("pre-search position drift", a.at)
	}
	badLaunch, _, err := strikeLaunch(path)
	if err != nil {
		t.Fatal(err)
	}
	bad := arrival
	bad.state ^= 1
	if _, err := liveStrike(badLaunch, data, bad, seed); err == nil {
		t.Fatal("accepted changed arrival state")
	}
	got, err := liveStrike(a, data, arrival, seed)
	if err != nil {
		t.Fatal(err)
	}
	if len(want.Services) != len(got.Services) || len(want.Samples) != len(got.Samples) {
		t.Fatal("strike extent", len(want.Services), len(got.Services), len(want.Samples), len(got.Samples))
	}
	for i, v := range got.Services {
		if v != want.Services[i] {
			t.Errorf("service %d drift %d", i, v-want.Services[i])
		}
	}
	for i, v := range got.Samples {
		if v != want.Samples[i] {
			t.Errorf("sample %d got %v want %v", i, v, want.Samples[i])
			break
		}
	}
}

func TestStrikeLaunchGuards(t *testing.T) {
	if _, _, err := strikeLaunch(nil); err == nil {
		t.Fatal("accepted empty prefix")
	}
	path := make([]awardService, 22176)
	path[0] = awardService{Function: 44, Core: 10, Cursor: 10}
	if _, _, err := strikeLaunch(path); err == nil {
		t.Fatal("accepted cursor outside foreground work")
	}
}
