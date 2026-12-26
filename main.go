// Command techo5-turn-ember is a TECHO5 ring-only add-on for warm, understated voice-turn lighting.
// Adapted from Brent Timmer's MIT-licensed techo5-turn-jarvis (and the TECHO5 turn-pulse sample).
// The Dot plays the frames locally. Voice events switch from thinking orbits to the speaking wave
// when reply audio reaches the speaker, with the inherited three-second fallback.
package main

import (
	"context"
	"encoding/json"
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

// waveFallback is the inherited maximum wait for an audio event. It also covers older firmware
// and replies routed to an external speaker that may not produce a local audio event.
const waveFallback = 3 * time.Second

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
	if err := c.SetTurnPack(ctx, pack(false)); err != nil {
		cancel()
		return fmt.Errorf("pack: %w", err)
	}
	cancel()
	log.Printf("Ember ring look is set")

	// Packs are sent from their own goroutine, latest wins, so the event loop never waits on the device.
	want := make(chan bool, 1)
	go sendPacks(c, want)
	ask := func(wave bool) {
		select {
		case <-want:
		default:
		}
		want <- wave
	}

	s := &swapper{}
	var fallback <-chan time.Time
	for {
		select {
		case ev, ok := <-c.Events():
			if !ok {
				return nil
			}
			if ev.Event != addonapi.EventVoice {
				continue
			}
			var v addonapi.VoiceEvent
			if err := json.Unmarshal(ev.Data, &v); err != nil {
				continue
			}
			wave, changed, armFallback := s.voice(v)
			fallback = nil
			if armFallback {
				fallback = time.After(waveFallback)
			}
			if changed {
				ask(wave)
			}
		case <-fallback:
			fallback = nil
			if s.timeout() {
				ask(true)
			}
		case <-c.Done():
			// The device closed the connection (it is stopping the add-on, or a write to it failed).
			// The Dot starts the add-on again on its own, so just say so and exit.
			log.Printf("connection to the device closed")
			return nil
		}
	}
}

// sendPacks sends the pack with or without the wave each time one is asked for.
func sendPacks(c *addonapi.Client, want <-chan bool) {
	for {
		select {
		case wave := <-want:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if err := c.SetTurnPack(ctx, pack(wave)); err != nil {
				log.Printf("pack (wave %v): %v", wave, err)
			}
			cancel()
		case <-c.Done():
			return
		}
	}
}

// swapper decides from the voice events whether the replying look is the wave (the answer is heard) or
// the orbits (Home Assistant has handed over the answer but nothing sounds yet).
type swapper struct {
	wave     bool // the pack sent last has the wave as its replying look
	replying bool // in a replying phase that has not sounded yet
}

// voice takes one voice event. It says which replying look to send, whether that is a change, and
// whether to start the fallback clock.
func (s *swapper) voice(v addonapi.VoiceEvent) (wave, changed, armFallback bool) {
	switch {
	case v.State == addonapi.VoiceReplying && v.Audio:
		s.replying = false
		wave, changed = s.set(true)
		return wave, changed, false
	case v.State == addonapi.VoiceReplying:
		s.replying = true
		wave, changed = s.set(false)
		return wave, changed, true
	default: // listening, thinking, idle: the next reply starts on the orbits again
		s.replying = false
		wave, changed = s.set(false)
		return wave, changed, false
	}
}

// timeout is the fallback clock running out: the wave, if the reply still hasn't said it sounds.
func (s *swapper) timeout() bool {
	if !s.replying || s.wave {
		return false
	}
	s.replying = false
	s.wave = true
	return true
}

func (s *swapper) set(wave bool) (bool, bool) {
	changed := s.wave != wave
	s.wave = wave
	return wave, changed
}

// Ember's base palette (unscaled RGB, 0–255).
type rgb struct{ r, g, b float64 }

var (
	amber     = rgb{255, 192, 120} // #FFC078
	gold      = rgb{197, 139, 54}  // #C58B36
	champagne = rgb{255, 228, 186} // #FFE4BA
)

// Limit every animation to 55% of its base RGB values, before the device's own ring handling.
const peakBrightness = 0.55
const n = addonapi.RingSegments // 12, clockwise from the top

// hex scales the color without changing its hue (apart from rounding). Near-black is off.
func hex(c rgb, k float64) string {
	k = peakBrightness * math.Max(0, math.Min(1, k))
	if k < 0.015 {
		return "000000"
	}
	return fmt.Sprintf("%02x%02x%02x", uint8(c.r*k+0.5), uint8(c.g*k+0.5), uint8(c.b*k+0.5))
}

// Keep the thinking animation while the answer is being prepared for playback.
func pack(wave bool) addonapi.TurnPack {
	replying := orbits()
	if wave {
		replying = standingWave()
	}
	return addonapi.TurnPack{Ring: map[string]addonapi.TurnRing{
		addonapi.TurnListening: scanner(),
		addonapi.TurnThinking:  orbits(),
		addonapi.TurnReplying:  replying,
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

// orbits: two antique-gold comets, with interpolated half-segment steps and soft fading tails.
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
	for _, h := range []int{head, (head + n/2) % n} {
		behind := (h - segment + n) % n
		// Smoothstep tail, fading over four segments.
		x := math.Max(0, 1-float64(behind)/4)
		k = math.Max(k, x*x*(3-2*x))
	}
	return k
}

// standingWave: three soft champagne lobes slowly exchange places, with a warm glow between them.
// 32 frames at 16 fps: a two-second breathing cycle, not a voice amplitude meter.
func standingWave() addonapi.TurnRing {
	const frames = 32
	r := addonapi.TurnRing{FPS: 16}
	for t := range frames {
		w := math.Cos(2 * math.Pi * float64(t) / frames)
		f := make([]string, n)
		for j := range f {
			theta := 2 * math.Pi * float64(j) / n
			f[j] = hex(champagne, 0.24+0.76*(0.5+0.5*math.Sin(3*theta)*w))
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
