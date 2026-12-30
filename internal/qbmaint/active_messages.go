package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
)

const basePortHash = "3cf6e02342b1ac58786581fbcd3cdc4a9d37484b0cf83cae72c8762264b2fbbe"

// The before files select a startup path. No handler observations from
// the changed world are inputs. Keep combinations outside the DOS matrix out.
func predictNovemberFiles(files map[string][]byte, calls []guestWork, profile clockProfile) (guestReplay, error) {
	hash := func(name string) string { return fmt.Sprintf("%x", sha256.Sum256(files[name])) }
	if len(files) != 6 || hash("YTDATA.DAT") != "959308c9847278dec9542dbb9003d25598ef19c9f2e6a10e295966f9a57c0115" ||
		hash("YTSCORE.ASC") != "d981f11b4ffac594363de672c0bfcfda82748920306e5eac4cd0c3d1b701d250" ||
		hash("YTYNEWS.DAT") != "0efb64271603b1f88afc924f8b7b03bddec689bb4e6e8f967c624cd2f4696c1c" {
		return guestReplay{}, fmt.Errorf("unknown startup world")
	}
	const names = "af3183fabb75a3c5ae25b71abf89bd6c7e19a7470e8363214fe9b9b88923d08f"
	const news = "f96adacb90e8d4e4c98358e9f182f0ed6134907f0aa05da04288a061a3ffa713"
	a, b := hash("YTNAME.DAT"), hash("YTNEWS.DAT")
	added, err := messageCount(files["YTRMSG.DAT"])
	if err != nil {
		return guestReplay{}, err
	}
	const longerName = "52c528c9167a8e76a79374965c7c56befcedcc334d74e4539c2575af14c5ed39"
	const longerNews = "de8e690fb57018ed3d0b526781da92abe132174183bf3ae9b8c15666878c38bf"
	switch {
	case a == names && b == news:
	case added == 0 && a == names && b == longerNews:
	case added == 0 && a == longerName && b == news:
	default:
		return guestReplay{}, fmt.Errorf("unknown startup text")
	}
	profile.ports = files["YTDATA.DAT"][PortStart : PortStart+PortCount*RecordSize]
	profile.addedMessages = added
	return predictNovemberGuest(14750, 60, calls, profile)
}

// Map the inserted calls back to the original 355..358 quartet.
// Later calls keep their original profile indices.
func setupIndex(actual, added int) int {
	if actual <= 358 {
		return actual
	}
	return actual - 4*min(added, (actual-355)/4)
}

func messageCount(b []byte) (int, error) {
	if len(b) < 2*86 || len(b) > 8*86 || len(b)%86 != 0 || fmt.Sprintf("%x", sha256.Sum256(b[:172])) != "b0cfca2a122d33a5e4746c6f28027764e2a3009ec3caa67a4b3a4877881d9312" {
		return 0, fmt.Errorf("invalid message file")
	}
	for i := 172; i < len(b); i += 86 {
		if !bytes.Equal(b[:86], b[i:i+86]) {
			return 0, fmt.Errorf("unexpected message")
		}
	}
	return len(b)/86 - 2, nil
}

// Foreground differences from the two-record paths. The small
// count-dependent differences are calibrated, not general QB rules.
func messageDelta(i, added int) int64 {
	if added == 0 || i < 349 || i > 358+4*added {
		return 0
	}
	count := added + 2
	switch i {
	case 349:
		if count*86 >= 512 {
			return 29
		}
		return 36
	case 350:
		if count == 3 || count == 6 || count == 7 {
			return 4
		}
	case 354:
		return -1
	}
	if i >= 358 {
		// Each quartet ends with a write. Its read is two calls earlier.
		record := (i - 350) / 4
		if (i-350)%4 == 0 {
			if record == count {
				return [...]int64{3: 4, 4: 3, 5: 3, 6: 3, 7: 7, 8: 6}[count]
			}
			return 133 + boolCycle(record == 3 || record == 7) + boolCycle(record+1 == count)
		}
		if (i-350)%4 == 2 {
			return 5 + boolCycle((record+1)&record == 0)
		}
	}
	return 0
}

func boolCycle(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
