#!/usr/bin/env python3
"""Prepare a local candidate from an exact authentic Mihomo tag and patch series.

Never pushes, dispatches a workflow, builds, or changes the existing branch.
Conflicts leave the new worktree in place for explicit review.
"""
import argparse
from pathlib import Path
import re
import subprocess

SHA = re.compile(r"[0-9a-f]{40}")
TAG = re.compile(r"v[0-9]+\.[0-9]+\.[0-9]+")
UPSTREAM = "https://github.com/MetaCubeX/mihomo.git"


def git(cwd, *args):
    return subprocess.check_output(["git", "-C", str(cwd), *args], text=True).strip()


def run(cwd, *args):
    subprocess.run(["git", "-C", str(cwd), *args], check=True)


def ancestor(cwd, parent, child):
    return subprocess.run(["git", "-C", str(cwd), "merge-base", "--is-ancestor", parent, child]).returncode == 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tag", required=True)
    parser.add_argument("--upstream-sha", required=True)
    parser.add_argument("--branch", required=True, help="new candidate branch")
    parser.add_argument("--worktree", required=True, type=Path)
    parser.add_argument("--old-base", required=True)
    parser.add_argument("--old-tip", required=True)
    parser.add_argument("--series", type=Path, default=Path(__file__).with_name("flclashz-core-patches.txt"))
    args = parser.parse_args()
    root = Path(git(Path.cwd(), "rev-parse", "--show-toplevel"))
    if not TAG.fullmatch(args.tag) or any(not SHA.fullmatch(x) for x in (args.upstream_sha, args.old_base, args.old_tip)):
        parser.error("require an exact upstream release tag and full lowercase SHA values")
    if not args.branch.startswith("candidate/"):
        parser.error("candidate branch must begin with candidate/")
    run(root, "check-ref-format", "--branch", args.branch)
    if not ancestor(root, args.old_base, args.old_tip):
        parser.error("old base is not an ancestor of old tip")
    commits = []
    previous = args.old_base
    for line in args.series.read_text(encoding="utf-8").splitlines():
        value = line.partition("#")[0].strip()
        if not value:
            continue
        if not SHA.fullmatch(value) or value == previous or not ancestor(root, previous, value) or not ancestor(root, value, args.old_tip):
            parser.error("invalid or unordered patch: " + value)
        if len(git(root, "rev-list", "--parents", "-n", "1", value).split()) != 2:
            parser.error("merge commits are not supported in the patch series")
        commits.append(value)
        previous = value
    if not commits:
        parser.error("empty patch series")
    worktree = args.worktree.resolve()
    if worktree.exists():
        parser.error("worktree must not already exist")
    # A direct fetch from the official repository avoids an untrusted local tag.
    run(root, "fetch", "--no-tags", UPSTREAM, "refs/tags/" + args.tag)
    actual = git(root, "rev-parse", "FETCH_HEAD^{commit}")
    if actual != args.upstream_sha:
        parser.error("upstream tag does not match the reviewed SHA")
    run(root, "worktree", "add", "-b", args.branch, str(worktree), actual)
    try:
        for patch in commits:
            run(worktree, "cherry-pick", "-x", patch)
        run(worktree, "diff", "--check", actual, "HEAD")
        run(worktree, "range-diff", args.old_base + ".." + args.old_tip, actual + "..HEAD")
    except subprocess.CalledProcessError:
        print("Candidate retained at", worktree, "- resolve or abort the cherry-pick explicitly.")
        raise
    print("Candidate:", git(worktree, "rev-parse", "HEAD"))
    print("Static review required. No push, build or release performed.")
    print("Preserve and separately review infrastructure commits before promoting the candidate.")


if __name__ == "__main__":
    main()
