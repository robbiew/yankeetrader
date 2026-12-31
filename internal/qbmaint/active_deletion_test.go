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
			before := data["310"].Before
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
				day := 310 + i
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
				if len(row.Seeds) != [...]int{45, 51}[i] {
					t.Fatal(day, "helper count", len(row.Seeds))
				}
			}
			first, second := rows[0].Files, rows[1].Files
			exactActive(t, "news rollover", second["YTYNEWS.DAT"], first["YTNEWS.DAT"])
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
