package qbmaint

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"testing"
)

type irqRun struct {
	ordinaryTrace
	Before  string
	Markers [][3]int64
}

func irqControls(t *testing.T) map[string]irqRun {
	t.Helper()
	return loadIRQArchive(t, "port_irq", "1426a8d5b60f031c419e8d3dba83adbca1bf29a514ff1db310d46303aeba23b6", 39)
}

func loadIRQArchive(t *testing.T, name, digest string, count int) map[string]irqRun {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".json.gz")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != digest {
		t.Fatal("IRQ archive", err)
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var runs map[string]irqRun
	if err = json.NewDecoder(z).Decode(&runs); err != nil || len(runs) != count {
		t.Fatal("IRQ controls", err)
	}
	return runs
}

func TestNovemberLoaderEdge(t *testing.T) {
	runs := irqControls(t)
	prior := ordinaryControls(t)
	_, ports := ordinaryBase(t)
	for n := 10990; n <= 11025; n++ {
		row, ok := runs[fmt.Sprintf("%d-base", n)]
		p := row.Positions
		if !ok {
			p = prior[n].Positions
		}
		if len(p) != 6880 {
			t.Fatal("missing edge control", n)
		}
		rate := int64(n)
		if p[19] != min(p[18]+114, 9*rate+8) || p[23] != p[19]+60 || p[25] != (p[23]/rate+2)*rate+23 || p[122]-p[25] != 53222 {
			t.Fatal("loader sequence", n, p[18:26])
		}
		estimate, err := EstimateNovemberBase(n, ports)
		if err != nil || estimate.Startup != p[122] {
			t.Fatal(n, estimate.Startup, p[122], err)
		}
	}
}

// Independently permute the three commodity arrays and remap the class.
// Preserve the pricing, treasury and ownership fields outside these arrays.
func stockLayout(t *testing.T, base []byte, name string) []byte {
	t.Helper()
	if name == "base" {
		return base
	}
	order, ok := map[string][3]int{"rotate": {1, 2, 0}, "reverse": {2, 1, 0}}[name]
	if !ok {
		t.Fatal(name)
	}
	data := bytes.Clone(base)
	for i := 0; i < PortCount; i++ {
		at := PortStart + i*RecordSize
		c, ok := integer([4]byte(base[at+41:]))
		if !ok || c < 1 || c > 3 {
			t.Fatal("port class", i)
		}
		for dest, source := range order {
			for _, offset := range []int{49, 61, 73} {
				x, y := at+offset+4*dest, at+offset+4*source
				copy(data[x:x+4], base[y:y+4])
			}
			if 3-source == c {
				v := encode(3 - dest)
				copy(data[at+41:], v[:])
			}
		}
	}
	return data
}

func checkIRQBlock(t *testing.T, n int, run irqRun, before []byte) (timerErrors, dateErrors int) {
	t.Helper()
	p := run.Positions
	ports := before[PortStart : PortStart+RecordSize*PortCount]
	estimate, err := EstimateNovemberBase(n, ports)
	if err != nil || estimate.Startup != p[122] {
		t.Fatal("startup", n, err)
	}
	return checkFullTrace(t, n, run, before, estimate)
}

func checkFullTrace(t *testing.T, n int, run irqRun, before []byte, estimate NovemberEstimate) (timerErrors, dateErrors int) {
	t.Helper()
	p := run.Positions
	tick := func(at int64) int64 { return at * 1193182 / (65536000 * int64(n)) }
	clocks := []int64{p[122], p[131], p[657], p[658]}
	wrap, change := 0, 0
	for i := 0; i < PortCount; i++ {
		j := 884 + 6*i
		clocks = append(clocks, p[j], p[j+1])
		if wrap == 0 && tick(p[j+1]) >= 19 {
			wrap = i + 1
		}
		if change == 0 && tick(p[j]) >= 19 {
			change = i + 1
		}
		if tick(estimate.Timer[i]) != tick(p[j+1]) {
			timerErrors++
		}
		if (tick(estimate.Date[i]) >= 19) != (tick(p[j]) >= 19) {
			dateErrors++
		}
	}
	scan, err := ReconstructNovemberScan(n, clocks)
	if err != nil {
		t.Fatal(n, err)
	}
	stamp := ""
	for i := 0; i < PortCount; i++ {
		if v, ok := run.Scan.Changes[i+1]; ok {
			stamp = v
		}
		if stamp != fmt.Sprintf("%x%x", encode(scan.Ports.Days[i]), scan.Ports.TimerMinutes[i]) {
			t.Fatal("stamp", n, i+1)
		}
	}
	checkNovemberBlock(t, before, scan.Ports, wrap, change, run.Scan.Ports)
	return
}

// Compare the same fitted cost with changed and original stocks, using
// the measured tick and removing observed IRQ time from both comparisons.
func stockResiduals(n int, row irqRun, irqs []NovemberIRQ, base, before []byte) (int64, int64) {
	p := row.Positions
	rate := int64(n)
	services := make(map[int]int64)
	for _, irq := range irqs {
		services[irq.NextCall] = irq.Service
	}
	var changed, unchanged int64
	for i := 0; i < PortCount-1; i++ {
		j := 885 + 6*i
		tick := p[j] * 1193182 / (65536000 * rate)
		cost := p[j+1] - p[j] - services[j+1]
		if novemberHeap[i].beforeSeek > 0 {
			cost -= 34550
		}
		at := PortStart + i*RecordSize
		residual := func(b []byte) int64 {
			d := cost - stockCost(b[at:], i, tick, rate)
			return max(d, -d)
		}
		changed += residual(before)
		unchanged += residual(base)
	}
	return changed, unchanged
}

func TestNovemberIRQAndStocks(t *testing.T) {
	runs := irqControls(t)
	base, _ := ordinaryBase(t)
	prior := ordinaryControls(t)
	counts := map[int64]int{}
	var maxDelay, total, actualCost, originalCost int64
	var changed, wrongTimer, wrongDay int
	for key, row := range runs {
		var n int
		var layout string
		if _, err := fmt.Sscanf(key, "%d-%s", &n, &layout); err != nil {
			t.Fatal(key)
		}
		before := stockLayout(t, base, layout)
		if fmt.Sprintf("%x", sha256.Sum256(before)) != row.Before || len(row.Files) != 6 {
			t.Fatal("layout", key)
		}
		irqs, err := IsolateNovemberIRQs(n, row.Positions, row.Markers)
		if err != nil {
			t.Fatal(key, err)
		}
		for _, irq := range irqs {
			if irq.Foreground <= 0 {
				t.Fatal("interval", key)
			}
			counts[irq.Service]++
			total += irq.Service
			maxDelay = max(maxDelay, irq.Delay)
		}
		if layout == "base" {
			if old, ok := prior[n]; ok {
				for i, p := range old.Positions {
					if p != row.Positions[i] {
						t.Fatal("changed clock", key, i)
					}
				}
				for name, hash := range old.Files {
					if row.Files[name] != hash {
						t.Fatal("changed file", key, name)
					}
				}
			}
		}
		a, b := checkIRQBlock(t, n, row, before)
		if layout != "base" {
			changed++
			aCost, oCost := stockResiduals(n, row, irqs, base, before)
			actualCost += aCost
			originalCost += oCost
			wrongTimer += a
			wrongDay += b
			t.Log(key, a, b)
		}
	}
	if !maps.Equal(counts, map[int64]int{21: 4, 22: 89, 23: 857, 24: 31, 25: 54, 26: 6}) || total != 24003 || maxDelay != 547 {
		t.Fatal("IRQ distribution", counts, total, maxDelay)
	}
	if changed != 6 || wrongTimer != 27 || wrongDay != 2 || actualCost != 345874 || originalCost != 517419 {
		t.Fatal("changed stocks", changed, wrongTimer, wrongDay, actualCost, originalCost)
	}
}

func TestNovemberIRQRejectsCorruption(t *testing.T) {
	row := irqControls(t)["11010-base"]
	for _, mutate := range []func([][3]int64){
		func(m [][3]int64) { m[0][0] = -1 },
		func(m [][3]int64) { m[1][1] = 264 },
		func(m [][3]int64) { m[2][2] = m[1][2] },
		func(m [][3]int64) { m[3][2] = row.Positions[m[0][0]] },
	} {
		m := append([][3]int64(nil), row.Markers...)
		mutate(m)
		if got, err := IsolateNovemberIRQs(11010, row.Positions, m); err == nil || got != nil {
			t.Fatal("accepted corrupted IRQ")
		}
	}
	if got, err := IsolateNovemberIRQs(11010, row.Positions, row.Markers[4:]); err == nil || got != nil {
		t.Fatal("accepted missing IRQ")
	}
}
