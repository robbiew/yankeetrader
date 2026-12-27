package qbmaint

import (
	"bytes"
	"maps"
	"testing"
)

func TestActiveMidnight(t *testing.T) {
	cases := readObservations(t, "timing_midnight", "cfcc33141f9a2abe350179b99f0012fd0329058922bcb2cc557b3add9426c97d")
	for key, n := range map[string]int{"100000": 100000, "80000": 80000, "50000": 50000} {
		t.Run(key, func(t *testing.T) {
			d := cases[key]
			d.Traces = readCheckpoint(t, "midnight", key, "12732ee0f0480f55934b9435bb242cfdafaf6bf0760ae6f0e395475c75670a25").Traces
			prior, err := activeFingerprint(d.Before)
			if err != nil {
				t.Fatal(err)
			}
			row, err := ReplayMidnightMaintenance(d.Before, n)
			if err != nil {
				t.Fatal(err)
			}
			verifyCivil(t, d, row)
			after, _ := activeFingerprint(d.Before)
			if prior != after || row.Day != 310 || len(row.Files) != 6 {
				t.Fatal("mutation, date or file set")
			}
			for name, b := range d.After {
				exactActive(t, name, row.Files[name], b)
			}
			if out, err := ReplayMidnightMaintenance(d.Before, n+1); err == nil || out.Files != nil {
				t.Fatal("unqualified rate")
			}
			wrong := maps.Clone(d.Before)
			wrong["YTDATA.DAT"] = bytes.Clone(wrong["YTDATA.DAT"])
			wrong["YTDATA.DAT"][4149*RecordSize+77] ^= 1
			if out, err := ReplayMidnightMaintenance(wrong, n); err == nil || out.Files != nil {
				t.Fatal("altered world")
			}
		})
	}
}
