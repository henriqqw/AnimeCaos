#!/usr/bin/env python3
"""Normalize line endings in text build inputs copied from Windows checkouts."""

from __future__ import annotations

import argparse
import os
import sys
import tempfile
from pathlib import Path


TEXT_FILENAMES = {
    "configure",
    "config.sub",
    "config.guess",
    "bootstrap",
    "VERSION",
    "RELEASE",
    "RELEASEVERSION",
    "ArabicShaping.txt",
    "BidiMirroring.txt",
    "BidiBrackets.txt",
    "UnicodeData.txt",
}
TEXT_SUFFIXES = {".sh", ".py", ".c", ".h", ".inc", ".S", ".asm", ".mak", ".mk", ".list", ".in", ".ac", ".am", ".m4"}


def normalize_tree(root: Path) -> int:
    root = root.resolve()
    if not root.is_dir():
        raise ValueError(f"script source directory does not exist: {root}")
    changed = 0
    for path in root.rglob("*"):
        if path.is_symlink() or not path.is_file() or (path.suffix not in TEXT_SUFFIXES and path.name not in TEXT_FILENAMES):
            continue
        try:
            content = path.read_bytes()
        except OSError as error:
            raise RuntimeError(f"cannot read script file {path}: {error}") from error
        if b"\x00" in content or b"\r\n" not in content:
            continue
        normalized = content.replace(b"\r\n", b"\n")
        descriptor, temporary = tempfile.mkstemp(prefix=f".{path.name}-", dir=path.parent)
        try:
            with os.fdopen(descriptor, "wb") as output:
                output.write(normalized)
            path_mode = path.stat().st_mode
            os.chmod(temporary, path_mode)
            os.replace(temporary, path)
        except OSError:
            try:
                os.unlink(temporary)
            except OSError:
                pass
            raise
        changed += 1
    return changed


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True, help="staged source root")
    args = parser.parse_args()
    try:
        count = normalize_tree(args.root)
    except (OSError, RuntimeError, ValueError) as error:
        print(f"script line-ending normalization failed: {error}", file=sys.stderr)
        return 1
    print(f"normalized CRLF in {count} script files")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
