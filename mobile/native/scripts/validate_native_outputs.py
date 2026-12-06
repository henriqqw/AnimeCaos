#!/usr/bin/env python3
"""Check ELF architecture and 16 KB PT_LOAD alignment of native Android libraries."""

from __future__ import annotations

import argparse
import json
import re
import subprocess
import sys
from pathlib import Path


EXPECTED_MACHINES = {
    "arm64-v8a": "AArch64",
    "x86_64": "Advanced Micro Devices X86-64",
}
MINIMUM_LOAD_ALIGNMENT = 0x4000


def validate_elf_text(header: str, program_headers: str, abi: str) -> list[int]:
    expected_machine = EXPECTED_MACHINES.get(abi)
    if expected_machine is None:
        raise ValueError(f"unsupported Android ABI: {abi}")
    class_match = re.search(r"^Class:\s*(\S+)", header, re.MULTILINE)
    machine_match = re.search(r"^Machine:\s*(.+?)\s*$", header, re.MULTILINE)
    if class_match is None or class_match.group(1) != "ELF64":
        raise ValueError("native library is not ELF64")
    if machine_match is None or machine_match.group(1) != expected_machine:
        actual = machine_match.group(1) if machine_match else "missing"
        raise ValueError(f"ELF machine {actual!r} does not match ABI {abi} ({expected_machine})")

    alignments: list[int] = []
    for line in program_headers.splitlines():
        fields = line.split()
        if fields and fields[0] == "LOAD":
            try:
                alignment = int(fields[-1], 16)
            except (IndexError, ValueError) as error:
                raise ValueError(f"cannot parse PT_LOAD alignment: {line}") from error
            alignments.append(alignment)
    if not alignments:
        raise ValueError("ELF has no PT_LOAD segments")
    if any(value < MINIMUM_LOAD_ALIGNMENT for value in alignments):
        raise ValueError(f"PT_LOAD alignment is below 16 KB: {[hex(value) for value in alignments]}")
    return alignments


def inspect_file(readelf: str, path: Path, abi: str) -> dict[str, object]:
    header = subprocess.check_output([readelf, "-hW", str(path)], text=True)
    program_headers = subprocess.check_output([readelf, "-lW", str(path)], text=True)
    alignments = validate_elf_text(header, program_headers, abi)
    machine = EXPECTED_MACHINES[abi]
    return {
        "file": path.name,
        "abi": abi,
        "machine": machine,
        "class": "ELF64",
        "loadAlignments": [hex(value) for value in alignments],
    }


def validate_directory(directory: Path, readelf: str, abi: str) -> list[dict[str, object]]:
    if not directory.is_dir():
        raise ValueError(f"ABI library directory does not exist: {directory}")
    libmpv = directory / "libmpv.so"
    if not libmpv.is_file():
        raise ValueError(f"libmpv.so is missing for {abi}")
    entries = sorted(path for path in directory.glob("*.so*") if path.is_file())
    physical_files = sorted({path.resolve() for path in entries})
    if not physical_files:
        raise ValueError(f"no shared libraries found for {abi}")
    return [inspect_file(readelf, path, abi) for path in physical_files]


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--directory", type=Path, required=True, help="directory containing one ABI's .so files")
    parser.add_argument("--abi", required=True, choices=sorted(EXPECTED_MACHINES))
    parser.add_argument("--readelf", default="readelf", help="readelf executable to use")
    parser.add_argument("--report", type=Path, help="optional JSON report path")
    args = parser.parse_args()
    try:
        report = validate_directory(args.directory, args.readelf, args.abi)
    except (OSError, subprocess.CalledProcessError, ValueError) as error:
        print(f"native output validation failed: {error}", file=sys.stderr)
        return 1
    rendered = json.dumps(report, indent=2, sort_keys=True)
    if args.report:
        args.report.write_text(rendered + "\n", encoding="utf-8")
    print(rendered)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
