package main

import (
	"reflect"
	"testing"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The pack is what a Dot takes: a ring-only look with valid phases, 12 colors a frame, within the
// frame limit.
func TestThePackFits(t *testing.T) {
	p := pack()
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

// Check exact palette peaks, gentle timing and the 12-segment shape in the native pack.
func TestEmberPaletteAndTiming(t *testing.T) {
	for _, tc := range []struct {
		name        string
		ring        addonapi.TurnRing
		peak        string
		fps, frames int
	}{
		{"listening", scanner(), "8c551c", 16, 24},
		{"thinking", orbits(), "763212", 12, 24},
		{"speaking", standingWave(), "403514", 16, 32},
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

func TestNativePhaseMapping(t *testing.T) {
	p := pack()
	for phase, want := range map[string]addonapi.TurnRing{
		addonapi.TurnListening: scanner(),
		addonapi.TurnThinking: orbits(),
		addonapi.TurnReplying: standingWave(),
	} {
		if !reflect.DeepEqual(p.Ring[phase], want) { t.Fatalf("incorrect native phase %s", phase) }
	}
	if reflect.DeepEqual(p.Ring[addonapi.TurnThinking], p.Ring[addonapi.TurnReplying]) { t.Fatal("reply must differ from thinking") }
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

func TestReplyBrightnessClamp(t *testing.T) {
	if got := hexAtPeak(goldenYellow, 2, replyPeakBrightness); got != "403514" {
		t.Fatalf("above reply maximum: %s", got)
	}
	if got := hexAtPeak(goldenYellow, -1, replyPeakBrightness); got != "000000" {
		t.Fatalf("negative reply brightness: %s", got)
	}
	if got := standingWave().Frames[8][0]; got != "0e0c04" {
		t.Fatalf("unexpected reply trough: %s", got)
	}
}
