# Release notes

Maintain one Markdown file per public release tag in this directory. Review against the exact released source and the preceding released version; distinguish engine patches from adapter changes. Include user-facing changes, fixes, compatibility and known limitations. Preserve original build provenance and validation links.

For an existing published tag, the maintainer can update only its description using `gh release edit <tag> --repo geliopat/Clash.Meta --notes-file docs/release-notes/<tag>.md`. Do not recreate releases or replace tags/assets. For new releases use the matching notes file as the release body and verify that the public exact-tag API returns it. Do not publish unverified changes.
