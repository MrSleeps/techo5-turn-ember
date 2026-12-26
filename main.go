// Command techo5-turn-ember is a TECHO5 ring-only add-on for warm, understated voice-turn lighting.
// Adapted from Brent Timmer's MIT-licensed techo5-turn-jarvis (and the TECHO5 turn-pulse sample).
// The Dot plays all three phases locally from a single registered pack.
package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	path := os.Getenv(addonapi.EnvSocket)
	if path == "" {
		return fmt.Errorf("%s is not set: start it from the device, or from techo5-addon-fake", addonapi.EnvSocket)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	c, err := addonapi.Dial(ctx, path)
	if err != nil {
		cancel()
		return err
	}
	defer c.Close()
	if err := c.SetTurnPack(ctx, pack()); err != nil {
		cancel()
		return fmt.Errorf("pack: %w", err)
	}
	cancel()
	log.Printf("Ember ring look is set")

	// Drain events until the device closes the connection.
	for {
		select {
		case _, ok := <-c.Events():
			if !ok {
				return nil
			}
		case <-c.Done():
			return nil
		}
	}
}

// Ember's base palette (unscaled RGB, 0–255).
type rgb struct{ r, g, b float64 }

var (
	amber        = rgb{255, 154, 50} // #FF9A32
	gold         = rgb{214, 90, 32}  // #D65A20
	goldenYellow = rgb{255, 213, 79} // #FFD54F
)

// Listening/thinking keep their existing peak. Speaking lights the entire ring, so use a lower cap.
const peakBrightness = 0.55
const replyPeakBrightness = 0.25
const n = addonapi.RingSegments // 12, clockwise from the top

// hex scales the color without changing its hue (apart from rounding). Near-black is off.
func hex(c rgb, k float64) string {
	return hexAtPeak(c, k, peakBrightness)
}

func hexAtPeak(c rgb, k, peak float64) string {
	k = peak * math.Max(0, math.Min(1, k))
	if k < 0.015 {
		return "000000"
	}
	return fmt.Sprintf("%02x%02x%02x", uint8(c.r*k+0.5), uint8(c.g*k+0.5), uint8(c.b*k+0.5))
}

// Register each native phase once per connection.
func pack() addonapi.TurnPack {
	return addonapi.TurnPack{Ring: map[string]addonapi.TurnRing{
		addonapi.TurnListening: scanner(),
		addonapi.TurnThinking:  orbits(),
		addonapi.TurnReplying:  standingWave(),
	}}
}

// scanner: two warm heads sweep down and back, easing at both ends. Fractional segment positions
// and a broad falloff make the movement smooth. 24 frames at 16 fps: a 1.5-second loop.
func scanner() addonapi.TurnRing {
	const frames = 24
	r := addonapi.TurnRing{FPS: 16}
	for i := range frames {
		p := float64(n) / 4 * (1 - math.Cos(2*math.Pi*float64(i)/frames))
		f := make([]string, n)
		for j := range f {
			d := math.Min(ringDist(float64(j), p), ringDist(float64(j), float64(n)-p))
			f[j] = hex(amber, math.Max(0.06, math.Exp(-d*d/2.1)))
		}
		r.Frames = append(r.Frames, f)
	}
	return r
}

// orbits: one copper comet, with interpolated half-segment steps and soft fading tails.
// 24 frames at 12 fps: one full rotation every two seconds.
func orbits() addonapi.TurnRing {
	const frames = 24
	r := addonapi.TurnRing{FPS: 12}
	for i := range frames {
		pos := float64(i) * float64(n) / frames
		head := int(pos)
		fraction := pos - float64(head)
		f := make([]string, n)
		for j := range f {
			k := (1-fraction)*orbitLevel(j, head) + fraction*orbitLevel(j, (head+1)%n)
			f[j] = hex(gold, k)
		}
		r.Frames = append(r.Frames, f)
	}
	return r
}

func orbitLevel(segment, head int) float64 {
	k := 0.0
	for _, h := range []int{head} {
		behind := (h - segment + n) % n
		// Smoothstep tail, fading over four segments.
		x := math.Max(0, 1-float64(behind)/4)
		k = math.Max(k, x*x*(3-2*x))
	}
	return k
}

// standingWave: the entire golden yellow ring breathes in unison.
// 32 frames at 16 fps: a two-second breathing cycle, not a voice amplitude meter.
func standingWave() addonapi.TurnRing {
	const frames = 32
	r := addonapi.TurnRing{FPS: 16}
	for t := range frames {
		w := math.Cos(2 * math.Pi * float64(t) / frames + math.Pi/2)
		f := make([]string, n)
		for j := range f {
			f[j] = hexAtPeak(goldenYellow, 0.22+0.78*(0.5+0.5*w), replyPeakBrightness)
		}
		r.Frames = append(r.Frames, f)
	}
	return r
}

// ringDist is the shorter distance in segments around the ring; inputs are within one rotation.
func ringDist(a, b float64) float64 {
	d := math.Abs(a - b)
	return math.Min(d, float64(n)-d)
}
