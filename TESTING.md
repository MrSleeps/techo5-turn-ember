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

## Real-device installation

The [setup guide](https://github.com/HuskerMinion/techo5/blob/78a65284532f/docs/setup.md#add-ons)
and [catalogue guide](https://github.com/HuskerMinion/techo5-addons#for-authors-getting-an-add-on-listed)
describe a signed, hash-pinned catalogue. Their supported UI installer only installs listed add-ons.
There is no documented arbitrary local add-on upload for this API in the inspected revision.

TECHO5 documents `/data/techo5-linux/rc.local` for manually launched programs, but this is not equivalent
to an installed API add-on. The [add-on host](https://github.com/HuskerMinion/techo5/blob/78a65284532f/echod/internal/feature/addonhost/host.go)
creates an authenticated socket and grants capabilities to managed add-ons; starting Ember by hand
does not create that socket or register an effect with the device. Do not disable signature checks,
overwrite Jarvis's pinned binary or change the daemon's internal state. For real-device testing before
listing, ask the TECHO5 maintainer whether there is a supported developer/test catalogue or other
approved installation route. Otherwise use the fake daemon first, then arrange a normal listing and
test the release through the setup UI.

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
Validate numeric ranges and retain native indicators. This would require catalogue capability review
and user approval; no new capabilities, schedule or settings are introduced in v0.1.0.
See [device state](https://github.com/HuskerMinion/techo5/blob/78a65284532f/echod/pkg/addonapi/device.go)
and [settings API](https://github.com/HuskerMinion/techo5/blob/78a65284532f/docs/addon-api.md#settingsget-settingsreply).
