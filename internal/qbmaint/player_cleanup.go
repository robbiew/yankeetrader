package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"
)

// ReplayPlayerCleanup returns just the modeled player block, name directory
// and radio for the retained inactivity controls. It never writes a DOS save.
func ReplayPlayerCleanup(world, names, radio []byte, day int) (players, directory, messages []byte, err error) {
	if len(world) != WorldRecords*RecordSize || len(names) > 128 || len(radio) > 344 || len(radio)%86 != 0 {
		return nil, nil, nil, fmt.Errorf("cleanup input size")
	}
	h := sha256.New()
	for _, b := range [][]byte{world, names, radio} {
		h.Write(b)
	}
	if !cleanupInputs[fmt.Sprintf("%x", h.Sum(nil))] {
		return nil, nil, nil, fmt.Errorf("unqualified cleanup files")
	}
	players, err = ReplayPlayerRecords(world, day)
	if err != nil {
		return nil, nil, nil, err
	}
	var deleted [52]bool
	aliases := map[string]bool{}
	var expired []int
	for r := 2; r <= 51; r++ {
		old := world[(r-1)*RecordSize : r*RecordSize]
		next := players[(r-2)*RecordSize : (r-1)*RecordSize]
		if old[88] == 0 {
			continue
		}
		if next[88] == 0 {
			deleted[r] = true
			aliases[strings.TrimSpace(string(old[:41]))] = true
		}
		if cloakExpired(old, next) {
			expired = append(expired, r)
		}
	}
	for _, line := range bytes.Split(names, []byte("\r\n")) {
		if bytes.Equal(line, []byte{26}) {
			directory = append(directory, 26)
			continue
		}
		fields := bytes.Split(line, []byte(","))
		if len(fields) < 3 {
			return nil, nil, nil, fmt.Errorf("invalid name record")
		}
		if !aliases[string(fields[2])] {
			directory = append(directory, line...)
			directory = append(directory, '\r', '\n')
		}
	}
	// Discard previously read rows first. Deletion marks surviving rows read,
	// leaving their physical removal to the next compression pass.
	messages, err = cleanupRadio(radio, deleted)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, id := range expired {
		date := time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC)
		messages = appendExpiry(messages, id, date.Format("01-02-2006"), "00:00:00")
	}
	return players, directory, messages, nil
}

func cloakExpired(old, next []byte) bool {
	return old[88] != 0 && next[88] != 0 && old[128] != 0 && next[128] == 0
}

func appendExpiry(mail []byte, id int, date, clock string) []byte {
	var row [86]byte
	for i, n := range []int{1, id, -2} {
		raw := encode(n)
		copy(row[4*i:], raw[:])
	}
	body := fmt.Sprintf("Your cloaking energy ran out at %s on %s!", clock, date)
	copy(row[12:84], fmt.Sprintf("%-72s", body))
	return append(mail, row[:]...)
}

// Startup removes old read rows before deletion marks messages in either
// direction. Marked records retain their addresses and body until next startup.
func cleanupRadio(radio []byte, deleted [52]bool) ([]byte, error) {
	if len(radio)%86 != 0 {
		return nil, fmt.Errorf("partial active mail")
	}
	out := compressRadio(radio)
	for mail := out; len(mail) > 0; mail = mail[86:] {
		for _, off := range []int{4, 8} {
			id, ok := integer(activeRaw(mail, off))
			if !ok {
				return nil, fmt.Errorf("invalid radio participant")
			}
			if id >= 2 && id < len(deleted) && deleted[id] {
				clear(mail[:4])
			}
		}
	}
	return out, nil
}

// SHA-256 of each original world, directory and radio concatenated in that order.
var cleanupInputs = map[string]bool{
	"e446f7b449c86647e01b4cf1cae559618a567478fe43745e068a2b63b69f4f16": true,
	"cfa4db6b65e946efaf526a217ee2ec6028852ec3287fe20c7b1540aa11203ecf": true,
	"895b65e21733a0fbcfb46b7dc2f3a61c5f2886e50fa7d9e23f3c69d61103ccc1": true,
	"c0dcb552f4980c9b9fe8b165e05c3889a9f5352562a889ae36acf72f2da6365d": true,
	"dcc09f20f30cfe273b5bbb746375d9b264ff226a4421c6e88369e319b4a3592d": true,
	"80d3da34c879e5fc9b86650e625dc09aa95a79b672e8c375ef1214566f0e400f": true,
	"bd20233d13bf7c00a1667b3d259245bc6cc9f0f7308450eb8f2821ed9cf14645": true,
	"7f0978851d6ee573e4a2f3520607402de8030a0c7debf71cfedeced5968438d8": true,
	"80f45c857e4f2b10a25d2a7b2d748113ded0eff51ca788c88ba777ec5f9fc525": true,
	"8cdaa47cae584bbd4eac4b3911ab73e5f1b00faef22cb7f26f51f4eefc621bef": true,
	"c244f425cc16d6bb69c8fd78a9a67edc6046b4229a2c28511c633c1fcab1d6bb": true,
	"36e9b265fdd4cbc3aa6be62c35d8e7101da0a252e93f546dc4da1adc1ebc1905": true,
	"6d526f7a8138a253796e9335abf336522a3724e25ab4c61958f4014f3f7e199c": true,
	"67dd1bab86390d9713f48cb35bb18b33e0fa1f9833b2edaa508553346eb420c4": true,
	"6486e1e2582536fc08e3e955d0cadd041dba95cfa102875810be34619ecb5ba1": true,
	"0126f5644a6133d010f9a0171d161ccce698eb36d870a04a6907968541db2931": true,
	"a971c0e31e7cf73bedaa9b2ea33790da0abda36bb0aaeec81ba281deb18e6ff1": true,
	"c64e4ff5d0103565ab9cbe0834d71e946b2b0486599c8b2d5e812efd533393c4": true,
	"659e91cb0aa6dd06b14b4f367c40576e3a1bda2d2bfc5fc4a87d1d4857b56dfc": true,
	"3554a0e7831d3c217ea0fd05c7bc502a5788f2646a06ea76fc23ed9849036527": true,
	"a74abbea49bac207895ac98720e193c0d03c532e11482d3b73b81b1ae079c2da": true,
	"b61c2528ed087dde15fb327c68ce49f3c94318e2bb494d9f4df8ced02a5b0185": true,
	"e1e2c016091504a65b9883bf783afb591b77f1d31416f3d9664446faaf730737": true,
	"6cffe0d4185c2f73f14e55d5a5d26720b439c21daf4550eb8379eb6697cb0c47": true,
}
