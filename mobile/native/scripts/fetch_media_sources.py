#!/usr/bin/env python3
"""Fetch source repositories at the exact commits in media.lock.json."""

from __future__ import annotations

import argparse
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path
from typing import Any

from validate_media_lock import validate


COMMIT_PATTERN = re.compile(r"^(?:[0-9a-f]{40}|[0-9a-f]{64})$")
NAME_PATTERN = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]*$")


def _run(args: list[str], cwd: Path | None = None) -> str:
    result = subprocess.run(args, cwd=cwd, capture_output=True, text=True, check=False)
    if result.returncode != 0:
        detail = result.stderr.strip() or result.stdout.strip()
        raise RuntimeError(f"command failed ({result.returncode}): {' '.join(args)}: {detail}")
    return result.stdout.strip()


def _head(path: Path) -> str:
    return _run(["git", "-C", str(path), "rev-parse", "HEAD"])


def _update_submodules(path: Path) -> None:
    _run(["git", "-C", str(path), "submodule", "update", "--init", "--recursive"])
    status = _run(["git", "-C", str(path), "submodule", "status", "--recursive"])
    unresolved = [line for line in status.splitlines() if line and line[0] in "-+U"]
    if unresolved:
        raise RuntimeError("submodule revisions differ from locked gitlinks: " + "; ".join(unresolved))


def checkout_source(component: dict[str, Any], destination: Path) -> None:
    name = component.get("name")
    url = component.get("url")
    commit = component.get("commit")
    submodules = component.get("submodules", "none")
    if not isinstance(name, str) or not NAME_PATTERN.fullmatch(name):
        raise RuntimeError("invalid component name in media lock")
    if not isinstance(url, str) or not url:
        raise RuntimeError(f"source URL missing for {name}")
    if not isinstance(commit, str) or not COMMIT_PATTERN.fullmatch(commit):
        raise RuntimeError(f"immutable commit is missing for {name}")
    if submodules not in ("none", "recursive"):
        raise RuntimeError(f"invalid submodule policy for {name}: {submodules}")

    destination = destination.resolve()
    if destination.exists():
        actual = _head(destination)
        if actual != commit:
            raise RuntimeError(f"existing checkout for {name} does not match lock: {actual} != {commit}")
        if submodules == "recursive":
            _update_submodules(destination)
        return

    destination.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix=f".{name}-", dir=destination.parent) as temp:
        staged = Path(temp) / "checkout"
        staged.mkdir()
        _run(["git", "init", "--quiet", str(staged)])
        _run(["git", "-C", str(staged), "remote", "add", "origin", url])
        _run(["git", "-C", str(staged), "fetch", "--quiet", "--depth=1", "origin", commit])
        _run(["git", "-C", str(staged), "checkout", "--quiet", "--detach", "FETCH_HEAD"])
        actual = _head(staged)
        if actual != commit:
            raise RuntimeError(f"fetched commit for {name} does not match lock: {actual} != {commit}")
        if submodules == "recursive":
            _update_submodules(staged)
        os.replace(staged, destination)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--lock", type=Path, required=True, help="path to media lock JSON")
    parser.add_argument("--destination", type=Path, required=True, help="directory for locked source checkouts")
    args = parser.parse_args()
    try:
        import json

        lock = json.loads(args.lock.read_text(encoding="utf-8"))
        errors = validate(lock)
        if errors:
            raise RuntimeError("invalid media lock: " + "; ".join(errors))
        for component in lock["components"]:
            destination = args.destination / component["name"]
            checkout_source(component, destination)
            print(f"{component['name']}: {component['commit']}")
    except (OSError, RuntimeError, ValueError) as error:
        print(f"media source fetch failed: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
