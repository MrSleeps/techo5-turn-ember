package main

import (
	"reflect"
	"testing"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The pack is what a Dot takes: a ring-only look with valid phases, 12 colors a frame, within the
// frame limit.
func TestThePackFits(t *testing.T) {
	for _, wave := range []bool{false, true} {
		testPackFits(t, wave)
	}
}

func testPackFits(t *testing.T, wave bool) {
	p := pack(wave)
	if err := addonapi.ValidTurnPack(&p, func(string) bool { return false }); err != nil {
		t.Fatal(err)
	}
	total := 0
	for name, r := range p.Ring {
		total += len(r.Frames)
		t.Logf("%s: %d frames at %d fps", name, len(r.Frames), r.FPS)
	}
	t.Logf("%d of %d ring frames", total, addonapi.MaxRingFrames)
}

// The replying look follows the voice events: orbits when the answer is handed over, the wave once it
// sounds, orbits again for the next turn; a reply that never says it sounds gets the wave on the
// fallback clock.
func TestReplyingSwapsOnAudio(t *testing.T) {
	s := &swapper{}
	step := func(state string, audio, wantWave, wantChanged, wantArm bool) {
		t.Helper()
		w, c, a := s.voice(addonapi.VoiceEvent{State: state, Audio: audio})
		if w != wantWave || c != wantChanged || a != wantArm {
			t.Fatalf("%s audio=%v: got wave=%v changed=%v arm=%v", state, audio, w, c, a)
		}
	}
	step(addonapi.VoiceListening, false, false, false, false)
	step(addonapi.VoiceThinking, false, false, false, false)
	step(addonapi.VoiceReplying, false, false, false, true) // handed over: still orbits
	step(addonapi.VoiceReplying, true, true, true, false)   // heard: wave
	step(addonapi.VoiceIdle, false, false, true, false)     // back to orbits for the next turn
	step(addonapi.VoiceReplying, false, false, false, true)
	if !s.timeout() {
		t.Fatal("fallback should start the wave")
	}
	if s.timeout() {
		t.Fatal("fallback should fire once")
	}
	step(addonapi.VoiceIdle, false, false, true, false)
	step(addonapi.VoiceListening, false, false, false, false)
	if s.timeout() {
		t.Fatal("no fallback outside a replying phase")
	}
}

// Check exact palette peaks, gentle timing and the 12-segment shape in both packs.
func TestEmberPaletteAndTiming(t *testing.T) {
	for _, tc := range []struct {
		name        string
		ring        addonapi.TurnRing
		peak        string
		fps, frames int
	}{
		{"listening", scanner(), "8c551c", 16, 24},
		{"thinking", orbits(), "763212", 12, 24},
		{"speaking", standingWave(), "8c8477", 16, 32},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.ring.FPS != tc.fps || len(tc.ring.Frames) != tc.frames {
				t.Fatalf("got %d frames at %d fps", len(tc.ring.Frames), tc.ring.FPS)
			}
			pr, pg, pb, _ := addonapi.RingColor(tc.peak)
			found := false
			for _, frame := range tc.ring.Frames {
				if len(frame) != addonapi.RingSegments {
					t.Fatalf("got %d segments", len(frame))
				}
				for _, pixel := range frame {
					r, g, b, ok := addonapi.RingColor(pixel)
					if !ok || r > pr || g > pg || b > pb {
						t.Fatalf("invalid or too bright: %q (peak %s)", pixel, tc.peak)
					}
					found = found || pixel == tc.peak
				}
			}
			if !found {
				t.Fatalf("palette peak %s absent", tc.peak)
			}
			if reflect.DeepEqual(tc.ring.Frames[0], tc.ring.Frames[1]) {
				t.Fatal("animation starts with identical frames")
			}
		})
	}
}

func TestReplyPackPreservesOtherPhases(t *testing.T) {
	waiting, speaking := pack(false), pack(true)
	if !reflect.DeepEqual(waiting.Ring[addonapi.TurnReplying], waiting.Ring[addonapi.TurnThinking]) {
		t.Fatal("waiting reply should use thinking orbits")
	}
	if !reflect.DeepEqual(speaking.Ring[addonapi.TurnReplying], standingWave()) {
		t.Fatal("speaking should use ivory wave")
	}
	for _, phase := range []string{addonapi.TurnListening, addonapi.TurnThinking} {
		if !reflect.DeepEqual(waiting.Ring[phase], speaking.Ring[phase]) {
			t.Fatalf("%s changed when reply audio started", phase)
		}
	}
}

func TestHexBrightnessClamp(t *testing.T) {
	if got := hex(amber, 2); got != "8c551c" {
		t.Fatalf("above maximum: %s", got)
	}
	if got := hex(amber, -1); got != "000000" {
		t.Fatalf("negative brightness: %s", got)
	}
}

func TestDistinctPhaseShapes(t *testing.T) {
 for _, frame := range standingWave().Frames {
  for _, pixel := range frame { if pixel != frame[0] { t.Fatal("speaking must breathe in unison") } }
 }
 for _, ring := range []addonapi.TurnRing{scanner(), orbits()} {
  for _, frame := range ring.Frames {
   distinct := false
   for _, pixel := range frame { distinct = distinct || pixel != frame[0] }
   if !distinct { t.Fatal("moving phase must have spatial contrast") }
  }
 }
 if orbitLevel(0, 0) != 1 || orbitLevel(n/2, 0) != 0 { t.Fatal("thinking must have a single comet") }
}
