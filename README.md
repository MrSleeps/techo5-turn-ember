# Ember for TECHO5

Warm, understated voice-turn lighting for TECHO5 devices with a light ring. The Dot plays
Ember's ring frames locally; Home Assistant does not have to animate the LEDs.

| Phase | Base colour | Animation | Loop |
| --- | --- | --- | --- |
| Listening | Warm amber `#FFC078` | Two soft heads sweep down and back, easing at the ends | 24 frames at 16 fps (1.5 s) |
| Thinking | Antique gold `#C58B36` | Two softly trailing comets rotate | 24 frames at 12 fps (2 s) |
| Speaking | Warm champagne `#FFE4BA` | Three lobes gently breathe and exchange places | 32 frames at 16 fps (2 s) |

All RGB channels are scaled to at most 55% of their base values, not a calibrated measurement
of LED brightness. The speaking wave is animated, not an audio amplitude meter.

When a reply is handed over, Ember keeps the thinking orbits until the Dot reports reply
audio (`audio: true`), or the inherited three-second fallback expires. External speaker
playback or long silent replies may trigger this fallback instead of an exact audio-start event.
Idle returns to the device's own resting look. Native mute, alarm/timer, error and volume
indicators remain under TECHO5's control.

Ember requests only `turn.style` and `voice.events`; it does not request transcripts, microphone
audio, Home Assistant access, ports or root privileges. It keeps the pack in RAM and does not
write its own files.

## Installation

Ember can be installed directly on firmware offering **Install your own add-on**;
official catalogue listing is optional.

After a release is published:

1. Open the Dot's setup page, choose **System → Add-ons → Install your own add-on**.
2. Paste the following entry URL into **Address of its entry** (it requires a published release):

   ```text
   https://github.com/MrSleeps/techo5-turn-ember/releases/latest/download/entry.json
   ```

3. Select **Look at it**, review the permissions and source, confirm and install. Approve with
   the Dot's action button if requested.
4. Choose Ember in **Wake word effect**, leaving Thinking and Replying on Default to use all
   three phases. Alternatively choose Ember in individual phase lists.
5. To revert, set the effects back to Default and stop or remove Ember.

The entry is generated from the actual binaries and manifest during the release build.
It contains their exact version, SHA-256 checksums and file sizes. **Check its entry for an update**
on the Dot fetches the latest release again. Own add-ons are installed/updated only through the setup
page and never run as root. See [TECHO5's own add-ons guide](https://github.com/HuskerMinion/techo5/blob/main/docs/setup.md#your-own-add-ons).

The intended target is TECHO5 Dot firmware supporting `api1`, `turn1` and `voice1`.
Dot v1.0.100 introduced the local reply-audio event used by the inherited implementation.
The second-generation Echo Dot needs the ARMv7 binary. Test on real hardware before claiming
support for additional boards.

## Build and test

Use the Go toolchain specified in `go.mod`. The upstream TECHO5 dependency is pinned, and
the original `go.sum` is retained.

```sh
go test ./...
go build -o techo5-turn-ember .
mkdir -p dist
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags "-s -w" -o dist/techo5-turn-ember-arm .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o dist/techo5-turn-ember-arm64 .
```

Pull requests run tests and both cross-builds in CI; if Actions is disabled on the fork,
enable it from the repository's Actions tab. CI publishes downloadable non-release artifacts.
Only a deliberately pushed matching version tag runs the release workflow, which packages
the binaries, manifest, entry.json, licence, checksums and build attestations. See [testing and night brightness](TESTING.md)
for the fake daemon and hardware installation investigation.

## License and credits

MIT. Original copyright (c) 2026 Brent Timmer, retained in [LICENSE](LICENSE).
Ember is a fork of [Binaryman1979/techo5-turn-jarvis](https://github.com/Binaryman1979/techo5-turn-jarvis),
which is based on TECHO5's turn-pulse sample. It is independently maintained by MrSleeps.
