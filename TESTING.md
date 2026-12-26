# Development testing and installation investigation

## Supported local development test (no Dot required)

The [TECHO5 add-on API](https://github.com/HuskerMinion/techo5/blob/78a65284532f/docs/addon-api.md#the-fake-daemon)
provides a fake daemon. It uses the device's API server and grants the permissions in the manifest,
including `turn.style` and `voice.events`. This is not an installer for a real device.

Check out TECHO5 beside Ember at the same revision as Ember's pinned Go dependency, then:

```sh
cd techo5-turn-ember
go test ./...
go build -o techo5-turn-ember .
cd ../techo5
git checkout 78a65284532f
cd echod
go run ./cmd/techo5-addon-fake -family dot -manifest ../../techo5-turn-ember/addon.json -- ../../techo5-turn-ember/techo5-turn-ember
```

In the fake daemon terminal, simulate a voice turn:

```text
voice listening
voice thinking
voice replying
voice audio
voice idle
```

Check the pack is accepted, that the reply audio causes a second pack to be sent, and that idle
resets it for the next turn. Repeat with `voice replying` but no `voice audio`, waiting at least three
seconds to exercise the fallback. Test another turn ending before three seconds to verify no
late wave is sent. The Go tests also validate both packs using TECHO5's own `ValidTurnPack`.

## Real-device installation (before catalogue listing)

The current [TECHO5 setup guide](https://github.com/HuskerMinion/techo5/blob/main/docs/setup.md#your-own-add-ons)
supports self-hosted add-ons via **System → Add-ons → Install your own add-on**.
This is a normal managed API add-on, without root. The old dependency revision used for the
fake-daemon test predates self-install support.

For a published release, use the README's `releases/latest/download/entry.json` URL.
For a release-free test, download and extract the CI artifact (or build the two binaries locally).
Ensure the folder contains both binaries and `addon.json`; regenerate the entry to point to your
LAN machine, which must be reachable by the Dot. Replace `192.168.1.20` with the actual LAN IP address:

```sh
# Run from the Ember checkout, with extracted artifacts in dist/
python3 scripts/make_entry.py --dist dist --base-url http://192.168.1.20:8000
python3 -m http.server 8000 --bind 192.168.1.20 --directory dist
```

In a separate browser session open the Dot's setup page, paste
`http://192.168.1.20:8000/entry.json` into **Address of its entry**, and choose **Look at it**.
Review the requested capabilities and proceed through the install prompts. Keep the server running
until the installation completes. Stop the server after testing. Plain HTTP is allowed only for
local network addresses; public hosting requires HTTPS.

The downloadable CI artifact initially contains an entry for the future GitHub release,
so regenerate it as above for a private LAN test. The generator reads the actual files (not
placeholder hashes). Recompute SHA256SUMS if you need to verify the regenerated entry separately.
CI uses TECHO5's own `mkcatalog -entry ... -manifest ...` validator from a pinned revision that
supports self-installation, and checks both architecture pins against the manifest.

After an approved install, check these on a second-generation Dot:
- Wake effect starts promptly; the ring plays the intended listening, thinking and speaking phases.
- Default thinking/reply effect inheritance and explicit per-phase selection both work.
- Local audio starts the champagne wave without waiting for the fallback; external Sonos playback is
  tested separately, since local audio events may not reflect external playback.
- No-speech, canceled turns and idle return to the native resting effect.
- Mic mute, timers, errors and volume indicators retain priority.
- Compare brightness in a dark bedroom and a lit room; check stop/remove and restart behaviour.

## Configurable night brightness (investigation, not in v0.1.0)

The [ring API](https://github.com/HuskerMinion/techo5/blob/78a65284532f/echod/pkg/addonapi/turn.go) accepts
RGB frames, frame rate and an optional once flag. Its `TurnRing` has no night frames or brightness
field (screen-specific `TurnPhase.Night` does not apply). v0.1.0 uses a fixed 55% RGB cap for all turns.

A future version can use **two additional, explicitly consented capabilities**:

- `settings`: declare percentage settings for day and night brightness on the add-on card.
  Read saved values via `settings.get` and respond to the `settings` event.
- `device.state` (requires `device1`): read `device.status` at startup and listen for changes.
  Use `quiet_hours` as the scheduled night trigger. The `night` flag describes screen/night-clock
  state in the inspected daemon and is not a reliable trigger on a screenless Dot.

The next version could default to 55% day / 15% quiet-hours, applying the chosen scale to the same
palette and sending a new pack only when settings, quiet-hours state or speaking state change.
Validate numeric ranges and retain native indicators. This would require user approval (and capability review if catalogued); no new capabilities, schedule or settings are introduced in v0.1.0.
See [device state](https://github.com/HuskerMinion/techo5/blob/78a65284532f/echod/pkg/addonapi/device.go)
and [settings API](https://github.com/HuskerMinion/techo5/blob/78a65284532f/docs/addon-api.md#settingsget-settingsreply).
