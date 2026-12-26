# Draft TECHO5 add-on submission (not submitted)

Do not submit until Ember's release assets and testing evidence are ready.

- Name: Ember
- ID: techo5-turn-ember
- Repository: https://github.com/MrSleeps/techo5-turn-ember
- Maintainer: MrSleeps; adapted from Binaryman1979's Jarvis (Brent Timmer, MIT).
- Summary: Orange amber listening sweep, copper thinking comet and ivory breathing reply.
- Version: 0.1.2 (planned).
- Target: TECHO5 Dot builds with light rings; ARMv7 and ARM64 binaries. Second-gen Dot hardware testing pending.
- Capabilities: turn.style. Requires: api1, turn1.
- Pack: ring-only; 80 frames registered once per connection. Device handles native phases and indicators.
- Ports: none. Root: no. Network downloads: none. Only the managed local add-on API socket is used.
- Storage: no application file writes; ordinary bounded daemon-managed logs only.
- License: MIT, original notice preserved.
- Testing: automated pack, palette, timing, cap and native phase regression tests; ARMv7/ARM64 CI cross-builds.
  Record actual CI, fake-daemon and hardware results before submission. Test via the self-install entry before listing.

Submission form (for later): https://github.com/HuskerMinion/techo5-addons/issues/new?template=submit-addon.yml
