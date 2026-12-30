package qbmaint

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"testing"
)

func TestNovemberRetentionDOS(t *testing.T) {
	runs := loadCallbacks(t, "retention", 21, "48606283e4062a29db38dd9e875ab7a99f7a762e51e2472e53fe9aa91bab3c1b")
	base := readObservations(t, "rollover", "54652533592512e7fa381fe3df3f9c3298d1b8ef8de35403853686cb875af264")["14000"].Before
	p, calls := forecastInputs(t, clockControls(t))
	_, p.ports = ordinaryBase(t)
	for key, r := range runs {
		t.Run(key, func(t *testing.T) {
			var n int64
			var l int
			if _, err := fmt.Sscanf(key, "%d-%d-", &n, &l); err != nil {
				t.Fatal(err)
			}
			b, err := novemberBoot(n, l)
			if err != nil {
				t.Fatal(err)
			}
			for i, v := range map[int]int64{0: b.shell, 6: b.mount, 8: b.exit, 9: b.date, 13: b.exec, 14: b.loader, 23: b.read, 25: b.seek, 102: b.copyStart, 120: b.video, 122: b.timer} {
				if r.Positions[i] != v {
					t.Errorf("boot %d got %d want %d", i, v, r.Positions[i])
				}
			}
			mail, err := hex.DecodeString(r.InputMail)
			if err != nil {
				t.Fatal(err)
			}
			var got guestReplay
			var plan *radioPlan
			if l == 60 {
				files := maps.Clone(base)
				files["YTRMSG.DAT"] = mail
				plan, err = planRadio(mail)
				if err != nil {
					t.Fatal(err)
				}
				got, err = predictMessageLaunch(n, files, calls, p)
				if hex.EncodeToString(mail) != r.InputMail || hex.EncodeToString(got.mail) != r.Mail {
					t.Fatal("radio bytes", err)
				}
			} else {
				if !bytes.Equal(mail, base["YTRMSG.DAT"]) {
					t.Fatal("wrong mount input")
				}
				got, err = predictNovemberGuest(n, l, calls, p)
			}
			if err != nil {
				t.Fatal(err)
			}
			out := compressRadio(mail)
			if fmt.Sprintf("%x", sha256.Sum256(out)) != r.Files["YTRMSG.DAT"] || len(r.Files) != 6 {
				t.Fatal("radio digest")
			}
			removed := 8 - 2*(len(mail)/86+len(out)/86)
			if !slices.Equal(got.positions, r.Positions[firstTimerCall:]) || len(r.Work) != 10-removed || len(r.Sites) != PortCount {
				t.Fatal("launch mismatch")
			}
			j := 0
			for i := 349; i <= 358; i++ {
				if plan.skip(i) {
					continue
				}
				cost := setupLoop(i).Core
				if cost == 0 {
					cost = p.setup[i].cost()
				}
				refunds := setupRefunds(i)
				if plan != nil {
					cost, refunds = plan.path(i, cost, refunds)
				}
				fn := got.costs[349+j-firstTimerCall].Function
				want := append([]int64{fn, cost}, refunds...)
				if !slices.Equal(want, r.Work[j]) {
					t.Errorf("call %d got %v want %v", i, want, r.Work[j])
				}
				if len(r.Footprints) > 0 {
					path := r.Footprints[349+j]
					if path.Function != fn || path.cost() != cost {
						t.Errorf("decoder path %d", i)
					}
				}
				j++
			}
			for i, h := range modelNovemberHeap(len(out)/86 - 2) {
				want := []int64{int64(h.date), int64(h.timer), int64(h.seek)}
				if i == PortCount-1 {
					want = want[:2]
				}
				if !slices.Equal(want, r.Sites[i]) {
					t.Fatalf("heap %d got %v want %v", i, want, r.Sites[i])
				}
			}
			checkShiftedPorts(t, key, base["YTDATA.DAT"], n, got.positions, r.Ports, r.Last, removed)
		})
	}
	for _, l := range []int{37, 54, 57, 66} {
		if _, err := predictNovemberGuest(6500, l, calls, p); err == nil {
			t.Fatal("unobserved mount", l)
		}
	}
	files := maps.Clone(base)
	files["YTRMSG.DAT"] = []byte{}
	if _, err := predictMessageLaunch(6500, files, calls, p); err == nil {
		t.Fatal("unobserved rate")
	}
	files["YTNAME.DAT"] = []byte("AAAAAAAAAAAA,Dummy,Dummy,Dummy\r\n\x1a")
	if _, err := predictNovemberFiles(files, calls, p); err == nil {
		t.Fatal("mixed inputs")
	}
	bad := bytes.Clone(base["YTRMSG.DAT"][:86])
	bad[12] ^= 1
	if _, err := planRadio(bad); err == nil {
		t.Fatal("unobserved body")
	}
}
