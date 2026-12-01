#!/usr/bin/env python3
"""Wrapper around `docker buildx build` with shared-builder bootstrap retries."""

import os
import random
import re
import subprocess
import sys
import time

DEFAULT_BUILDER = "ci-${PROJECT_NAME}-${GITHUB_JOB}"
DEFAULT_MAX_RETRIES = 5


def interpolate(tmpl: str, fallback: dict[str, str] | None = None) -> str:
    fallback = fallback or {}

    def _replace(m: re.Match):
        key = m.group(1)
        return os.getenv(key) or fallback.get(key) or ""

    return re.sub(r"\$\{(\w+)\}", _replace, tmpl)


def error(message: str):
    print(message, file=sys.stderr, flush=True)


def docker(*args: str, hide: bool = False) -> int:
    """Run a docker command, streaming stdout/stderr directly to the current process."""
    stdout = subprocess.DEVNULL if hide else None
    stderr = subprocess.DEVNULL if hide else None
    return subprocess.run(["docker", *args], check=False, stdout=stdout, stderr=stderr).returncode


def ensure_builder_instance(builder_name: str) -> None:
    """Create the Buildx docker-container instance if it does not exist yet."""
    if docker("buildx", "inspect", builder_name, hide=True) == 0:
        return

    # Ignore create failures here; another concurrent job may have created it,
    # and the subsequent `inspect --bootstrap` will surface any real error.
    docker(
        "buildx",
        "create",
        "--name",
        builder_name,
        "--node",
        builder_name,
        "--driver",
        "docker-container",
    )


def compute_retry_delay(retry_index: int) -> float:
    """Return an equal-jitter backoff delay in seconds for 0-based retry_index."""
    base = min(16.0, 2.0 * (2**retry_index))
    return (base / 2.0) + random.uniform(0.0, base / 2.0)


def bootstrap(name: str, max_retries: int) -> int:
    """Ensure the Buildx builder container is bootstrapped, retrying with jitter."""
    last_rc = 1
    for attempt in range(max_retries + 1):
        ensure_builder_instance(name)
        rc = docker("buildx", "inspect", "--bootstrap", name)
        if rc == 0:
            return 0

        last_rc = rc
        if attempt < max_retries:
            delay = compute_retry_delay(attempt)
            error(
                f"buildx bootstrap failed (exit {last_rc}); retry {attempt + 1}/{max_retries} in {delay:.2f}s...",
            )
            time.sleep(delay)

    error(
        f"buildx bootstrap failed after {max_retries} retries (exit {last_rc})",
    )
    return last_rc


def main(args: list[str]) -> int:
    """Bootstrap the shared Buildx builder and run `docker buildx build`."""
    project_name = os.getenv("GITHUB_REPOSITORY") or "default"
    fallback = {
        "PROJECT_NAME": project_name.replace("/", "-"),
        "GITHUB_JOB": "local",
    }

    max_retries = os.getenv("BUILDX_MAX_RETRIES") or DEFAULT_MAX_RETRIES
    max_retries = max(0, int(max_retries))

    builder_name = interpolate(os.getenv("BUILDX_BUILDER") or DEFAULT_BUILDER, fallback)
    if (rc := bootstrap(builder_name, max_retries)) != 0:
        return rc

    return docker("buildx", "build", "--builder", builder_name, *args)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
