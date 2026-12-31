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
			before, rows := checkDeletionDays(t, data, 310, []int{45, 51})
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
		calls        []int
	}{
		{"short", "9e38da8559917c98c05b44c39e7e23e89fb48d402ac5f40817544c1ca85982be", 310, []int{45, 51}},
		{"long", "dfac36dfdfe48421d7c106681a5235653b42d1966476ed0365abc7445e98915b", 310, []int{45, 51}},
		{"pair", "c496dfdcc2093878f66b8b43f5d0316aecc46528d0413587907b0e88f9f744d9", 309, []int{47, 46}},
		{"jackpot", "7ad094a6e872e2eff1ba7bb071f11ff39845287d4551b2448dae68795fe2ac9f", 309, []int{46, 63}},
		{"lottery", "ed048bf1a5c09e635fba65e203559d29ba034b2b3e3634354323719a56803a0d", 298, []int{62, 59}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := readObservations(t, "events_"+tc.name, tc.digest)
			if tc.start == 310 {
				digest := "7be02bb86fce6f3f2ee92b7b562c49f4b97ec66559569a7472b0ae143b1eceee"
				if tc.name == "long" {
					digest = "6ec288368bde1cfa6de3675cfbf08d52029b226384c99843d49486bccc080e5f"
				}
				data["312"] = readObservations(t, "purge_"+tc.name, digest)["312"]
				tc.calls = append(tc.calls, 58)
			}
			before, rows := checkDeletionDays(t, data, tc.start, tc.calls)
			first, second := rows[0].Files, rows[1].Files
			mail := first["YTRMSG.DAT"]
			next := second["YTRMSG.DAT"]
			switch tc.name {
			case "short", "long":
				exactActive(t, "only D survives purge", rows[2].Files["YTRMSG.DAT"], before["YTRMSG.DAT"][3*86:4*86])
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

func checkDeletionDays(t *testing.T, data map[string]observation, start int, calls []int) (map[string][]byte, []ActiveDay) {
	t.Helper()
	before := data[fmt.Sprint(start)].Before
	fingerprint, err := activeFingerprint(before)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := ReplayDeletionChain(before)
	if err != nil || len(rows) != len(calls) {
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
		if i > 0 && !maps.EqualFunc(rows[i-1].Files, d.Before, bytes.Equal) {
			t.Fatal("discontinuous DOS control")
		}
		for name, want := range d.After {
			exactActive(t, fmt.Sprint(day, name), row.Files[name], want)
		}
		verifyHelpers(t, d, row)
		if i > 0 {
			exactActive(t, "news rollover", row.Files["YTYNEWS.DAT"], rows[i-1].Files["YTNEWS.DAT"])
		}
		if len(row.Seeds) != calls[i] {
			t.Fatal(day, "helper count", len(row.Seeds))
		}
	}

	return before, rows
}

func TestDeletionAwardDOS(t *testing.T) {
	data := readObservations(t, "award_309", "7042b1b78bcc782899f9a141e7e76cb58daf888f54ca5b19c75dfd9ac5d9cc8a")
	data["310"] = readObservations(t, "award_310", "401785ba76e30ae163a1f05780a0240e2b0040bf2b6958b200a335dec310b861")["310"]
	before, rows := checkDeletionDays(t, data, 309, []int{338, 56})
	first, next := rows[0].Files, rows[1].Files
	news := first["YTNEWS.DAT"]
	for _, line := range []string{"S  deleted from game", "Player Killed", "T  won a PLANET"} {
		_, rest, ok := bytes.Cut(news, []byte(line))
		if !ok {
			t.Fatalf("missing or out of order: %s", line)
		}
		news = rest
	}
	mail := first["YTRMSG.DAT"]
	if len(mail) != 13*86 || len(next["YTRMSG.DAT"]) != 10*86 {
		t.Fatal("combined mail count")
	}
	for i := 4; i < 12; i++ {
		if activeRaw(mail[86*i:], 4) != encode(2) {
			t.Fatalf("combat recipient at %d", i)
		}
	}
	if activeRaw(mail[12*86:], 4) != encode(44) || !bytes.Contains(mail[12*86:], []byte("sector 1957!")) {
		t.Fatal("award notice")
	}
	exactActive(t, "retained D", next["YTRMSG.DAT"][:86], before["YTRMSG.DAT"][3*86:4*86])
	exactActive(t, "ordered combat and award notices", next["YTRMSG.DAT"][86:], mail[4*86:])
	for _, row := range rows {
		world := row.Files["YTDATA.DAT"]
		if activeRaw(world[(50+1957)*RecordSize:], 93) != encode(19) || activeRaw(world[4069*RecordSize:], 73) != encode(44) {
			t.Fatal("award link and owner", row.Day)
		}
	}
}
