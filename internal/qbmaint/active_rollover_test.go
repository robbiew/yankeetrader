package qbmaint

import (
	"fmt"
	"testing"
)

func TestProductionRollover(t *testing.T) {
	runs := readObservations(t, "rollover", "54652533592512e7fa381fe3df3f9c3298d1b8ef8de35403853686cb875af264")
	for _, tc := range []struct{ cycles, wrap, change int }{
		{14000, 866, 866}, {14750, 915, 916}, {16100, 1002, 1002},
	} {
		key := fmt.Sprint(tc.cycles)
		t.Run(key, func(t *testing.T) {
			d := runs[key]
			prior, err := activeFingerprint(d.Before)
			if err != nil {
				t.Fatal(err)
			}
			row, err := ReplayMidnightMaintenance(d.Before, tc.cycles)
			if err != nil {
				t.Fatal(err)
			}
			verifyCivil(t, d, row)
			after, _ := activeFingerprint(d.Before)
			if prior != after || row.Day != 310 {
				t.Fatal("changed input or launch day")
			}
			for k, b := range d.After {
				exactActive(t, k, row.Files[k], b)
			}
			world := row.Files["YTDATA.DAT"]
			for i := 1; i <= PortCount+4; i++ {
				r, dayOffset, timeOffset := 3051+i, 45, 101
				if i > PortCount {
					r, dayOffset, timeOffset = []int{4052, 4115, 4150, 4151}[i-PortCount-1], 41, 89
				}
				raw := world[(r-1)*RecordSize:]
				day := 310
				if i >= tc.change {
					day++
				}
				stamp := [4]byte(raw[timeOffset:])
				if [4]byte(raw[dayOffset:]) != encode(day) || !validEconomyMinute(portSingleValue(stamp), i < tc.wrap) {
					t.Fatal("day/time mismatch at", r)
				}
				if i == tc.wrap && stamp != [4]byte{0, 0, 0x48, 0} {
					t.Fatal("midnight residue", stamp)
				}
			}
			if next, e := ReplayMidnightMaintenance(row.Files, tc.cycles); e == nil || next.Files != nil {
				t.Fatal("accepted unqualified next day")
			}
		})
	}
	old := readObservations(t, "timing_midnight", "cfcc33141f9a2abe350179b99f0012fd0329058922bcb2cc557b3add9426c97d")
	for k, d := range old {
		runs[k] = d
	}
	for k, d := range runs {
		stop := readCheckpoint(t, "watermark", k, "1b08453c3a8140ab568aa1d0df000253e5348347622125daaec6bc70ace50ed2")
		exactActive(t, k, stop.sample(t, "5785"), d.After["YTDATA.DAT"][81:85])
	}
}
