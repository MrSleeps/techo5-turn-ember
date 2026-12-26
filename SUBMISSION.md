# Draft TECHO5 add-on submission (not submitted)

Do not submit until Ember's release assets and testing evidence are ready.

- Name: Ember
- ID: techo5-turn-ember
- Repository: https://github.com/MrSleeps/techo5-turn-ember
- Maintainer: MrSleeps; adapted from Binaryman1979's Jarvis (Brent Timmer, MIT).
- Summary: Warm amber listening sweep, antique gold thinking orbits, and a champagne speaking wave,
  with soft, slower transitions and reduced peak RGB intensity.
- Version: 0.1.0 (planned; no release URL yet).
- Target: TECHO5 Dot builds with light rings; ARMv7 and ARM64 binaries. Second-gen Dot hardware testing pending.
- Capabilities: turn.style, voice.events. Requires: api1, turn1, voice1.
- Purpose of voice.events: swap the replying frames when local reply audio starts, with the inherited fallback.
  No transcripts or microphone data requested.
- Pack: ring-only; 72 frames before playback, 80 during playback. Device handles animation and native indicators.
- Ports: none. Root: no. Network downloads: none. Only the managed local add-on API socket is used.
- Storage: no application file writes; ordinary bounded daemon-managed logs only.
- License: MIT, original notice preserved.
- Testing: automated pack, palette, timing, cap and voice-event regression tests; ARMv7/ARM64 CI cross-builds.
  Record actual CI, fake-daemon and hardware results before submission. Test via the self-install entry before listing.

Submission form (for later): https://github.com/HuskerMinion/techo5-addons/issues/new?template=submit-addon.yml
