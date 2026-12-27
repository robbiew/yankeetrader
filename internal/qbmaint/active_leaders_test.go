package qbmaint

import (
	"encoding/binary"
	"testing"

	"github.com/robbiew/yankeetrader/internal/qbrng"
)

func leaderFixture(t *testing.T, key string) observation {
	t.Helper()
	hashes := map[string]string{
		"tie2":       "de088ed9437997f5035d8a73270461b2200c30b7af023bf36163b2d2840514a4",
		"swap2":      "0e511529afd7817a4d9cd97634d0093764178d005a856bf008dd3d8cc4437a22",
		"same2":      "1e0a46b18b7a128a4df292e966b810854bf928220a83c287ba37b7fe602d010d",
		"q2":         "cf3d00b7307511f84f96db8a6e240201583d2e7d1205ec34842569b2d55d64d1",
		"slot2":      "6e87d668846b76710035a1adc882cb44b018781ec2d6854cb1811025d490ff85",
		"slotTie2":   "4e28ffe5fc09ab234d754cb7e1772099fb68e8ee3040182fa5523b30007c79b5",
		"tieHidden2": "818acca28dfff0a5ee888e268cc549c2a7c77e8847c41180c6602eec049e293c",
		"tieOther2":  "55a758340ca4ddf5367b7995eae6620ad61aa7116b056312f22277691727aa41",
		"high3":      "8c8aaf849b7e6a3bb206e3597c7c9fd4d41453f17af8e180fa0e2e0f606ea4fa",
		"high4":      "5049bfbc82a3acb633c217b40e95c14e48f2c4fb143914be0073cc72dfe83e34",
		"cloak3":     "0bd7f274e5318ee0eda0ca4769a760d4961b9889228b5cfc3744619d373fae88",
		"cloak4":     "e91fb6eacfd9303aeb2004d6e42933dc99355cc7545755491b10cfafd1a3451c",
		"below3":     "00073cabaefa3a9d064b1d44da73b18a1e3e285f13ce803ff9addfa525eb7ca8",
		"below4":     "671643d8931896ee7157cef2cfc4572f9e9cd305647c20bf368fadc4a90695b3",
		"at3":        "b7caacd03c6fadf941cc32ed36e6a0d021c205d42647ba5e7140b1eddbe6f964",
		"at4":        "243ef1e66573dc3f385511a56151ad78f54056059da4d16ce23d02b805d5a9c4",
	}
	return readObservations(t, "leaders_"+key, hashes[key])["310"]
}

func TestActiveLeaders(t *testing.T) {
	for _, tc := range []struct {
		key                                             string
		second, leader, selection, fighterDraws, sector int
	}{
		{"tie2", 2, 2, 1, 42, 2559}, {"swap2", 2, 2, 1, 33, 2321}, {"same2", 2, 2, 1, 33, 2321},
		{"q2", 2, 2, 1, 42, 2559}, {"slot2", 2, 4, 1, 42, 2559}, {"slotTie2", 2, 3, 1, 33, 2321},
		{"tieHidden2", 2, 2, 0, 0, 712}, {"tieOther2", 2, 2, 1, 42, 2559},
		{"high3", 3, 3, 1, 33, 2321}, {"high4", 4, 3, 1, 37, 2321},
		{"cloak3", 3, 3, 0, 0, 1096}, {"cloak4", 4, 3, 1, 37, 2321},
		{"below3", 3, 3, 0, 0, 1096}, {"at3", 3, 3, 1, 33, 2321},
		// At second 4 ordinary combat kills R even when group 20 falls back.
		{"below4", 4, 3, 0, 37, 1981}, {"at4", 4, 3, 1, 37, 2321},
	} {
		t.Run(tc.key, func(t *testing.T) {
			d := leaderFixture(t, tc.key)
			digest, _ := activeFingerprint(d.Before)
			if id, _ := activeLeader(d.Before["YTDATA.DAT"]); id != tc.leader {
				t.Fatalf("leader %d", id)
			}
			row, err := ReplayLeaderPursuitAt(d.Before, tc.second)
			if err != nil {
				t.Fatal(err)
			}
			if after, _ := activeFingerprint(d.Before); after != digest {
				t.Fatal("mutated leader world")
			}
			if len(d.After) != 6 || len(row.Files) != 6 {
				t.Fatal("incomplete output")
			}
			for name, b := range d.After {
				exactActive(t, name, row.Files[name], b)
			}
			verifyCivilPhases(t, d, row)
			stops := readCheckpoint(t, "leaders", tc.key, "5d150eec6a04bf18b8613b9d08fd8a14dd0cfbb9fd11fd416c4829a9ed30a30b")
			stops.check(t, "25a0", row.BeforeTop)
			if tc.selection != 0 {
				rng := qbrng.New(row.BeforeTop)
				rng.Float32()
				stops.check(t, "260e", rng.State())
			}
			if tc.fighterDraws > 0 {
				stops.check(t, "5a25", row.BeforeFighters)
			} else if row.BeforeFighters != 0 {
				t.Fatal("unexpected combat")
			}
			for site, want := range map[string]int{"260e": tc.selection, "5a25": tc.fighterDraws} {
				got := 65535 - int(binary.LittleEndian.Uint16(stops.sample(t, site+"-65535-564")))
				if got != want {
					t.Errorf("%s calls %d want %d", site, got, want)
				}
			}
			if s := portSingleValue(activeRaw(row.Files["YTDATA.DAT"][70*RecordSize:], 105)); s != float64(tc.sector) {
				t.Fatalf("group 20 at %g", s)
			}
			for _, second := range []int{0, 5} {
				if partial, e := ReplayLeaderPursuitAt(d.Before, second); e == nil || partial.Files != nil {
					t.Fatal("unknown launch second")
				}
			}
			if tc.key == "cloak3" || tc.key == "tie2" {
				other := 5 - tc.second
				if partial, e := ReplayLeaderPursuitAt(d.Before, other); e == nil || partial.Files != nil {
					t.Fatal("clock admitted on wrong world")
				}
			}
			d.Before["YTNAME.DAT"][0] ^= 1
			if partial, e := ReplayLeaderPursuitAt(d.Before, tc.second); e == nil || partial.Files != nil {
				t.Fatal("changed side file")
			}
		})
	}
}
