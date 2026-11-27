#!/usr/bin/env python3
"""Report the newest official stable Mihomo tag and its exact commit.

This is a read-only check: no fetch into the repository, no push or build.
"""
import re
import subprocess

UPSTREAM = "https://github.com/MetaCubeX/mihomo.git"
PATTERN = re.compile(r"refs/tags/v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(\^\{\})?$")


def main():
    output = subprocess.check_output(
        ["git", "ls-remote", "--tags", UPSTREAM], text=True,
    )
    tags = {}
    for line in output.splitlines():
        fields = line.split("\t", 1)
        if len(fields) != 2:
            continue
        sha, ref = fields
        match = PATTERN.fullmatch(ref)
        if not match or not re.fullmatch(r"[0-9a-f]{40}", sha):
            continue
        version = tuple(int(match.group(i)) for i in (1, 2, 3))
        peeled = bool(match.group(4))
        # Annotated tags use the peeled commit rather than the tag object.
        if peeled or version not in tags:
            tags[version] = (sha, peeled)
    if not tags:
        raise SystemExit("No official stable Mihomo tags found")
    version = max(tags)
    tag = "v" + ".".join(map(str, version))
    sha, _ = tags[version]
    print(f"Latest official stable: {tag}")
    print(f"Reviewed candidate input: --tag {tag} --upstream-sha {sha}")
    print("No branch, file, workflow or release changed.")


if __name__ == "__main__":
    main()
