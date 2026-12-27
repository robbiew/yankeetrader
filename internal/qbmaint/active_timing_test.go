package qbmaint

import (
	"bytes"
	"fmt"
	"testing"
)

func TestActiveTimingScan(t *testing.T) {
	for _, tc := range []struct {
		rate, first int
		digest      string
	}{
		{370000, 2, "a575b1a1914e2fdafbb147ec21097d281f7453d681fc314c93db0ac9169fad2c"},
		{373000, 3, "b1a1c747b45ad228af9c0c2f1a1ad36e018d738e2cf4171ce525774cbebce695"},
		{375000, 4, "b6ffc0851677613165be31b00c9bd2fd2a6a986f7e9f6afbcecd27c779970f41"},
		{380000, 4, "821d88f60b8843742119a228fd4c857c4eb9d709b763d77bb747ee3404c8aa81"},
	} {
		d := readObservations(t, fmt.Sprintf("timing_%d", tc.rate), tc.digest)["310"]
		for i, r := range []int{4052, 4115, 4150, 4151} {
			seconds := float32(2.96)
			if i+1 >= tc.first {
				seconds = 3.02
			}
			if [4]byte(d.After["YTDATA.DAT"][(r-1)*RecordSize+89:]) != portSingleBytes(seconds/60) {
				t.Fatal(tc.rate, r)
			}
		}
		rates := []int{tc.rate}
		if tc.rate == 375000 {
			rates = append(rates, 374500)
		}
		for _, rate := range rates {
			key := fmt.Sprint(rate)
			t.Run(key, func(t *testing.T) {
				row, err := ReplayCivilMaintenance(d.Before, 3, rate)
				if err != nil {
					t.Fatal(err)
				}
				for name, b := range d.After {
					exactActive(t, name, row.Files[name], b)
				}
				verifyCivil(t, d, row)
				checkPopulationFile(t, d, key, 3, rate, "timing", "1a167aa735af9c3ff16538bd92daf461387b0eab27883f6c13e94e403318d523")
				if days, err := ReplayCivilChain(d.Before, 3, rate+1); err == nil || days != nil {
					t.Fatal("unmeasured continuation")
				}
				for _, pair := range [][2]int{{3, rate + 1}, {4, rate}} {
					if out, err := ReplayCivilMaintenance(d.Before, pair[0], pair[1]); err == nil || out.Files != nil {
						t.Fatal("unmeasured clock", pair)
					}
				}
			})
		}
	}
}

// These are unmodified DOS observations, outside the replay's first-minute gate.
func TestActiveTimingMidnightEvidence(t *testing.T) {
	cases := readObservations(t, "timing_midnight", "cfcc33141f9a2abe350179b99f0012fd0329058922bcb2cc557b3add9426c97d")
	for _, tc := range []struct {
		rate, score string
		marker      int
	}{
		{"100000", "11-06-2026 24:00:00", 310},
		{"80000", "11-07-2026 00:00:00", 311},
		{"50000", "11-07-2026 00:00:01", 311},
	} {
		d := cases[tc.rate]
		w := d.After["YTDATA.DAT"]
		if len(d.After) != 6 || len(w) != WorldRecords*RecordSize || [4]byte(w[81:]) != encode(tc.marker) ||
			!bytes.HasPrefix(d.After["YTNEWS.DAT"], []byte("23:59:59 11-06-2026: Maintenance Program Ran")) ||
			!bytes.Contains(d.After["YTSCORE.ASC"], []byte("Last updated at: "+tc.score+"\r\n")) {
			t.Fatal(tc.rate)
		}
		for _, r := range []int{4052, 4115, 4150, 4151} {
			rec := w[(r-1)*RecordSize:]
			if [4]byte(rec[41:]) != encode(310) || portSingleValue([4]byte(rec[89:])) < 1439 {
				t.Fatal(tc.rate, r)
			}
		}
	}
}

func TestActiveTimingChain(t *testing.T) {
	checkCivilChain(t, "timing_next", "778b5698e8a0f4926c167c445323f664ef59bbe61a901c0fa887f57d62775d96", "29630d71f3384b8546f9b72dc861c681c9bd4813fe046333842a061bf3be2e86", map[string]string{
		"370000": "163e54c9b3781472cf6e1617c841028818cd5acdcbeb57608c900cc596f64284",
		"373000": "ed40dc9da05e3923bd18ad8d6f96efe369d341d219e12d5a42a66db0ce889f94",
		"374500": "8ee0230f83524a53f1f586b05889da2a25450f57bc5a13b71bdfc6ec6a26c900",
		"375000": "8ee0230f83524a53f1f586b05889da2a25450f57bc5a13b71bdfc6ec6a26c900",
		"380000": "22ba86f1baa179d0d7241a3b5704eb65ee427cfdcf58aba28f68611091424d2a",
	})
}
