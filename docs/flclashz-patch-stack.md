# FlClashZ core patch stack

Status: Windows standalone build and selected native/adapter tests passed; NOT yet a validated release. Windows is the target of FlClashZ. Keep Mihomo's module identity and upstream license. Do not import another application's listener, TUN, TLS, platform or release infrastructure by default.

## Branches and pinned inputs

- `mihomo-upstream`: clean upstream history, initially Mihomo v1.19.34 at `0455d0d28c4526937380505153e65a843d8612e8`.
- `FlClash`: untouched mirror of chen08209/Clash.Meta FlClash at `fea29264f541cba170bb8b7dda84697aa1dbcc3b`.
- `FlClashZ`: replayable independent commits on the clean upstream baseline.
- Client checkpoint: geliopat/FlClashZ `archive/v1.1.5-before-core-integration`, `64b3a6a1f8285f32822eceb5eac192eb0e9a381f`.

Only a pinned, validated commit is eligible for production use. The client uses the original sing-tun module and retains Windows listener ownership, linked Helper/Zapret lifecycle, security boundaries, resource paths, profile ownership rules, and subscriptions.

## Ported patch groups

| Area | Reference | Candidate commits |
| --- | --- | --- |
| Recursive TCP/UDP dialer guard | 8dcfec7 | 4d0868f |
| Provider member positioning | 6b706dc | 211a2ce |
| Windows NCSI fake-IP exclusions | 1d92711 | cae65fd |
| Effective provider mapping | 2205e13 | cfd3a63 |
| Native route prediction | 88ea8a0 | c368ccd |
| Shared transport reset | 5b453f8 | da401a0 |
| Synchronized proxy snapshots, stable provider ordering | 8dcfec7 + FlClashZ | de310fc, 38b1c60 |
| Native tracker accounting and request event | 8dcfec7 + FlClashZ | 056a734 |
| DNS trace and full clear | 8dcfec7, 9939e72 | 53803b8 |
| Health-check timeout and provider generation | d0565d6, 3fd3c2e + FlClashZ locking | 9f2dbd3 |
| URL test event after committing result | 8dcfec7 + FlClashZ | 3a97e8d |
| Final TCP/UDP dial failure event | 4667e21 | 6947c43 |
| Unmeasured URL-test pick lifetime | f137033, ae53570 | d303eb0 |

Do not import the first FlClash support commit wholesale. No change to upstream listener startup, Android/macOS integration, external controller logging, global TLS verification policy, or asynchronous provider loading. The existing FlClashZ Geo updater validates/stages Windows-mapped resources, so its ownership and scheduling must remain authoritative. Evaluate any upstream Geo/provider hooks separately without duplicating schedulers. Keep the original Mihomo protocol and default behaviors unless an explicit patch requires a change.

## Updating the stack

1. Fetch MetaCubeX/mihomo and chen08209/Clash.Meta separately. Verify the desired tag/commit, compare with the current pinned inputs, and inspect changes.
2. Advance `mihomo-upstream` only to an authentic upstream commit. Do not merge FlClashZ or FlClash into that mirror. Keep `FlClash` as the separate original reference; never patch it directly.
3. Create a fresh candidate branch from the chosen new upstream SHA, not from the old patched tip. Review each old patch against the upstream delta (including equivalent fixes). Replay still-needed commits in dependency order, and resolve each conflict explicitly. Record dropped/replaced patches and their new source SHA. Do not force-push the previous working branch.
4. Use `git range-diff <old-base>..<old-tip> <new-base>..<new-tip>`, `git diff --check`, and a patch-by-patch review to check the replay. Review security/lifecycle changes and new FlClash patches separately.
5. Validate native Go tests, race-sensitive provider/DNS and connection behavior, Windows builds and the client IPC contract. Check routing, all supported protocol stacks, sing-tun, Remnawave, Helper and Zapret integration, speed-test route isolation and resource ownership. Pin the new revision in a candidate client commit only after the interface is coherent; production pin requires acceptance.
6. Retain the previous core/client SHA for rollback. Update this provenance table with every accepted revision.

Example manual preparation (no build/publish):
```sh
git remote add mihomo-upstream https://github.com/MetaCubeX/mihomo.git
git remote add flclash-upstream https://github.com/chen08209/Clash.Meta.git
git fetch mihomo-upstream --tags
git fetch flclash-upstream FlClash
git switch -c candidate/flclashz-next <verified-new-mihomo-sha>
git cherry-pick <reviewed-patch-sha>
```
Repeat the final command only for reviewed, still-required commits. Conflicts stop the replay. Never choose ours/theirs blindly, or push tags/Alpha to invoke upstream workflows.

## Open acceptance gates

- Standalone Windows amd64 build and all host core tests plus selected native packages passed using Go 1.27.1 in run [46067251590](https://github.com/geliopat/Clash.Meta/actions/runs/46067251590). Engine `2732d34e4b32d5b5d1f8d36223d77b4813babaa7`, adapter `d3899829a60962c0f1fe9d8d59017529b03b984a`, core version `v1.19.34-z.1`. Artifact 15230839081 is unsigned, not a release. Full patch review and live Windows integration remain open.
- Check Go version/toolchain and upstream sing-tun dependency. The core module remains `github.com/metacubex/mihomo`.
- Validate simultaneous profile/provider replacement, duplicate outbound names and stable route identity (native tracker attribution still names chains), query attribution under singleflight and cache clearing, network-reset lifetime, and URL-test/held-pick interactions.
- Adopt native hooks on the client atomically with removal of redundant accounting/DNS/delay polling, while preserving early inbound closure, bounded event queues, route epochs, active/inactive behavior, actual resource ownership and linked lifecycle. Wire the timeout setting and native network resets. Extend IPC only compatibly.
- Client now pins this fork via a gitlink; the integration is not validated. Do not mark the stage complete until all selected patches and the integration are reviewed and tested.

## Independent Windows release infrastructure

The manual and push-validation workflow `.github/workflows/flclashz-core-release.yml` builds `FlClashCore.exe` from a pinned client commit and checks the exact engine gitlink against the reviewed `FlClashZ` history. It does not build Flutter, Helper or Zapret. The publish input defaults to false. Both workflows produce an unsigned `core-release-request` artifact only after successful tests and identity checks (manual builds require the publish input). The separate signer in `geliopat/FlClashZ`, `.github/workflows/sign-independent-core.yml`, uses the existing FlClashZ Ed25519 update signing key and publishes releases back to this repository with `flclashz-core-` tags. The core manifest has a distinct signature domain. No private signing key is needed in Clash.Meta. GitHub requires workflow_dispatch workflows on the default branch; `FlClashZ` is now the configured default (verified 2026-11-28). The independent build is confirmed; no signed production release is confirmed.

The canonical manifest signed bytes are UTF-8 lines: domain `flclashz-core-manifest-v1`, schema, product, version, mihomoVersion, engineRevision, hostRevision, ipcRevision, os, arch, name, size (decimal), sha256 (lowercase), each terminated by LF. All fields are constrained to their expected format. URL is not signed so an HTTPS mirror may serve the same authenticated bytes. The client and Helper must verify signatures before executing any candidate, including metadata probes. The client retrieval, authenticated Helper staging and journaled activation/rollback implementations now exist in `work/v1.1.5-ui-config`; the update UI and end-to-end acceptance remain open.

## Reproducible patch replay

`tools/flclashz-core-patches.txt` records the 16 network patch commits in dependency order (including the final URL-test identity and actual outbound-type fixes). `tools/replay-flclashz-core.py` prepares a separate local `candidate/` worktree from an official tag and an explicitly reviewed SHA, validates the patch order, applies the series with cherry-pick provenance, stops on conflicts, and prints the range diff. It does not advance the pristine mirror, push, build or release. Review patch redundancy before replay and update the list; infrastructure commits are separate and must be carried forward after review. No automatic promotion of a candidate.

## Release operator setup (one-time)

The infrastructure branch stays `FlClashZ`. A reviewed rebased `candidate/*` engine branch may be selected independently using the release workflow's `engine_ref` input, with an exact `engine_sha` and a host commit pinning that exact SHA. This avoids force-pushing the previous engine branch just to build a candidate. The workflow itself must be dispatched from `FlClashZ`, which is now the default branch. Neither preparation nor a build publishes anything unless `publish` is explicitly selected.

Keep the existing `UPDATE_SIGNING_KEY` secret and optional `FLCLASHZ_UPDATE_PUBLIC_KEY` public-key pin only in `geliopat/FlClashZ`; do not generate or copy a private key. In that same repository create secret `CORE_RELEASE_TOKEN` using a fine-grained GitHub personal access token restricted to `geliopat/Clash.Meta`, with Actions read, Contents read/write, and mandatory Metadata read. The signer uses this token for artifact retrieval and release publication only; the key is exposed only to the trusted signing script checked out from the client repository default branch. The current client candidate still expects `FLCLASHZ_CORE_UPDATE_PUBLIC_KEY`; at the client integration stage unify it with the existing public key. The public key is derived from the existing seed as in the app release workflow. A missing/invalid seed or an invalid/mismatched configured pin fails publication closed.

Run `python tools/check-mihomo-upstream.py` before preparing a new candidate. It reads official release tags, reports the latest stable tag and peeled commit SHA, and never updates a ref. The replay tool then fetches the chosen exact tag, verifies the SHA, and creates a separate worktree for review. Do not publish until the host gitlink and IPC contract are accepted.

## Automatic upstream synchronization and releases

`.github/workflows/flclashz-core-auto.yml` runs daily at 04:23 UTC and on manual dispatch from the default branch. It fetches the two official repositories separately, fast-forwards `main` and `FlClash` without force, verifies the exact official stable Mihomo tag, and refuses to publish if the FlClash source has changed since the reviewed pin. The pinned `mihomo-upstream` baseline remains unchanged until an explicit patch-stack review; candidate branches are separate and never overwrite `FlClashZ`. Review any new FlClash commits, update the patch series and reviewed source pin, and review equivalent upstream fixes before accepting them. Replay conflicts and empty cherry-picks fail closed.

The automatic build uses only a full, reviewed FlClashZ host adapter SHA supplied in repository variable `FLCLASHZ_AUTO_CORE_HOST_SHA`. During Git infrastructure setup leave this unset: mirror synchronization can run, but candidate building and publishing are not enabled until the adapter is accepted in the core creation stage. The workflow builds only the Windows amd64 core using the candidate engine and immutable host adapter, without editing or building the client application. Read-only build jobs run tests and verify the executable identity, then upload the unsigned release request. The signing workflow in FlClashZ polls the two trusted workflows every 30 minutes (08 and 38 minutes past the hour), accepts only successful runs on the FlClashZ engine branch, downloads the exact artifact ID, checks the file set, bounds, metadata and revision existence, and signs using the existing client key without executing the candidate. It creates a draft release in Clash.Meta, uploads both signed assets and only then publishes it as latest. Existing drafts require inspection and published versions cannot be overwritten or downgraded. Signing runs are serialized independently from the engine build runs. No Flutter, Helper, Zapret, or client release is produced. Failed sync, patch replay, dependency compatibility, tests, build, identity or signing block publication. This workflow has been added, not executed or validated end-to-end. If GitHub denies mirroring changes to upstream workflow files, review Actions token permissions; never force-push a mirror to bypass a failure.

The old `tools/flclashz-core-manifest.go` in this repository is retained as a reference only; release signing executes the trusted copy `.github/scripts/sign-core-manifest.go` from FlClashZ, never code obtained from a candidate artifact. Cross-repository token read access, seed validity and Ed25519 self-test passed in [46066252298](https://github.com/geliopat/FlClashZ/actions/runs/46066252298). Write access and production publication remain unverified. No client application build or release is necessary for independent core publication.

## Stage 2 automatic path and signing validation

Pushes to the automatic workflow or patch series trigger a non-publishing validation build with the tested adapter pin if the operator variable is unset. Replay against the identical upstream tag must reproduce the reviewed source tree (excluding the documentation-only commit); build the existing `PATCH_TIP` in that case, not a newly timestamped equivalent commit. Validation artifacts are named `auto-core-validation` and are ineligible for automatic signing/publication. Scheduled or manual automatic release requests still require the configured reviewed adapter SHA. The signer checks the GitHub artifact ZIP digest before extraction, then independently verifies the signed manifest with OpenSSL, checks the binary hash/length and tests that a tampered message is rejected. A push to the signing workflow exercises the actual successful standalone artifact from run 46067251590 without publishing; release steps are disabled for pushes. Runs [46068277172](https://github.com/geliopat/Clash.Meta/actions/runs/46068277172) and [46068316022](https://github.com/geliopat/FlClashZ/actions/runs/46068316022) were initiated; results not yet confirmed. Client code remains unchanged during these checks.

## Patch 23 — profile-scoped resource lifecycle (Z4 candidate)

- Parent: accepted Z3 branch revision `d31cb5bffce855ed7251047671c9f7012af84293`.
- Reviewed development snapshot: `e71d8befe477eac105cef5e84813e2047edd9045`; common ancestor `2732d34e4b32d5b5d1f8d36223d77b4813babaa7`.
- Replay selects exactly 25 profile-geodata, provider and HTTP-resource files. Each selected file was unchanged between the common ancestor and Z3 before replay, verified by Git blob identity. Other candidate branch changes are excluded. This commit can be replayed as a single patch; the original upstream and Z3 refs remain intact.
- Candidate only. Static tree checks are not compilation, runtime validation or acceptance. Client adapter/UI changes are separate. Verify compatibility against the Z3 transport, DNS, chain and statistics patches before enabling the capability. No workflow dispatch or publication.
