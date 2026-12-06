#!/usr/bin/env python3
"""Validate the immutable inputs and licensing constraints for Android media builds."""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any


REQUIRED_COMPONENTS = {
    "mpv",
    "ffmpeg",
    "mpv-android-buildscripts",
    "mbedtls",
    "dav1d",
    "libxml2",
    "libass",
    "freetype2",
    "fontconfig",
    "fribidi",
    "harfbuzz",
    "libunibreak",
    "libplacebo",
}
REQUIRED_SYSTEM_PACKAGES = {
    "build-essential",
    "autoconf",
    "automake",
    "libtool",
    "pkg-config",
    "ninja-build",
    "unzip",
    "wget",
    "gperf",
    "nasm",
    "git",
    "ca-certificates",
    "python3",
    "openjdk-21-jdk-headless",
    "zlib1g-dev",
    "libexpat1-dev",
    "libffi-dev",
}
REQUIRED_ABIS = {"arm64-v8a", "x86_64"}
REQUIRED_HLS_MUXERS = {"mov", "matroska", "mpegts"}
REQUIRED_FFMPEG_FLAGS = {
    "--disable-gpl",
    "--enable-version3",
    "--disable-nonfree",
    "--enable-shared",
    "--enable-mbedtls",
}
FORBIDDEN_FFMPEG_FLAGS = {"--enable-gpl", "--disable-version3", "--enable-nonfree"}
COMMIT_PATTERN = re.compile(r"^(?:[0-9a-f]{40}|[0-9a-f]{64})$")
SHA256_PATTERN = re.compile(r"^sha256:[0-9a-f]{64}$")
MINIMUM_MESON_VERSION = (1, 11, 0)


def validate(lock: Any) -> list[str]:
    errors: list[str] = []
    if not isinstance(lock, dict):
        return ["lock root must be a JSON object"]
    if lock.get("schemaVersion") != 1:
        errors.append("schemaVersion must be 1")

    container = lock.get("container")
    if not isinstance(container, dict) or not isinstance(container.get("image"), str):
        errors.append("container.image is required")
    if not isinstance(container, dict) or not isinstance(container.get("digest"), str) or not SHA256_PATTERN.fullmatch(container["digest"]):
        errors.append("container.digest must be a pinned sha256 digest")
    packages = container.get("systemPackages") if isinstance(container, dict) else None
    if not isinstance(packages, dict):
        errors.append("container.systemPackages must pin apt package versions")
        packages = {}
    for name in sorted(REQUIRED_SYSTEM_PACKAGES):
        version = packages.get(name)
        if not isinstance(version, str) or not version or version.lower() == "latest":
            errors.append(f"container.systemPackages must pin {name}")

    python_wheels = lock.get("pythonWheels")
    meson_wheel = python_wheels.get("meson") if isinstance(python_wheels, dict) else None
    if not isinstance(meson_wheel, dict):
        errors.append("pythonWheels.meson must pin the Meson wheel")
    else:
        version = meson_wheel.get("version")
        parsed_version = tuple(int(part) for part in version.split(".")) if isinstance(version, str) and re.fullmatch(r"\d+\.\d+\.\d+", version) else ()
        if parsed_version < MINIMUM_MESON_VERSION:
            errors.append("Meson 1.11.0 or newer is required by the pinned Fontconfig source")
        expected_filename = f"meson-{version}-py3-none-any.whl" if parsed_version else ""
        if meson_wheel.get("filename") != expected_filename:
            errors.append("pythonWheels.meson.filename must match its pinned version")
        if not isinstance(meson_wheel.get("url"), str) or not meson_wheel["url"].startswith("https://files.pythonhosted.org/"):
            errors.append("pythonWheels.meson.url must reference the PyPI wheel")
        if not isinstance(meson_wheel.get("sha256"), str) or not re.fullmatch(r"[0-9a-f]{64}", meson_wheel["sha256"]):
            errors.append("pythonWheels.meson.sha256 must pin the wheel checksum")

    android = lock.get("android")
    if not isinstance(android, dict) or not re.fullmatch(r"\d+\.\d+\.\d+", str(android.get("ndk", ""))):
        errors.append("android.ndk must be an explicit numeric revision")
    ndk_archive = android.get("ndkArchive") if isinstance(android, dict) else None
    if not isinstance(ndk_archive, dict) or not isinstance(ndk_archive.get("url"), str) or not ndk_archive["url"].startswith("https://"):
        errors.append("android.ndkArchive.url must be an HTTPS archive URL")
    if not isinstance(ndk_archive, dict) or not isinstance(ndk_archive.get("sha1"), str) or not re.fullmatch(r"[0-9a-f]{40}", ndk_archive["sha1"]):
        errors.append("android.ndkArchive.sha1 must pin the official NDK archive checksum")
    if not isinstance(ndk_archive, dict) or not isinstance(ndk_archive.get("size"), int) or ndk_archive["size"] <= 0:
        errors.append("android.ndkArchive.size must declare the archive byte size")
    abis = set(android.get("abis", [])) if isinstance(android, dict) and isinstance(android.get("abis"), list) else set()
    missing_abis = REQUIRED_ABIS - abis
    if missing_abis:
        errors.append(f"android.abis is missing: {', '.join(sorted(missing_abis))}")
    if isinstance(android, dict) and android.get("sdkPlatform") != 36:
        errors.append("android.sdkPlatform must be pinned to 36")
    if not isinstance(android, dict) or not re.fullmatch(r"\d+\.\d+\.\d+", str(android.get("buildTools", ""))):
        errors.append("android.buildTools must be an explicit numeric revision")
    command_line_tools = android.get("commandLineTools") if isinstance(android, dict) else None
    if not isinstance(command_line_tools, dict) or not re.fullmatch(r"\d+", str(command_line_tools.get("revision", ""))):
        errors.append("android.commandLineTools.revision is required")
    if not isinstance(command_line_tools, dict) or not isinstance(command_line_tools.get("sha256"), str) or not re.fullmatch(r"[0-9a-f]{64}", command_line_tools["sha256"]):
        errors.append("android.commandLineTools.sha256 must pin the downloaded archive")

    components = lock.get("components")
    if not isinstance(components, list):
        errors.append("components must be a list")
        components = []
    by_name: dict[str, dict[str, Any]] = {}
    for component in components:
        if not isinstance(component, dict) or not isinstance(component.get("name"), str):
            errors.append("each component requires a name")
            continue
        name = component["name"]
        if name in by_name:
            errors.append(f"duplicate component: {name}")
            continue
        by_name[name] = component
        if not isinstance(component.get("url"), str) or not component["url"].startswith("https://"):
            errors.append(f"component {name} must use an HTTPS source URL")
        if not isinstance(component.get("ref"), str) or not component["ref"].strip():
            errors.append(f"component {name} requires an auditable source ref")
        commit = component.get("commit")
        if not isinstance(commit, str) or not COMMIT_PATTERN.fullmatch(commit):
            errors.append(f"component {name} must have an immutable commit SHA")

    for name in sorted(REQUIRED_COMPONENTS - by_name.keys()):
        errors.append(f"missing pinned transitive component: {name}")

    configuration = lock.get("configuration")
    if not isinstance(configuration, dict):
        errors.append("configuration is required")
        configuration = {}
    mpv_flags = configuration.get("mpv", [])
    if not isinstance(mpv_flags, list) or "-Dgpl=false" not in mpv_flags:
        errors.append("mpv configuration must include -Dgpl=false")

    ffmpeg_flags = configuration.get("ffmpeg", [])
    if not isinstance(ffmpeg_flags, list):
        errors.append("ffmpeg configuration must be a list of flags")
        ffmpeg_flags = []
    forbidden = FORBIDDEN_FFMPEG_FLAGS.intersection(ffmpeg_flags)
    if forbidden:
        errors.append(f"FFmpeg policy forbids GPL/nonfree or contradictory license flags: {', '.join(sorted(forbidden))}")
    missing_flags = REQUIRED_FFMPEG_FLAGS - set(ffmpeg_flags)
    if missing_flags:
        errors.append(f"FFmpeg configuration is missing: {', '.join(sorted(missing_flags))}")

    licensing = lock.get("licensing")
    if not isinstance(licensing, dict):
        errors.append("licensing must declare the FFmpeg output license and rationale")
        licensing = {}
    if "--enable-version3" in ffmpeg_flags and licensing.get("ffmpeg") != "LGPL-3.0-or-later":
        errors.append("FFmpeg with mbedTLS 3 and GPL disabled must declare LGPL-3.0-or-later")
    if not isinstance(licensing.get("reason"), str) or not licensing["reason"].strip():
        errors.append("licensing.reason must explain the FFmpeg license upgrade")

    muxers = configuration.get("hlsMuxers", [])
    if not isinstance(muxers, list):
        errors.append("configuration.hlsMuxers must be a list")
        muxers = []
    for muxer in sorted(REQUIRED_HLS_MUXERS - set(muxers)):
        errors.append(f"HLS remux configuration is missing muxer: {muxer}")
    return errors


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--lock", type=Path, required=True, help="path to media lock JSON")
    args = parser.parse_args()
    try:
        lock = json.loads(args.lock.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        print(f"cannot read media lock: {error}", file=sys.stderr)
        return 2

    errors = validate(lock)
    if errors:
        print("media lock validation failed:", file=sys.stderr)
        for error in errors:
            print(f"- {error}", file=sys.stderr)
        return 1
    print("media lock is structurally complete and satisfies the configured license/ABI policy")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
