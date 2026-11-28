# z.3 pre-release refactor audit

Publication is frozen in the client signing workflow. This branch is an unsigned validation candidate, not an approved release.

Inputs:
- Existing native patch tip: 88b3bc4604b0008ce08a8c5634b8f9ddd573d533 (22 patches).
- Refactor patch: ee1100d608c5df634426af7f1f0fb17ff87846dc (23rd patch).
- Go host: ca8354f682baa8920a769a1d4f2d77f29e1b6a7d; the validation workflow explicitly checks out the refactored engine in place of its previous gitlink. This is a test arrangement, not a production pin.

Static review:
- Chain health: separate probe and scheduler ownership; cancellation does not release either slot until its owner exits. Existing endpoint/owner/member identity checks, comparative verdicts, timeouts, and opt-in behavior are preserved. Regression test added for overlap and disable cancellation.
- DNS generation: cache reset and generation advance remain in the same mutex critical section; stale writes remain rejected. Regression test added.
- XHTTP readiness and RoundTrip completion are distinct; cancellation is checked at wait boundaries. Existing tests retained.
- Closed-flow buffer is bounded, opt-in, and detached on reconfiguration; immutable snapshots clone chain labels. Existing tests retained.
- Reviewed automatic signer uses artifact identity and digest, Ed25519 and independent OpenSSL checks. It is frozen pending audit.
- Existing z.3 build request predates this refactor: do not publish it as the audited binary.
- The adapter's configuration transaction and Helper/Flutter signed-package integration remain separate acceptance gates. The existing client candidate references the prior engine/host combination and must be repinned before final validation.

Required before release: successful replay/tree equivalence, Windows host/native tests, race tests, standalone IPC smoke, broader native package and protocol checks, review of the full patch set and any discovered defects, reviewed immutable adapter/engine pins, and an explicit release request using only the audited revisions. No candidate artifact may be signed automatically. No claim of complete audit or Windows production readiness is made.
