# Integrated 22-patch z.3 pre-release audit

Publication remains frozen. The refactor is folded into its originating DNS (18) and chain-health (21) patches. Patches 19, 20 and 22 are reconstructed with the same functional deltas on their new parents. Patches 1–17 are unchanged. No separate refactor patch remains in the active series.

Engine tip: b037650cf1e18b5c0ab190f19a8480ae6f8c635b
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
