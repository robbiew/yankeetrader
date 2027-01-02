package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/bits"
)

const basePortHash = "3cf6e02342b1ac58786581fbcd3cdc4a9d37484b0cf83cae72c8762264b2fbbe"

// The before files select a startup path. No handler observations from
// the changed world are inputs. Keep combinations outside the DOS matrix out.
func predictNovemberFiles(files map[string][]byte, calls []guestWork, profile clockProfile) (guestReplay, error) {
	return predictMessageLaunch(14750, files, calls, profile)
}

func predictMessageLaunch(rate int64, files map[string][]byte, calls []guestWork, profile clockProfile) (guestReplay, error) {
	return predictMountedMessages(rate, 60, files, calls, profile)
}

func predictMountedMessages(rate int64, length int, files map[string][]byte, calls []guestWork, profile clockProfile) (guestReplay, error) {
	hash := func(name string) string { return fmt.Sprintf("%x", sha256.Sum256(files[name])) }
	if len(files) != 6 || hash("YTDATA.DAT") != "959308c9847278dec9542dbb9003d25598ef19c9f2e6a10e295966f9a57c0115" ||
		hash("YTSCORE.ASC") != "d981f11b4ffac594363de672c0bfcfda82748920306e5eac4cd0c3d1b701d250" ||
		hash("YTYNEWS.DAT") != "0efb64271603b1f88afc924f8b7b03bddec689bb4e6e8f967c624cd2f4696c1c" {
		return guestReplay{}, fmt.Errorf("unknown startup world")
	}
	const names = "af3183fabb75a3c5ae25b71abf89bd6c7e19a7470e8363214fe9b9b88923d08f"
	const news = "f96adacb90e8d4e4c98358e9f182f0ed6134907f0aa05da04288a061a3ffa713"
	a, b := hash("YTNAME.DAT"), hash("YTNEWS.DAT")
	profile.radio = nil
	messages := files["YTRMSG.DAT"]
	if plan, err := planRadio(messages); err == nil && plan.allowed(rate, length) && a == names && b == news {
		profile.radio = plan
		profile.addedMessages = max(0, plan.records-2)
		profile.ports = files["YTDATA.DAT"][PortStart : PortStart+PortCount*RecordSize]
		return predictNovemberGuest(rate, length, calls, profile)
	}
	if length != 60 {
		return guestReplay{}, fmt.Errorf("unqualified mount")
	}
	added, err := messageCount(messages)
	kind := "original"
	if err != nil {
		kind = messageText(messages)
		if kind == "" {
			return guestReplay{}, err
		}
		added = len(messages)/86 - 2
	}
	if !messageLaunchAllowed(rate, added+2, kind) {
		return guestReplay{}, fmt.Errorf("unqualified message launch")
	}
	const longerName = "52c528c9167a8e76a79374965c7c56befcedcc334d74e4539c2575af14c5ed39"
	const longerNews = "de8e690fb57018ed3d0b526781da92abe132174183bf3ae9b8c15666878c38bf"
	switch {
	case a == names && b == news:
	case rate == 14750 && kind == "original" && added == 0 && a == names && b == longerNews:
	case rate == 14750 && kind == "original" && added == 0 && a == longerName && b == news:
	default:
		return guestReplay{}, fmt.Errorf("unknown startup text")
	}
	profile.ports = files["YTDATA.DAT"][PortStart : PortStart+PortCount*RecordSize]
	profile.addedMessages = added
	profile.messageKind = kind
	return predictNovemberGuest(rate, 60, calls, profile)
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

// Only the observed fixed-width fills qualify. Keep both record
// metadata and the trailing word intact, including on copied records.
func messageText(b []byte) string {
	if len(b) != 2*86 && len(b) != 5*86 && len(b) != 8*86 {
		return ""
	}
	kind := "full"
	if b[12] == ' ' {
		kind = "blank"
	}
	for i := 0; i < len(b); i += 86 {
		fill := byte('A' + i/86)
		if kind == "blank" {
			fill = ' '
		}
		if string(b[i:i+12]) != "\x00\x00\x00\x81\x00\x00\x00\x82\x00\x00\x80\x81" ||
			b[i+84] != 0 || b[i+85] != 0 || !bytes.Equal(b[i+12:i+84], bytes.Repeat([]byte{fill}, 72)) {
			return ""
		}
	}
	return kind
}

func messageLaunchAllowed(rate int64, count int, kind string) bool {
	switch rate {
	case 14750:
		return kind == "original" && count >= 2 && count <= 8 || (kind == "full" || kind == "blank") && (count == 2 || count == 5 || count == 8)
	case 7000:
		return count == 3 && kind == "original"
	case 6750:
		return count == 8 && kind == "full"
	case 6500:
		return count == 5 && kind == "full"
	case 6250:
		return count == 8 && kind == "blank"
	case 6000:
		return count == 5 && kind == "blank" || count == 2 && kind == "original"
	}
	return false
}

// Message ordinal conversion uses a three-dispatch shift per remaining
// mantissa bit at 92121. Adding one aligns the current ordinal at 9b5f6
// and a carry takes four more dispatches at 9b60e.
func messageOrdinal(current int, last bool) int64 {
	width, next := bits.Len(uint(current)), bits.Len(uint(current+1))
	alignment := int64(0)
	if current > 1 {
		alignment = 6 + 3*int64(width-1)
	}
	if width != next {
		alignment += 4
	}
	if !last {
		alignment += 3 * int64(24-next)
	}
	return alignment
}

// Charge the count-dependent intervals relative to the original
// two-record instruction profile, reusing the second quartet.
func messageDelta(i, added int) int64 {
	count := added + 2
	if added == 0 || i < 349 || i > 350+4*count {
		return 0
	}
	switch i {
	case 349:
		// File-size conversion drops the 13-dispatch byte shortcut at
		// 256 bytes and normalizes one bit per seven instructions.
		return 7*int64(16-bits.Len(uint(86*count))) - 13
	case 350:
		return messageQuotient(count)
	case 354:
		return -1 // the next ordinal is no longer the last
	}
	if i >= 358 {
		current := (i - 350) / 4
		switch (i - 350) % 4 {
		case 0:
			if current == count {
				return 266 + messageOrdinal(current, true) - 275
			}
			return 333 + messageOrdinal(current, false) + boolCycle(current+1 == count) - 275
		case 2:
			// The read has 833 other dispatches and 79 net string cycles.
			return 833 + 79 + messageOrdinal(current, false) - 982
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

// The quotient shifts once more at 9b164 when the normalized
// file length is smaller than the normalized record size.
func messageQuotient(count int) int64 {
	if count*86 < 86<<(bits.Len(uint(count*86))-bits.Len(86)) {
		return 4
	}
	return 0
}
