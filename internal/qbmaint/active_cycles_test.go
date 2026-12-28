package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

type cycleControl struct {
	Events [][6]int64
	Files  map[string]string
	Scan   struct {
		Ports   string
		Changes map[int]string
	}
}

func novemberControls(t *testing.T) map[string]cycleControl {
	t.Helper()
	raw, err := os.ReadFile("testdata/november_cycles.json.gz")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "56903e729b88d04dff78023673b27c3abb3b332eab5d3caa3e6f8b7bca78bd38" {
		t.Fatal("cycle archive", err)
	}
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var cases map[string]cycleControl
	if err = json.NewDecoder(z).Decode(&cases); err != nil || len(cases) != 7 {
		t.Fatal("controls", err)
	}
	return cases
}

func TestNovemberScan(t *testing.T) {
	cases := novemberControls(t)
	old := readObservations(t, "rollover", "54652533592512e7fa381fe3df3f9c3298d1b8ef8de35403853686cb875af264")
	before := old["14000"].Before["YTDATA.DAT"]
	for _, tc := range []struct{ rate, length, start, first, wrap, change int }{
		{10000, 60, 153100, 363275, 615, 615}, {10250, 60, 155674, 364843, 631, 632},
		{13750, 60, 191109, 402570, 850, 851}, {14000, 60, 193609, 405542, 866, 866},
		{14750, 60, 201183, 413880, 915, 916}, {15000, 60, 203683, 417821, 930, 930},
		{14750, 36, 186433, 399130, 916, 917},
	} {
		key := fmt.Sprintf("%d-%d", tc.rate, tc.length)
		t.Run(key, func(t *testing.T) {
			row := cases[key]
			if len(row.Events) != 2004 || len(row.Files) != 6 {
				t.Fatal("incomplete control")
			}
			positions := make([]int64, len(row.Events))
			for i, r := range row.Events {
				fn := int64(42)
				// Opening calls start with TIMER. Each port starts with DATE.
				if i < 4 && i%2 == 0 || i >= 4 && i%2 == 1 {
					fn = 44
				}
				if r[0] != fn || r[4] != int64(tc.rate) {
					t.Fatal("call order", i)
				}
				positions[i] = (r[1]+1)*r[4] - r[2] - r[3]
				if (setTicks(86399)+positions[i]*1193182/(65536000*r[4]))%biosDayTicks != r[5] {
					t.Fatal("BIOS tick", i)
				}
			}
			s, err := ReconstructNovemberScan(tc.rate, positions)
			if err != nil {
				t.Fatal(err)
			}
			if positions[0] != int64(tc.start) || positions[5] != int64(tc.first) {
				t.Fatal("phase")
			}
			if d, ok := old[fmt.Sprint(tc.rate)]; ok && tc.length == 60 {
				exactActive(t, "startup", s.Startup[:], d.sample(t, "85"))
				for name, b := range d.After {
					if row.Files[name] != fmt.Sprintf("%x", sha256.Sum256(b)) {
						t.Fatal(name)
					}
				}
			}
			stamp := ""
			for i := 0; i < PortCount; i++ {
				if v, ok := row.Scan.Changes[i+1]; ok {
					stamp = v
				}
				if fmt.Sprintf("%x%x", encode(s.Ports.Days[i]), s.Ports.TimerMinutes[i]) != stamp {
					t.Fatal("date or timer", i+1)
				}
				if s.DateLead[i] <= 0 || s.DateLead[i] >= s.Advance[i] {
					t.Fatal("read interval", i+1)
				}
				long := i == 0 || i == 234 || i == 469 || i == 703 || i == 937
				if (s.Advance[i] > 25000) != long {
					t.Fatal("cost", i+1)
				}
			}
			checkNovemberBlock(t, before, s.Ports, tc.wrap, tc.change, row.Scan.Ports)
			for _, bad := range []int64{0, positions[4], 1 << 62} {
				positions[5] = bad
				if out, e := ReconstructNovemberScan(tc.rate, positions); e == nil || out.Ports.Days != nil {
					t.Fatal("invalid position", bad)
				}
			}
		})
	}
}

func TestNovemberScanRejectsInvalidInputs(t *testing.T) {
	positions := make([]int64, 2004)
	for i := range positions {
		positions[i] = int64(i+1) * 10000
	}
	late := append([]int64(nil), positions...)
	late[0] = 800000
	for _, tc := range []struct {
		rate  int
		input []int64
	}{
		{9999, positions}, {15001, positions}, {14000, positions[:2003]}, {14000, append(positions, 1)},
		{14000, late},
	} {
		if _, err := ReconstructNovemberScan(tc.rate, tc.input); err == nil {
			t.Fatal(tc.rate, len(tc.input))
		}
	}
}

func checkNovemberBlock(t *testing.T, before []byte, ports EvolvedPortSchedule, wrap, change int, hash string) {
	t.Helper()
	m := &midnightTiming{timerWrap: wrap, dateChange: change}
	block, _, err := portEconomy(before, ports, portProfile{survivor: true, hiring: true, titled: true, midnight: m})
	if err != nil {
		t.Fatal(err)
	}
	// The retained file is post-hiring. Apply its tax to the sole funded
	// port using the before balance, without reading the DOS output.
	balance, ok := integer([4]byte(before[treasuryOffset:]))
	if !ok || hiringTax(balance) != 9 {
		t.Fatal("unexpected Base treasury")
	}
	net := encode(balance - hiringTax(balance))
	copy(block[treasuryOffset-PortStart:], net[:])
	if fmt.Sprintf("%x", sha256.Sum256(block)) != hash {
		t.Fatal("post-tax port block")
	}
}
