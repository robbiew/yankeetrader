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

// DOS function, PIC, remaining cycles, cycle left, rate, CX or heap
// cursor, heap end. These are observations, never predictor inputs.
type ioCall [7]int64

func (c ioCall) position() int64 { return (c[1]+1)*c[4] - c[2] - c[3] }

type launchArchive struct {
	Rows    map[string][]ioCall
	Headers map[int][]int
}

func launchControls(t *testing.T) launchArchive {
	t.Helper()
	raw, err := os.ReadFile("testdata/launch_io.json.gz")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "f144ae11adfb32e5c3613735aea2e8ae2ca9ecdc5d3a4907299b9361d7b62ca7" {
		t.Fatal("launch archive", err)
	}
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	var a launchArchive
	if err = json.NewDecoder(z).Decode(&a); err != nil {
		t.Fatal(err)
	}
	if len(a.Rows) != 30 || len(a.Headers) != 37 {
		t.Fatal("incomplete acquisition")
	}
	return a
}

func TestNovemberLaunchIO(t *testing.T) {
	a := launchControls(t)
	for _, n := range []int{35, 61} {
		if _, err := EstimateNovemberStartup(n); err == nil {
			t.Fatal(n)
		}
	}
	for n := 36; n <= 60; n++ {
		if _, ok := a.Rows[fmt.Sprintf("14750-%d", n)]; !ok {
			t.Fatal("missing mount length", n)
		}
	}
	controls := novemberControls(t)
	full := 0
	for key, e := range a.Rows {
		var rate, length int
		if _, err := fmt.Sscanf(key, "%d-%d", &rate, &length); err != nil {
			t.Fatal(key)
		}
		if len(e) != 123 && len(e) != 6880 {
			t.Fatal(key)
		}
		checkLoader(t, rate, length, e)
		if len(e) == 6880 {
			full++
			reference := key
			if rate == 14750 {
				reference = "14750-60"
				if length <= 43 {
					reference = "14750-36"
				}
			}
			clocks := controls[reference].Events
			idx := -4 // skip the shell's clock calls
			for _, call := range e {
				if call[0] < 42 || call[0] > 45 {
					continue
				}
				if idx >= 0 && (idx >= len(clocks) || [5]int64(call[:5]) != [5]int64(clocks[idx][:5])) {
					t.Fatal(key, "clock disagreement", idx)
				}
				idx++
			}
			if idx != 2004 {
				t.Fatal(key, idx)
			}
			checkHeapScan(t, e, a.Headers)
		}
	}
	if full != 10 {
		t.Fatal(full)
	}
}

func checkLoader(t *testing.T, rate, length int, e []ioCall) {
	t.Helper()
	if e[23][0] != 0x3f || e[23][5] != 65024 || e[24][0] != 0x3f || e[24][5] != 6224 || e[25][0] != 0x42 || e[122][0] != 0x2c {
		t.Fatal("loader order")
	}
	r := int64(rate)
	read := e[23].position()
	boundary := (read/r + 1) * r
	if e[24].position() != boundary+31 || e[25].position() != boundary+r+23 {
		t.Fatal("loader alignment", rate, length)
	}
	startup := e[122].position()
	if rate == 14750 {
		if err := read - (116552 + 184*int64(length-36)); err < -10 || err > 10 {
			t.Fatal("first read", length, err)
		}
		want, err := EstimateNovemberStartup(length)
		if err != nil || startup != want {
			t.Fatal(length, startup, want, err)
		}
		if e[5].position() != 89684 || e[6].position() != 94377+92*int64(length-36) {
			t.Fatal("shell path cost", length)
		}
		return
	}
	tail := map[int]int64{10000: 53077, 10250: 53151, 13750: 53586, 14000: 53586, 15000: 53660}[rate]
	if startup != loaderStartup(read, r, tail) {
		t.Fatal(rate, startup)
	}
}

// BRUN30 odd tags are free extents minus one. Even tags point at
// descriptors, whose lengths are retained directly after the tag.
func finalFreeRun(t *testing.T, cursor int, headers []int) int {
	t.Helper()
	count := 0
	for i := 0; i < len(headers); i++ {
		tag := headers[i]
		if tag&1 != 0 {
			cursor += tag + 1
			count++
		} else {
			i++
			if i >= len(headers) {
				t.Fatal("truncated descriptor")
			}
			cursor += (headers[i] + 3) &^ 1
			count = 0
		}
	}
	if cursor != 0xfc56 {
		t.Fatal("heap end", cursor)
	}
	return count
}

func checkHeapScan(t *testing.T, e []ioCall, headers map[int][]int) {
	t.Helper()
	for i := 884; i <= 890; i++ {
		if len(headers[i]) != 0 {
			finalFreeRun(t, 0x9360, headers[i])
		}
	}
	walks := 0
	for i, step := range novemberHeap {
		j := 884 + 6*i
		for k, fn := range []int64{0x2a, 0x2c, 0x42, 0x40, 0x42, 0x3f} {
			if j+k >= len(e) {
				break
			}
			event := e[j+k]
			if event[0] != fn || event[4] != e[0][4] {
				t.Fatal("function", i+1, k)
			}
			if fn == 0x2a || fn == 0x2c || fn == 0x42 {
				cursor := step.seek
				if k == 0 {
					cursor = step.date
				} else if k == 1 {
					cursor = step.timer
				}
				if event[5] != int64(cursor) || event[6] != 0xfc56 {
					t.Fatal("cursor", i+1, k, event)
				}
			}
			if j+k+1 == len(e) {
				break
			}
			next := e[j+k+1]
			delta := next.position() - event.position()
			want := 0
			if step.beforeDate != 0 {
				t.Fatal("unexpected DATE allocation walk", i+1)
			}
			if k == 0 {
				want = step.beforeTimer
			} else if k == 1 {
				want = step.beforeSeek
			}
			if delta <= 0 || (delta > 25000) != (want > 0) {
				t.Fatal("cost", i+1, k, delta, want)
			}
			if want > 0 {
				walks++
				if finalFreeRun(t, int(event[5]), headers[j+k]) != want || finalFreeRun(t, int(next[5]), headers[j+k+1]) != 1 {
					t.Fatal("coalescing", i+1, k)
				}
				// Eight guest instructions per additional free block. The
				// residual includes ordinary date formatting or stock work.
				residual := delta - int64(8*(want-1))
				if k == 0 && (residual < 3000 || residual > 4000) || k == 1 && (residual < 8500 || residual > 10500) {
					t.Fatal("residual", i+1, residual)
				}
			}
		}
	}
	if walks != 4 {
		t.Fatal(walks)
	}
}

// Count extents at the opening TIMER. Treat the short live string at
// 0x9774 as reusable on the next visit. Six DATE temporaries have
// already split the tail by this point.
func TestNovemberInitialSpans(t *testing.T) {
	headers := launchControls(t).Headers[firstDateCall+1]
	var blocks [5]int
	cursor := 0x9360
	for i := 0; i < len(headers); i++ {
		tag := headers[i]
		for j, span := range novemberSpans {
			if cursor >= span[0] && cursor < span[1] {
				blocks[j]++
			}
		}
		if tag&1 != 0 {
			cursor += tag + 1
		} else {
			i++
			cursor += (headers[i] + 3) &^ 1
		}
	}
	blocks[4] -= 6
	if cursor != 0xfc56 || blocks != novemberBlocks {
		t.Fatal(cursor, blocks)
	}
}

// The PC observer counts dispatches. Repeated string iterations and
// refunds change charged work without another instruction dispatch.
func TestNovemberInstructionPaths(t *testing.T) {
	row := loadCallbacks(t, "port_pc", 1, "8a4c39a6d67f2e38917b1a2635d0afcad840e35ffbd5d82c680da1de9e97e31f")["14750-60-empty"]
	if len(row.Work) != 45 {
		t.Fatal(len(row.Work))
	}
	for _, x := range row.Work {
		if len(x) != 3 {
			t.Fatal(x)
		}
		i, dispatches, joins := int(x[0]), x[1], x[2]
		if i < firstDateCall {
			// The differential at seek 755 is 136 cycles. Reads 848 and
			// 850 have smaller measured differences.
			charge := map[int]int64{755: 136, 848: 1, 850: 6}[i]
			if dispatches+charge != setupLoop(i).Core || joins != 0 {
				t.Fatal(x)
			}
			continue
		}
		port := 1 + (i-firstDateCall)/6
		step := novemberHeap[port-1]
		var cost, iterations int64
		switch (i - firstDateCall) % 6 {
		case 0:
			cost, _ = datePath(port)
			cost -= 7
			iterations = step.joins[0]
		case 1:
			// Inventory arithmetic varies. Check its twelve allocations
			// independently of any comparison and production charges.
			if joins != step.joins[1] {
				t.Fatal(port, x, step.joins)
			}
			continue
		case 3:
			cost = novemberWrite(port).cost - 104
			if port+1 == PortCount {
				cost--
			} // One more charge without a new dispatch.
		case 5:
			cost = novemberPath(port, 3).cost
			iterations = step.joins[2]
		default:
			t.Fatal(x)
		}
		if cost != dispatches || iterations != joins {
			t.Fatal(port, x, cost, iterations)
		}
	}
}
