#!/usr/bin/env python3
"""Bump VERSION, commit the change, and create a lightweight git tag."""

import argparse
import re
import shlex
import subprocess
import sys
from pathlib import Path

SEMVER_RE = re.compile(
    r"^(?P<major>0|[1-9]\d*)\.(?P<minor>0|[1-9]\d*)\.(?P<patch>0|[1-9]\d*)"
    r"(?:-(?P<prerelease>(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?"
    r"(?:\+(?P<build>[0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$"
)

DEFAULT_VERSION_FILE = Path(__file__).resolve().parent.parent / "VERSION"


def parse_semver(version: str) -> re.Match[str]:
    match = SEMVER_RE.fullmatch(version)
    if match is None:
        raise ValueError(f"invalid SemVer version: {version!r}")
    return match


def resolve_target_version(current: str, target: str) -> str:
    if target in {"major", "minor", "patch"}:
        match = parse_semver(current)
        major = int(match.group("major"))
        minor = int(match.group("minor"))
        patch = int(match.group("patch"))
        if target == "major":
            return f"{major + 1}.0.0"
        if target == "minor":
            return f"{major}.{minor + 1}.0"
        return f"{major}.{minor}.{patch + 1}"

    normalized = target.removeprefix("v")
    parse_semver(normalized)
    return normalized


def run_git(
    args: list[str],
    *,
    cwd: Path,
    check: bool = True,
) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        ["git", *args],
        cwd=cwd,
        capture_output=True,
        text=True,
        check=check,
    )


def format_git_error(exc: subprocess.CalledProcessError) -> str:
    detail = (exc.stderr or exc.stdout or "").strip()
    if detail:
        return detail
    return f"git exited with code {exc.returncode}"


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "version",
        help="Target SemVer version (e.g. 1.2.3 or v1.2.3), or bump kind (major, minor, patch)",
    )
    parser.add_argument(
        "-f",
        "--file",
        type=Path,
        default=DEFAULT_VERSION_FILE,
        help="Path to VERSION file (default: %(default)s)",
    )
    parser.add_argument(
        "-n",
        "--dry-run",
        action="store_true",
        help="Show planned changes without modifying VERSION or git state",
    )
    args = parser.parse_args()

    version_file: Path = args.file.resolve()
    if not version_file.is_file():
        print(f"error: version file not found: {version_file}", file=sys.stderr)
        return 1

    original_text = version_file.read_text(encoding="utf-8")
    current = original_text.strip()
    try:
        new_version = resolve_target_version(current, args.version.strip())
    except ValueError as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1

    try:
        repo_root = Path(run_git(["rev-parse", "--show-toplevel"], cwd=version_file.parent).stdout.strip())
    except FileNotFoundError:
        print("error: git not found in PATH", file=sys.stderr)
        return 1
    except subprocess.CalledProcessError as exc:
        print(f"error: not inside a git repository: {format_git_error(exc)}", file=sys.stderr)
        return 1

    try:
        status = run_git(["status", "--porcelain"], cwd=repo_root).stdout
    except subprocess.CalledProcessError as exc:
        print(f"error: failed to check git status: {format_git_error(exc)}", file=sys.stderr)
        return 1

    if status.strip():
        print("error: git working tree is not clean; commit or stash changes first", file=sys.stderr)
        return 1

    branch_proc = run_git(["symbolic-ref", "--short", "HEAD"], cwd=repo_root, check=False)
    if branch_proc.returncode != 0:
        print("error: detached HEAD; checkout a branch before bumping", file=sys.stderr)
        return 1
    branch = branch_proc.stdout.strip()

    if new_version == current:
        print(f"version unchanged: {current}")
        return 0

    tag = f"v{new_version}"
    tag_check = run_git(["rev-parse", "--verify", "--quiet", f"refs/tags/{tag}"], cwd=repo_root, check=False)
    if tag_check.returncode == 0:
        print(f"error: git tag already exists: {tag}", file=sys.stderr)
        return 1

    remote_proc = run_git(["config", f"branch.{branch}.remote"], cwd=repo_root, check=False)
    remote = remote_proc.stdout.strip() if remote_proc.returncode == 0 and remote_proc.stdout.strip() else "origin"

    commit_msg = f"chore: bump version to {tag}"
    push_cmd = shlex.join(["git", "push", remote, branch, tag])

    if args.dry_run:
        print(f"[dry-run] {current} -> {new_version} ({version_file.name})")
        print(f"[dry-run] commit: {commit_msg}")
        print(f"[dry-run] tag: {tag}")
        print()
        print("Push command:")
        print(f"  {push_cmd}")
        return 0

    rel_version_file = version_file.relative_to(repo_root)
    with version_file.open("w", encoding="utf-8", newline="\n") as fh:
        fh.write(f"{new_version}\n")

    try:
        run_git(["add", "--", str(rel_version_file)], cwd=repo_root)
        run_git(["commit", "-m", commit_msg], cwd=repo_root)
    except subprocess.CalledProcessError as exc:
        with version_file.open("w", encoding="utf-8", newline="") as fh:
            fh.write(original_text)
        run_git(["reset", "--", str(rel_version_file)], cwd=repo_root, check=False)
        print(f"error: failed to commit version bump: {format_git_error(exc)}", file=sys.stderr)
        return 1

    try:
        run_git(["tag", tag], cwd=repo_root)
    except subprocess.CalledProcessError as exc:
        print(f"error: committed bump but failed to create tag {tag}: {format_git_error(exc)}", file=sys.stderr)
        return 1

    print(f"{current} -> {new_version} ({version_file.name})")
    print(f"committed: {commit_msg}")
    print(f"tagged: {tag}")
    print()
    print("Push when ready:")
    print(f"  {push_cmd}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
