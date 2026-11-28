# Integrated 22-patch z.3 pre-release audit

Publication remains frozen. The refactor is folded into its originating DNS (18) and chain-health (21) patches. Patches 19, 20 and 22 are reconstructed with the same functional deltas on their new parents. Patches 1–17 are unchanged. No separate refactor patch remains in the active series.

Engine tip: 15c37b824866ed3e431d0bc739dce031eeac01e1
Go host: ca8354f682baa8920a769a1d4f2d77f29e1b6a7d
Final source tree: 3df29e1d6c57be82f01c4773237c14972dcbb5bc, identical to the previously refactored engine ee1100d608c5df634426af7f1f0fb17ff87846dc.

The original 22-patch and separate 23-patch candidates remain as historical references only. Do not publish artifacts from either. The new audit must replay the integrated 22 patches, compare source trees, run race/native/host tests, build the executable and verify live IPC. Candidate validation artifacts are not release requests. Production pins and client integration must be updated only after the audit is accepted.

- Chain health: separate probe and scheduler ownership; cancellation does not release either slot until its owner exits. Existing endpoint/owner/member identity checks, comparative verdicts, timeouts, and opt-in behavior are preserved. Regression test added for overlap and disable cancellation.
- DNS generation: cache reset and generation advance remain in the same mutex critical section; stale writes remain rejected. Regression test added.
- XHTTP readiness and RoundTrip completion are distinct; cancellation is checked at wait boundaries. Existing tests retained.
- Closed-flow buffer is bounded, opt-in, and detached on reconfiguration; immutable snapshots clone chain labels. Existing tests retained.
- Reviewed automatic signer uses artifact identity and digest, Ed25519 and independent OpenSSL checks. It is frozen pending audit.
- Existing z.3 build request predates this refactor: do not publish it as the audited binary.
- The adapter's configuration transaction and Helper/Flutter signed-package integration remain separate acceptance gates. The existing client candidate references the prior engine/host combination and must be repinned before final validation.

## Final audit corrections
- DNS cache writes and upstream attribution share the generation lock; stale or uncacheable responses cannot overwrite attribution.
- Retiring Chain Health workers retain scheduler slots until actual completion; stale completion cannot release a newer job.
- Final acceptance requires green replay, race, native/Windows, host and client integration checks for the exact new engine and adapter revisions. Earlier green runs do not authorize release.


## Static review checkpoint (not accepted for release)

Previous engine b037650cf1e18b5c0ab190f19a8480ae6f8c635b and host 20246efe1d03b2599cc986f0b52204928b364434 passed all six core audit jobs in run 46126372328, including complete native suites on Windows and Linux and Go vet; client run 46126369902 was cancelled by request. Those results are historical and do not authorize the new pair.

Current engine 15c37b824866ed3e431d0bc739dce031eeac01e1; host d0def7135b5ca59b56ee375997250766376b1b4b. GitHub tree comparison (not three-dot compare) confirms exactly one native source blob differs from the previous engine, with 1095 non-tree entries in both; patches 21 and 22 were reconstructed without changing the first 20 patches. The 22-item replay list is authoritative; a separate historical documentation commit is not an engine patch.

- Adaptive Balance: clear inactive candidate entries when a provider shrinks, releasing old proxy references; keep admission, ordering, scoring and fallback unchanged.
- Adapter: normal profile load now uses the same short-ID preserving raw decoder as the existing profile inspection path; reject recursive YAML aliases before merge/expansion; preserve cached cycle reachability when reporting all affected dialer-proxy owners. Existing IPC and settings remain unchanged. Add regressions for recursive/repeated aliases and shared-cycle diagnostics.
- Audit-only review branches must not trigger builds. Future final candidate branches are reserved for explicit acceptance testing after static work is complete. Signing stays frozen; neither previous candidate is eligible for publication.

Open: finish review of cross-component contracts and remaining lifecycle edge cases; verify final replay, all suites and production package on the final revisions. Physical Windows networking, TUN and WinDivert are not proven by these source changes or the earlier CI result.
