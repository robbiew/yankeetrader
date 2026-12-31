package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"testing"
)

func TestDeletionChainDOS(t *testing.T) {
	prior := loadCallbacks(t, "mixed_radio", 14, "d6eaa6378abbd9239b4e95f55ba4caf554dacc9b93decb99c17809de4da8cf40")["deletion"]
	for _, tc := range []struct {
		name, digest string
		residue      byte
	}{
		{"base", "f027e5088b45ba625982d4a453895ffad6e8f0a2f6723adf2140dc963704bc3d", 0},
		{"short", "e317b3225a6a7587ac1c554cd3ce78dcf2e15fa42a6742c738af2b42ff5b8f08", 0xcc},
		{"long", "e9664967bc1ec22d5dc32afec8f07f76934286acab2ca9dbd79352f8d9c1f620", 0x60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := readObservations(t, "deletion_"+tc.name, tc.digest)
			before, rows := checkDeletionDays(t, data, 310, [2]int{45, 51})
			first, second := rows[0].Files, rows[1].Files

			mail := first["YTRMSG.DAT"]
			if tc.residue == 0 {
				for name, b := range first {
					if fmt.Sprintf("%x", sha256.Sum256(b)) != prior.Files[name] {
						t.Fatal("changed original deletion observation", name)
					}
				}
				if hex.EncodeToString(second["YTRMSG.DAT"]) != prior.Following {
					t.Fatal("changed following-day radio")
				}
				if len(mail) != 4*86 || len(second["YTRMSG.DAT"]) != 86 {
					t.Fatal("baseline mail")
				}
			} else {
				if len(mail) != 5*86 || len(second["YTRMSG.DAT"]) != 2*86 {
					t.Fatal("expiry mail")
				}
				for _, files := range []map[string][]byte{first, second} {
					exactActive(t, "expired cloak", files["YTDATA.DAT"][399:403], []byte{0, 0, tc.residue, 0})
				}
				if !bytes.Contains(first["YTNEWS.DAT"], []byte(" *** Q  deleted from game\r\n *** Cloaking Device Energy Expired for R !\r\n")) {
					t.Fatal("player report order")
				}
				if !bytes.HasPrefix(mail[4*86+12:], []byte("Your cloaking energy ran out at 00:00:02 on 11-06-2026!")) {
					t.Fatal("expiry time")
				}
			}
			exactActive(t, "retained D", second["YTRMSG.DAT"][:86], before["YTRMSG.DAT"][3*86:4*86])
			exactActive(t, "new mail carryover", second["YTRMSG.DAT"][86:], mail[4*86:])
			for name, b := range before {
				bad := maps.Clone(before)
				bad[name] = bytes.Clone(b)
				bad[name][0] ^= 1
				if got, err := ReplayDeletionChain(bad); err == nil || got != nil {
					t.Fatal("accepted changed", name)
				}
			}
		})
	}
}

func TestDeletionEventsDOS(t *testing.T) {
	for _, tc := range []struct {
		name, digest string
		start        int
		calls        [2]int
	}{
		{"short", "9e38da8559917c98c05b44c39e7e23e89fb48d402ac5f40817544c1ca85982be", 310, [2]int{45, 51}},
		{"long", "dfac36dfdfe48421d7c106681a5235653b42d1966476ed0365abc7445e98915b", 310, [2]int{45, 51}},
		{"pair", "c496dfdcc2093878f66b8b43f5d0316aecc46528d0413587907b0e88f9f744d9", 309, [2]int{47, 46}},
		{"jackpot", "7ad094a6e872e2eff1ba7bb071f11ff39845287d4551b2448dae68795fe2ac9f", 309, [2]int{46, 63}},
		{"lottery", "ed048bf1a5c09e635fba65e203559d29ba034b2b3e3634354323719a56803a0d", 298, [2]int{62, 59}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := readObservations(t, "events_"+tc.name, tc.digest)
			before, rows := checkDeletionDays(t, data, tc.start, tc.calls)
			first, second := rows[0].Files, rows[1].Files

			mail := first["YTRMSG.DAT"]

			next := second["YTRMSG.DAT"]
			switch tc.name {
			case "short", "long":
				if len(mail) != 5*86 || len(next) != len(mail) || !bytes.Contains(mail[4*86:], []byte("Your cloaking energy ran out")) || bytes.Contains(first["YTNEWS.DAT"], []byte("Q  deleted")) || !bytes.Contains(second["YTNEWS.DAT"], []byte("Q  deleted")) {
					t.Fatal("expiry must precede deletion")
				}
				residue := byte(0xcc)
				if tc.name == "long" {
					residue = 0
				}
				exactActive(t, "Q cloak", first["YTDATA.DAT"][262:266], []byte{0, 0, residue, 0})
				for i, flag := range []byte{0, 0, 129, 0, 0} {
					if mail[i*86+3] != 129 || next[i*86+3] != flag {
						t.Fatal("mail flag", i)
					}
					exactActive(t, "mail body", next[i*86+4:(i+1)*86], mail[i*86+4:(i+1)*86])
				}
			case "pair", "jackpot":
				generated := 2
				if tc.name == "jackpot" {
					generated = 17
				}
				if len(mail) != (4+generated)*86 || len(next) != (1+generated)*86 || !bytes.Contains(first["YTNEWS.DAT"], []byte("S  deleted")) {
					t.Fatal("combat mail count or deletion")
				}
				exactActive(t, "surviving D", next[:86], before["YTRMSG.DAT"][3*86:4*86])
				exactActive(t, "combat mail", next[86:], mail[4*86:])
			case "lottery":
				if len(mail) != 86 || !bytes.Contains(mail, []byte("SUPER-LOTTERY! Look in sector 1817!")) || !bytes.Contains(first["YTNEWS.DAT"], []byte("P51  deleted")) {
					t.Fatal("award or deletion", string(first["YTNEWS.DAT"]))
				}
				exactActive(t, "award carryover", next, mail)
			}
			bad := maps.Clone(before)
			bad["YTRMSG.DAT"] = append(bytes.Clone(before["YTRMSG.DAT"]), 0)
			if got, err := ReplayDeletionChain(bad); err == nil || got != nil {
				t.Fatal("accepted changed mail")
			}
		})
	}
}

func checkDeletionDays(t *testing.T, data map[string]observation, start int, calls [2]int) (map[string][]byte, []ActiveDay) {
	t.Helper()
	before := data[fmt.Sprint(start)].Before
	fingerprint, err := activeFingerprint(before)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ReplayDeletionChain(before)
	if err != nil || len(rows) != 2 {
		t.Fatal(err, len(rows))
	}
	if got, err := activeFingerprint(before); err != nil || got != fingerprint {
		t.Fatal("input changed")
	}
	for i, row := range rows {
		day := start + i
		d := data[fmt.Sprint(day)]
		if row.Day != day || len(row.Files) != 6 || len(d.After) != 6 {
			t.Fatal("incomplete replay", day)
		}
		if i == 1 && !maps.EqualFunc(rows[0].Files, d.Before, bytes.Equal) {
			t.Fatal("discontinuous DOS control")
		}
		for name, want := range d.After {
			exactActive(t, fmt.Sprint(day, name), row.Files[name], want)
		}
		verifyHelpers(t, d, row)
		if len(row.Seeds) != calls[i] {
			t.Fatal(day, "helper count", len(row.Seeds))
		}
	}

	exactActive(t, "news rollover", rows[1].Files["YTYNEWS.DAT"], rows[0].Files["YTNEWS.DAT"])
	return before, rows
}
