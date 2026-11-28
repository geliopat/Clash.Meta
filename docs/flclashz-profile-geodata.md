# Patch 23 — isolated profile geodata (candidate)

This commit introduces only the native path foundation. No host or UI is
wired yet. The existing 22-patch engine tip remains untouched.

- The host resolves the actual effective geox-url entries before any native
  geodata initialization. Preserve explicit subscription URLs; missing entries
  use the normal client/default values, not another profile's files.
- Freeze the profile identity and effective URLs for the life of the core
  process. Profile or source changes need a coordinated process replacement,
  since Mihomo keeps global matcher caches and mapped IP/ASN readers. A live
  mutation of the global data path is not supported.
- Store each of GeoIP DAT, GeoSite DAT, MMDB and ASN under
  profiles/geodata/<profile-id>/<kind>/<SHA256-of-effective-URL>/<filename>.
  A source change invalidates only the corresponding file. No implicit
  fallback or copying from shared files. Native loaders and updaters resolve
  the same path. BundleMRS and unrelated assets remain unchanged.
- When starting or applying a profile, expose the confirmed effective
  geodata-mode (after overrides/scripts), not merely the selected profile
  or global settings. Profile information displays GeoIP DAT for true or
  MMDB for false, together with GeoSite and ASN. Do not show both IP formats.
  Before confirmation, display an unknown/loading state rather than a guess.
- Application Settings / Resources updates original shared geo files from
  the application's configured sources, independently of the active
  profile. Keep existing app-managed icons, scripts and rule providers.
  Shared-file updates do not reload scoped readers or count as profile updates.
- Profile information updates its HTTP external proxy/rule providers and
  its own GeoSite, ASN and the selected IP format. File-only providers are
  not treated as remote downloads. Never substitute a different profile's
  resources or update an unrelated live profile.
- The existing host staging, certificate and validation policy remains
  authoritative (especially Windows mmap and .pending files). The automatic
  updater must observe the same profile mode, scope and URL identity.
- Remaining: host initialization, rollback on failed startup, exact applied
  mode/identity IPC contract, updater and UI wiring, deletion cleanup, native
  loader and Windows lifecycle/integration tests. Do not publish or promote
  the patch until all acceptance gates pass. Do not alter previous release
  workflow evidence or trigger files.
