package qbmaint

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func checkLiveStrike(t *testing.T, key string, data []byte, arrival leaderArrival, seed uint32) {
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
	bad := arrival
	bad.state ^= 1
	if _, err := liveStrike(data, bad, seed); err == nil {
		t.Fatal("accepted changed arrival state")
	}
	got, err := liveStrike(data, arrival, seed)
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
