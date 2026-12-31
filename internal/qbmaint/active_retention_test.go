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
	mixed := loadCallbacks(t, "mixed_radio", 14, "d6eaa6378abbd9239b4e95f55ba4caf554dacc9b93decb99c17809de4da8cf40")
	t.Run("deletion", func(t *testing.T) { checkDeletedMail(t, mixed["deletion"]) })
	delete(mixed, "deletion")
	maps.Copy(runs, mixed)
	maps.Copy(runs, loadCallbacks(t, "radio_forecast", 8, "7d23f1daf525781fe74c8fbeaa993c88fc520ccd493249d3a57128cd583bbfc8"))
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
			if l == 60 || len(mail) > 172 {
				files := maps.Clone(base)
				files["YTRMSG.DAT"] = mail
				plan, err = planRadio(mail)
				if err != nil {
					t.Fatal(err)
				}
				got, err = predictMountedMessages(n, l, files, calls, p)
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
				for j, v := range got.positions[:min(len(got.positions), len(r.Positions)-firstTimerCall)] {
					if v != r.Positions[firstTimerCall+j] {
						t.Fatalf("call %d got %d want %d", firstTimerCall+j, v, r.Positions[firstTimerCall+j])
					}
				}
				t.Fatal("launch mismatch")
			}
			j := 0
			added := max(0, len(mail)/86-2)
			for i := 349; i <= 358+4*added; i++ {
				if plan.skip(i) {
					continue
				}
				idx := setupIndex(i, added)
				cost := setupLoop(idx).Core
				if cost == 0 {
					cost = p.setup[idx].cost()
				}
				cost += messageDelta(i, added)
				refunds := setupRefunds(idx)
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
	files = maps.Clone(base)
	allRead, err := hex.DecodeString(mixed["14750-60-00000"].InputMail)
	if err != nil || len(allRead) != 5*86 {
		t.Fatal("all-read control")
	}
	files["YTRMSG.DAT"] = allRead
	for _, l := range []int{55, 56, 60} {
		if _, err := predictMountedMessages(6500, l, files, calls, p); err == nil {
			t.Fatal("unobserved all-read launch", l)
		}
	}
	files["YTRMSG.DAT"][12] ^= 1
	if _, err := predictNovemberFiles(files, calls, p); err == nil {
		t.Fatal("changed body")
	}
	bad := bytes.Clone(base["YTRMSG.DAT"][:86])
	bad[12] ^= 1
	if _, err := planRadio(bad); err == nil {
		t.Fatal("unobserved body")
	}
}

func checkDeletedMail(t *testing.T, r callbackRun) {
	data := readObservations(t, "lifecycle_delete", "639a25cbf15768063e3f15573eff8eff17f2adf845eeedbf38be381e27a3a058")["310"]
	files := maps.Clone(data.Before)
	mail, err := hex.DecodeString(r.InputMail)
	if err != nil || len(mail) != 5*86 {
		t.Fatal("deletion input")
	}
	files["YTRMSG.DAT"] = mail
	day, err := activeDay(files, 310, activeDelete)
	if err != nil || len(day.Files) != 6 || len(r.Files) != 6 || hex.EncodeToString(mail) != r.InputMail {
		t.Fatal("deletion replay", err)
	}
	for name, original := range data.After {
		got := day.Files[name]
		if fmt.Sprintf("%x", sha256.Sum256(got)) != r.Files[name] || name != "YTRMSG.DAT" && !bytes.Equal(got, original) {
			t.Fatal(name)
		}
	}
	out := day.Files["YTRMSG.DAT"]
	if len(out) != 4*86 || hex.EncodeToString(out) != r.Mail {
		t.Fatal("deletion output")
	}
	next := compressRadio(out)
	if hex.EncodeToString(next) != r.Following || !bytes.Equal(next, mail[3*86:4*86]) {
		t.Fatal("deletion carryover")
	}
	for i, want := range []byte{0, 0, 129, 0} {
		if out[i*86+3] != want {
			t.Fatal("deletion flag", i)
		}
	}
}

// Exercise every read/unread combination independently of native holdouts.
// This checks the predicted call shape and survivor order, not DOS accuracy.
func TestNovemberRetentionMasks(t *testing.T) {
	base := readObservations(t, "rollover", "54652533592512e7fa381fe3df3f9c3298d1b8ef8de35403853686cb875af264")["14000"].Before
	p, calls := forecastInputs(t, clockControls(t))
	_, p.ports = ordinaryBase(t)
	src := base["YTRMSG.DAT"]
	for count := 3; count <= 8; count++ {
		for mask := 0; mask < 1<<count; mask++ {
			mail := append(bytes.Clone(src), bytes.Repeat(src[:86], count-2)...)
			var want []byte
			for i := 0; i < count; i++ {
				row := mail[i*86 : (i+1)*86]
				if mask&(1<<i) == 0 {
					clear(row[:4])
				} else {
					want = append(want, row...)
				}
			}
			files := maps.Clone(base)
			files["YTRMSG.DAT"] = mail
			got, err := predictNovemberFiles(files, calls, p)
			if err != nil || !bytes.Equal(got.mail, want) || len(got.positions) != lastReadCall+3-firstTimerCall+2*(count+len(want)/86-4) {
				t.Fatalf("count %d mask %b positions %d mail %d: %v", count, mask, len(got.positions), len(got.mail), err)
			}
		}
	}
	for _, offset := range []int{0, 3, 86 + 4, 172 + 12, 257} {
		mail := append(bytes.Clone(src), src[:86]...)
		mail[offset] ^= 1
		if _, err := planRadio(mail); err == nil {
			t.Fatalf("accepted mutation at %d", offset)
		}
	}
}
