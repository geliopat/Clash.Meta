# Patch 23 — isolated profile geodata (candidate)

This commit introduces only the native path foundation. No host or UI is
wired yet. The existing 22-patch engine tip remains untouched.

- The host passes only explicit subscription geox-url entries to the path
  scope before any native geodata initialization. Missing entries use the
  original shared application files and their configured sources. Never
  create private copies of inherited resources.
- Freeze the profile identity and effective URLs for the life of the core
  process. Profile or source changes need a coordinated process replacement,
  since Mihomo keeps global matcher caches and mapped IP/ASN readers. A live
  mutation of the global data path is not supported.
- Store only explicitly supplied, mode-eligible resources under
  profiles/geodata/<profile-id>/<kind>/<SHA256-of-explicit-URL>/<filename>.
  A source change invalidates only the corresponding file. No fallback from
  a failed explicit resource to a shared file. Unspecified resources resolve
  to the originals; inactive IP formats are not assigned private paths.
  Native loaders and updaters resolve the same path. BundleMRS and unrelated
  assets remain unchanged.
- When starting or applying a profile, expose the confirmed effective
  geodata-mode (after overrides/scripts), not merely the selected profile
  or global settings. Profile information displays only explicitly supplied
  resources: GeoIP DAT for true or MMDB for false, and GeoSite/ASN when their
  URLs are supplied. Do not show both IP formats or inherited files here.
  Before confirmation, display an unknown/loading state rather than a guess.
- Application Settings / Resources updates original shared geo files from
  the application's configured sources, independently of the active
  profile. Keep existing app-managed icons, scripts and rule providers.
  Shared-file updates do not reload private scoped readers or count as
  profile updates. If an active profile inherits a shared resource, respect
  Windows mapped-file staging and apply the change safely.
- Profile information supports individual updates and update-all for its
  private geodata and HTTP external proxy/rule providers. Manual and scheduled
  subscription refreshes also refresh these resources only for the applied
  active profile. An inactive profile may refresh its subscription metadata
  and YAML, but its own resources are not downloaded until it is selected
  and applied. At start and selection, check its resources regardless of
  the previous check time; coalesce concurrent requests with the existing
  native timers. Never switch profiles just to download resources. File-only
  providers are not treated as remote downloads. Reuse Mihomo's native
  HTTPVehicle, ETag/hash comparison and Fetcher machinery where possible.
  Conditional GET skips bodies on 304; if the server does not supply usable
  validators, downloading for hash comparison is unavoidable. Do not replace
  unchanged file contents or rebuild parsed providers unnecessarily.
- The existing host staging, certificate and validation policy remains
  authoritative (especially Windows mmap and .pending files). The automatic
  updater must observe the same profile mode, scope and URL identity.
  The bounded HTTPVehicle.ReadWithRequest API reuses native ETag/hash
  handling with host-supplied HTTP/TLS policy, rejecting oversized bodies
  instead of truncating them. Host integration is still pending.
- Remaining: host initialization, rollback on failed startup, exact applied
  mode/identity IPC contract, updater and UI wiring, deletion cleanup, native
  loader and Windows lifecycle/integration tests. Do not publish or promote
  the patch until all acceptance gates pass. Do not alter previous release
  workflow evidence or trigger files.

## Bootstrap and routing audit

- Scoped native initialization stages a bounded HTTP 200 response beside the destination, checks its length and format using the standard DAT loader or MaxMind verifier, syncs it and replaces only after validation. Failed repair preserves the previous bytes. Existing valid files do not download again. The legacy unscoped initialization path is unchanged.
- The first config parse can require geo rules before the INNER transport is initialized; the existing bootstrap fallback is retained and explicitly logged. A subsequent INNER connection failure must not trigger a direct dial. Scoped HTTPVehicle reads for native external providers opt into required INNER routing (including their configured special proxy). DIRECT selected by Mihomo rules remains legitimate.
- New bootstrap and routing regression tests are present; no test execution or release promotion. Host scoped refresh requests must also opt into the strict transport with their existing TLS policy. Physical Windows tests, cache bootstrap and applied routing still need verification.

## Scoped provider Fetcher audit

- HTTP provider Update calls on the same scoped native Fetcher coalesce while a read is in flight and share its value, unchanged flag and error. Independent later refreshes still check the source. Cached initial loads defer the native periodic check for one interval; a recent explicit success moves the periodic deadline. Failed checks keep native backoff.
- Unchanged scoped HTTP resources no longer touch file modification time. Changed data is parsed before staged, synced replacement. Positive HTTP size limits reject oversized responses instead of accepting truncated data. Legacy unscoped write and timer policies remain unchanged.
- Retired native providers are closed before configuration replacement and shutdown; cancellation and the install fence prevent late responses from overwriting a new instance's cache after retirement. Existing instances reused by a config are not closed. Tests cover overlap, error sharing, delayed response cancellation, staged writes and instance retirement. No compilation or test execution.
- Remaining gates: review host provider request identity and path aliasing, HTTP metadata callback lifecycle, cache behavior on real Windows, and integration of timer/selection results. A sequential client refresh immediately after a missing-file native initialization may still issue a conditional request; this is not claimed eliminated.

## Provider cache conflicts and deferred acceptance

Scoped parsing checks native Rule and Proxy provider cache paths without changing the configured paths. Existing ancestor aliases and physical file identity are compared; a collision involving an HTTP provider rejects the config, even if the sources are intentionally identical. File-only sharing is left compatible. This is an admission check, not a sandbox against concurrent filesystem changes or aliases introduced later. Scoped Fetcher defers HTTP metadata and ETag publication until the parsed payload has been accepted and installation has succeeded. A canceled or replaced provider cannot publish its result. Regression tests added; Windows path behavior and builds remain unverified.

## Post-replay static audit

Scoped HTTP side-loads serialize against a remote read and installation. Partial HTTP 206 and mismatched Content-Length are refused before deferred provider acceptance; write failure counts toward backoff. Native types and API names were compared against Z3 source; tests and builds not executed. The finalized candidate remains one commit on the same Z3 parent.

Scoped HTTP provider validators and quota metadata now include the profile, path, URL, proxy and explicit request headers in a hashed identity. A caller-supplied conditional header cannot bypass the hash-backed validator. Existing legacy and host geodata validator behavior is unchanged. Regression tests added; execution pending.
