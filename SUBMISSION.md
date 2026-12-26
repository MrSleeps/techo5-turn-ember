# Draft TECHO5 add-on submission (not submitted)

Submit only after v0.1.3 is published, its assets are available, and real-device checks pass.
Use the official [Submit an add-on form](https://github.com/HuskerMinion/techo5-addons/issues/new?template=submit-addon.yml).
The [catalogue author guide](https://github.com/HuskerMinion/techo5-addons#for-authors-getting-an-add-on-listed)
explains review. The catalogue maintainer creates and signs the entry; no catalogue PR is needed.

## Proposed form responses

- Title: Submit: Ember
- Add-on name: Ember
- Add-on ID: techo5-turn-ember
- Repository URL: https://github.com/MrSleeps/techo5-turn-ember
- Author(s): MrSleeps (adapted from Binaryman1979's Jarvis, Brent Timmer, MIT).
- One-line summary: Warm amber, copper and soft golden yellow ring lighting for voice turns.
- What it does: Registers a ring-only voice-turn pack once on the managed local add-on API socket.
  Listening uses a sweep, thinking a comet, replying a dim full-ring breathing effect. TECHO5 handles
  native phases and indicators. No access to microphones, transcripts, audio or Home Assistant.
  Only `turn.style` is requested; requires `api1` and `turn1`.
- Devices: Echo Dot builds; ARMv7 and ARM64 binaries. Only claim the Dot family after real-device
  validation; report the exact tested model and firmware rather than claiming every model was tested.
- Ports: none.
- Root: No.
- Network: no outbound network connections, telemetry, or runtime downloads.
  Only the managed local Unix socket is used.
- Storage: nothing in the state folder; animation frames in RAM.
- Flash writes: no application file writes. Logs go to stdout/stderr at startup and on failure;
  TECHO5 manages bounded logs. Expected daily application writes: 0 MB of state and negligible logs
  (estimate for normal operation; confirm during testing).
- License: MIT, original copyright notice preserved.
- Release URL (pending publication): https://github.com/MrSleeps/techo5-turn-ember/releases/tag/v0.1.3
- How it was tested: record actual CI result, exact Dot model/firmware, install/update, the three
  phase effects, local and external speaker playback, idle, native indicators and dark-room brightness.
  See [TESTING.md](TESTING.md). The previous version's hardware observations do not validate v0.1.3.
- Anything else: no extra files; a static binary, 8 MB declared memory and 8 MB declared disk.
  Minimum Dot firmware v1.0.100 is conservative; do not claim that specific firmware was physically tested
  unless confirmed. The generated entry.json is also available for self-installation.
- Listing acknowledgement: the submitting author must agree to review and immutable listed versions.

## Before submitting

- [ ] Merge the reviewed PR, publish the matching v0.1.3 release and wait for the release workflow.
- [ ] Confirm the release has both binaries, addon.json, SHA256SUMS and entry.json, and that GitHub build provenance attestations were generated.
- [ ] Confirm CI and the TECHO5 manifest/entry validator passed; verify release checksums.
- [ ] Install/update through the release entry URL and complete the real-device checklist in TESTING.md.
- [ ] Record actual tested firmware, devices, behaviour and any limitations.
- [ ] Submit using the official form; wait for the maintainer to review and sign the catalogue.
