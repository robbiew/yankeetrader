package qbmaint

import (
	"crypto/sha256"
	"fmt"
)

// These November controls have no deletion, expiry or new mail after
// compression. A present empty file differs from a missing input.
type radioPlan struct {
	records int
	keep    [8]bool
	mail    []byte
}

func planRadio(b []byte) (*radioPlan, error) {
	if b == nil || !radioControls[fmt.Sprintf("%x", sha256.Sum256(b))] {
		return nil, fmt.Errorf("unqualified radio input")
	}
	p := &radioPlan{records: len(b) / 86}
	for i := 0; i < p.records; i++ {
		p.keep[i] = b[i*86+3] != 0
	}
	p.mail = compressRadio(b)
	return p, nil
}

// Previously read records have a zero MBF exponent. Retained records
// are rewritten in order without the trailing word.
func compressRadio(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for len(b) > 0 {
		if b[3] != 0 {
			out = append(out, b[:84]...)
			out = append(out, 0, 0)
		}
		b = b[86:]
	}
	return out
}

// Each source record has a seek/read pair. Only retained messages
// execute their seek/write pair. Index the expanded calls before dropping writes.
func (p *radioPlan) skip(i int) bool {
	if p == nil || i < 351 || i > 350+4*max(2, p.records) {
		return false
	}
	row := (i - 351) / 4
	return row >= p.records || ((i-351)%4 >= 2 && !p.keep[row])
}

// Foreground paths from normalized DOS instruction counts. The first
// retained message incurs setup even when the first input was skipped.
func (p *radioPlan) path(i int, cost int64, refunds []int64) (int64, []int64) {
	if p.records > 2 && i >= 352 && i <= 350+4*p.records && (i-352)%4 == 0 {
		// A discarded read advances the input ordinal like a write but
		// avoids both output calls. The kept read converts the number
		// already written, even across runs of discarded records.
		row := (i - 352) / 4
		if !p.keep[row] {
			if row == 0 {
				return 518, nil
			}
			return 306 + messageDelta(i+2, p.records-2), nil
		}
		if row == 0 {
			return cost, refunds
		}
		written := 0
		for _, kept := range p.keep[:row] {
			if kept {
				written++
			}
		}
		if written == 0 {
			return 1354, []int64{252, 502, 752, 920}
		}
		return 982 + messageDelta(356+4*(written-1), p.records-2), refunds
	}
	switch i {
	case 349:
		if p.records == 0 {
			return 73, nil
		}
		if p.records == 1 {
			return 108, nil
		}
	case 350:
		if p.records == 0 {
			return 435, nil
		}
		if p.records == 1 {
			return 775, nil
		}
	case 352:
		if !p.keep[0] {
			if p.records == 1 {
				return 385, nil
			}
			return 519, nil
		}
	case 354:
		if p.records == 1 {
			return 297, nil
		}
	case 356:
		if !p.keep[1] {
			return 306, nil
		}
		if !p.keep[0] {
			return 1354, []int64{252, 502, 752, 920}
		}
	}
	return cost, refunds
}

// The masks are in input order. The full file hash also pins addresses,
// contents, and flag encodings. Do not infer other rate/mount combinations.
func (p *radioPlan) allowed(rate int64, length int) bool {
	if p.records <= 2 {
		return rate == 14750 && length == 60
	}
	var pattern []byte
	for _, keep := range p.keep[:p.records] {
		if keep {
			pattern = append(pattern, '1')
		} else {
			pattern = append(pattern, '0')
		}
	}
	normal := rate == 14750 && length == 60
	edge := rate == 6500 && (length == 55 || length == 56)
	switch string(pattern) {
	case "10101", "01010", "01100101":
		return normal || edge
	case "00000", "10001":
		return normal
	case "11111":
		return edge
	}
	return false
}

var radioControls = map[string]bool{
	"05a57b7324267b8edd2394500308ea15c7a878d5b4a5418b3ee14a0376bc3eba": true, // 10101
	"5442e51646a34714347e907ce983d32e170244370e6132bbd809d6d3afc13112": true, // 01010
	"e0ca84f7fa4694df69af01d632447bd872012c77709f965657fd0b2ec27d0e3f": true, // 10001
	"d742febcbb0f057cf5359e717929015b9d32b7225a57c0171944f18a6ca5df61": true, // 00000
	"c652d95a35b967a207e4ab3562622777ee6775acbb3a7d8d03ad0e089687a527": true, // 01100101
	"2adf6b38d1cf127ed7b9369724d6dd290de29f0ecb523fa0de8fc9e7137b651c": true, // 11111

	"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855": true, // empty
	"38ad8040ababd85724ed8dd66c3bf423144cd1de5293451ce14a88a4d4392d43": true, // one
	"84ca811e15d9032467472c5dc95db468b07ab1e2ad95e6ca1b46072ae5ca9c30": true, // second
	"15371749fe76ec5e7f08749dba7c5a9c6ae042a6d34366b2d68a7a46e0553e51": true, // read
	"04675fae08029ccdcc0d49814721c52a0fcc3f720e362192bda65848371f3286": true, // firstread
	"18699df7bb2d7c795ef3ca7c19865ef643e4bb3b0082f1918037eda0490fa809": true, // lastread
	"ca26d1a9f1fc8332476f3990ffa5c6312fa6ea3a0a67dd4fbb93ff83b7bb487d": true, // bothread
	"8f5b47540d2bb67ee76424d86171e68ed07d1bb92817191690f8db7ac36c2f35": true, // tail
	"888aaea5c94aea03f1317459fa1ac29066f2002bb244a91a7ce9d34924c366a3": true, // two
	"2cba9dd0e42945a712bb83a542f4e7e268a82822f6f4b466a530880aba9a59d7": true, // sender
	"3ca362ebf73997e73f8d461ed3a95528ba32ef619f3b9edabca61f73dd22778b": true, // recipient
	"bdb4d9004410d0355264f5f35ca0dcd4005d582a3272fd713850ef5846ee63fa": true, // swap
	"e36db9ccca6ad9e956f55bf798fdd5aee51b180f943636f1877879863d0cb5c4": true, // negative
	"4008f0b9591851eaeffaa4a3240d365a133c543d2488f1a4327f5e542403bda3": true, // residue
}
