package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"
)

var inventories = []string{"empty", "half", "eight", "mixed"}

func partialWorld(t *testing.T, base []byte, name string) []byte {
	t.Helper()
	b := bytes.Clone(base)
	for i := 0; i < PortCount; i++ {
		for j := 0; j < 3; j++ {
			a := PortStart + i*RecordSize + 49 + j*4
			mode := name
			if name == "mixed" {
				mode = inventories[(i+j)%4]
			}
			value := func(at int) float32 { return float32(portSingleValue([4]byte(base[at:]))) }
			var stock float32
			switch mode {
			case "empty":
			case "half":
				stock = value(a) / 2
			case "eight":
				stock = 8 * value(a+12)
			case "mixed":
				continue
			default:
				t.Fatal(mode)
			}
			raw := portSingleBytes(stock)
			copy(b[a:], raw[:])
		}
	}
	return b
}

func TestPartialForecast(t *testing.T) {
	base, _ := ordinaryBase(t)
	var predictions []NovemberEstimate
	for _, n := range []int{12125, 14125} {
		for _, k := range inventories {
			before := partialWorld(t, base, k)
			v, err := EstimateNovemberInventory(n, before[PortStart:PortStart+PortCount*RecordSize])
			if err != nil {
				t.Fatal(err)
			}
			predictions = append(predictions, v)
		}
	}
	b, _ := json.Marshal(predictions)
	if h := fmt.Sprintf("%x", sha256.Sum256(b)); h != "eda1e2e17ce8375a7c9fdf370320b8327a3d7b1fa58c85eb315e778206e3d441" {
		t.Fatal(h)
	}
}

type drift struct {
	cycles      int64
	ticks, days int
}

func (d *drift) add(n int, p []int64, v NovemberEstimate) {
	tick := func(at int64) int64 { return at * 1193182 / (65536000 * int64(n)) }
	for i := range v.Timer {
		j := 884 + 6*i
		diff := p[j+1] - v.Timer[i]
		d.cycles += max(diff, -diff)
		if tick(v.Timer[i]) != tick(p[j+1]) {
			d.ticks++
		}
		if (tick(v.Date[i]) >= 19) != (tick(p[j]) >= 19) {
			d.days++
		}
	}
}

func TestPartialFullStockDrift(t *testing.T) {
	controls := ordinaryControls(t)
	_, ports := ordinaryBase(t)
	var previous, current, single drift
	for n := 10125; n < 15000; n += 250 {
		p := controls[n].Positions
		baseline, err := EstimateNovemberBase(n, ports)
		if err != nil {
			t.Fatal(err)
		}
		previous.add(n, p, baseline)
		single.add(n, p, inventoryEstimate(int64(n), ports, 0))
		got, err := EstimateNovemberInventory(n, ports)
		if err != nil {
			t.Fatal(err)
		}
		current.add(n, p, got)
	}
	if previous != (drift{45764116, 71, 4}) || single != (drift{61070794, 99, 6}) || current != (drift{42014416, 67, 3}) {
		t.Fatal(previous, single, current)
	}
}

func TestPartialDOS(t *testing.T) {
	runs := loadIRQArchive(t, "partial_ports", "1d60b234e4845c6345e7a0a984dab09f6142b92b45b14f70035f2f8b0baf8473", 28)
	base, _ := ordinaryBase(t)
	var held, single drift
	for _, name := range inventories {
		before := partialWorld(t, base, name)
		ports := before[PortStart : PortStart+PortCount*RecordSize]
		for _, n := range []int{10000, 11010, 14750, 12125, 14125} {
			key := fmt.Sprintf("%d-%s", n, name)
			run := runs[key]
			if fmt.Sprintf("%x", sha256.Sum256(before)) != run.Before || len(run.Files) != 6 {
				t.Fatal(key)
			}
			p := run.Positions
			if _, err := IsolateNovemberIRQs(n, p, run.Markers); err != nil {
				t.Fatal(key, err)
			}
			clocks := []int64{p[122], p[131], p[657], p[658]}
			for j := 884; j < len(p); j += 6 {
				clocks = append(clocks, p[j], p[j+1])
			}
			block, stats, err := ReplayNovemberPartialPorts(before, n, clocks)
			if err != nil || fmt.Sprintf("%x", sha256.Sum256(block)) != run.Scan.Ports {
				t.Fatal("post-tax block", key, err)
			}
			if n == 10000 {
				damaged := bytes.Clone(before)
				damaged[PortStart+49] ^= 1
				if b, s, e := ReplayNovemberPartialPorts(damaged, n, clocks); e == nil || b != nil || s != (EvolvedPortStats{}) {
					t.Fatal("changed inventory accepted")
				}
				if v, e := EstimateNovemberInventory(n, damaged[PortStart:PortStart+RecordSize*PortCount]); e == nil || v != (NovemberEstimate{}) {
					t.Fatal("changed forecast input accepted")
				}
				if _, e := EstimateNovemberBase(n, ports); e == nil {
					t.Fatal("partial stock admitted by full profile")
				}
			}
			changed := 0
			for i := 0; i < len(block); i += RecordSize {
				if !bytes.Equal(block[i+41:i+45], ports[i+41:i+45]) {
					changed++
				}
			}
			if n == 14750 {
				crossed := portSingleValue([4]byte(block[len(block)-RecordSize+45:])) == 311
				if crossed != (name != "empty") {
					t.Fatal("midnight crossing", key)
				}
			}
			if name == "mixed" {
				want := 392
				if n == 11010 {
					want = 393
				}
				if changed != want || stats.RatePromotions != 750 {
					t.Fatal(key, stats)
				}
			} else if changed != 0 || stats.RatePromotions != 0 {
				t.Fatal(key, stats)
			}
			if n == 12125 || n == 14125 {
				got, err := EstimateNovemberInventory(n, ports)
				if err != nil {
					t.Fatal(err)
				}
				// Show how close each date miss is to the midnight edge.
				edge := (19*65536000*int64(n) + 1193181) / 1193182
				unaveraged := inventoryEstimate(int64(n), ports, 0)
				for i, date := range unaveraged.Date {
					actual := p[884+6*i]
					if (date >= edge) != (actual >= edge) {
						t.Logf("%s port %d DATE relative to midnight: DOS %+d, single path %+d cycles", key, i+1, actual-edge, date-edge)
					}
				}
				held.add(n, p, got)
				single.add(n, p, unaveraged)
			}
			if n == 10000 {
				if b, s, e := ReplayNovemberPartialPorts(base, n, clocks); e == nil || b != nil || s != (EvolvedPortStats{}) {
					t.Fatal("unmodified world accepted")
				}
				if b, s, e := ReplayNovemberPartialPorts(before, n, clocks[1:]); e == nil || b != nil || s != (EvolvedPortStats{}) {
					t.Fatal("short schedule accepted")
				}
				clocks[5] = clocks[4]
				if b, s, e := ReplayNovemberPartialPorts(before, n, clocks); e == nil || b != nil || s != (EvolvedPortStats{}) {
					t.Fatal("invalid clock accepted")
				}
			}
		}
		if !bytes.Equal(before, partialWorld(t, base, name)) {
			t.Fatal("input mutated")
		}
	}
	// Both prediction digests were frozen before their DOS runs.
	if single != (drift{11097633, 13, 2}) || held != (drift{13405688, 18, 0}) {
		t.Fatal("partial holdout", single, held)
	}
	var oldFull, newFull drift
	for n := 10225; n < 15000; n += 625 {
		key := fmt.Sprintf("%d-base", n)
		row := runs[key]
		if fmt.Sprintf("%x", sha256.Sum256(base)) != row.Before || len(row.Files) != 6 {
			t.Fatal(key)
		}
		if _, err := IsolateNovemberIRQs(n, row.Positions, row.Markers); err != nil {
			t.Fatal(key, err)
		}
		ports := base[PortStart : PortStart+RecordSize*PortCount]
		prior, err := EstimateNovemberBase(n, ports)
		if err != nil {
			t.Fatal(err)
		}
		now, err := EstimateNovemberInventory(n, ports)
		if err != nil {
			t.Fatal(err)
		}
		checkFullTrace(t, n, row, base, now)
		oldFull.add(n, row.Positions, prior)
		newFull.add(n, row.Positions, now)
	}
	if oldFull != (drift{30144882, 35, 2}) || newFull != (drift{24509652, 28, 2}) {
		t.Fatal("full holdout", oldFull, newFull)
	}
}

func TestFullDriftForecast(t *testing.T) {
	_, ports := ordinaryBase(t)
	var predictions []NovemberEstimate
	for n := 10225; n < 15000; n += 625 {
		got, err := EstimateNovemberInventory(n, ports)
		if err != nil {
			t.Fatal(err)
		}
		predictions = append(predictions, got)
	}
	b, _ := json.Marshal(predictions)
	if h := fmt.Sprintf("%x", sha256.Sum256(b)); h != "b669ce2cd3a3129df832ced4a7f76250b12e9e6c05413326f1b06fb370eb6c77" {
		t.Fatal(h)
	}
}
