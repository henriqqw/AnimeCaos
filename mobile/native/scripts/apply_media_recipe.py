#!/usr/bin/env python3
"""Apply the reviewed Android/non-GPL media policy to the locked upstream scripts."""

from __future__ import annotations

import argparse
import json
import subprocess
import sys
from pathlib import Path
from typing import Iterable

from validate_media_lock import validate


REPLACEMENTS: dict[str, tuple[tuple[str, str], ...]] = {
    "include/depinfo.sh": (
        ("v_ndk=r30\n", "v_ndk=r29\n"),
        ("v_ndk_n=30.0.16248370\n", "v_ndk_n=29.0.14206865\n"),
        ("dep_mpv=(ffmpeg libass lua libplacebo curl)\n", "dep_mpv=(ffmpeg libass libplacebo)\n"),
    ),
    "buildall.sh": (("\tlocal apilvl=23\n", "\tlocal apilvl=26\n"),),
    "scripts/ffmpeg.sh": (
        (
            "\t--enable-{jni,mediacodec,mbedtls,libdav1d,libxml2} --disable-vulkan\n",
            "\t--enable-jni --enable-mediacodec --enable-mbedtls --enable-libdav1d --enable-libxml2 --disable-vulkan\n",
        ),
        (
            "\t--disable-static --enable-shared --enable-{gpl,version3}\n",
            "\t--disable-gpl --enable-version3 --disable-nonfree --disable-static --enable-shared\n",
        ),
        ("\t--enable-encoder=mjpeg,png\n", ""),
    ),
    "scripts/mpv.sh": (
        (
            "\t-Diconv=disabled -D{lua,libcurl}=enabled \\\n",
            "\t-Diconv=disabled -Dgpl=false -Dlibass=enabled -Dlibplacebo=enabled \\\n\t-Dlua=disabled -Dlibcurl=disabled \\\n",
        ),
    ),
    "scripts/mbedtls.sh": (
        (
            'make -j$cores no_test\nmake DESTDIR="$prefix_dir" install\n',
            'make -j$cores lib\n'
            'mkdir -p "$prefix_dir/include" "$prefix_dir/lib"\n'
            'cp -rp include/mbedtls "$prefix_dir/include/"\n'
            'cp -rp include/psa "$prefix_dir/include/"\n'
            'cp -RP library/libmbedcrypto.* library/libmbedx509.* library/libmbedtls.* "$prefix_dir/lib/"\n',
        ),
    ),
    "scripts/unibreak.sh": (
        (
            "\nmkdir -p $build\ncd $build\n",
            "\nif [ ! -x configure ]; then\n"
            "\tNOCONFIGURE=1 ./autogen.sh\n"
            "fi\n\n"
            "mkdir -p $build\ncd $build\n",
        ),
    ),
}


def _read(path: Path) -> str:
    try:
        return path.read_text(encoding="utf-8")
    except OSError as error:
        raise RuntimeError(f"cannot read upstream build file {path}: {error}") from error


def _prepare(root: Path, relative: str, replacements: Iterable[tuple[str, str]]) -> str:
    path = root / relative
    content = _read(path)
    for before, after in replacements:
        count = content.count(before)
        if count != 1:
            raise RuntimeError(f"expected upstream text exactly once in {relative}, found {count}: {before!r}")
        content = content.replace(before, after, 1)
    return content


def apply_recipe(root: Path, ndk: str = "29.0.14206865", min_sdk: int = 26) -> None:
    """Check every upstream anchor before writing any transformed file."""
    root = root.resolve()
    if ndk != "29.0.14206865":
        raise RuntimeError(f"unsupported NDK in media recipe: {ndk}")
    if min_sdk != 26:
        raise RuntimeError(f"unsupported minSdk in media recipe: {min_sdk}")

    prepared = {relative: _prepare(root, relative, rules) for relative, rules in REPLACEMENTS.items()}
    buildall = prepared["buildall.sh"]
    if "max-page-size=16384" not in buildall:
        raise RuntimeError("upstream linker flags do not preserve 16 KB maximum page size")
    ffmpeg = prepared["scripts/ffmpeg.sh"]
    if any(flag in ffmpeg for flag in ("--enable-gpl", "--disable-version3", "--enable-nonfree")):
        raise RuntimeError("patched FFmpeg configuration violates the pinned non-GPL LGPLv3 policy")
    if any(flag not in ffmpeg for flag in ("--disable-gpl", "--enable-version3", "--disable-nonfree")):
        raise RuntimeError("patched FFmpeg configuration is missing the locked mbedTLS 3 license mode")
    mpv = prepared["scripts/mpv.sh"]
    if "-Dgpl=false" not in mpv or "-Dlibass=enabled" not in mpv or "-Dlibplacebo=enabled" not in mpv:
        raise RuntimeError("patched mpv configuration does not match the media lock")
    mbedtls = prepared["scripts/mbedtls.sh"]
    if "make -j$cores lib" not in mbedtls or "no_test" in mbedtls or "libmbedtls.*" not in mbedtls:
        raise RuntimeError("patched mbedTLS recipe must build/install only its libraries and headers")

    for relative, content in prepared.items():
        (root / relative).write_text(content, encoding="utf-8", newline="\n")


def _head(root: Path) -> str:
    result = subprocess.run(
        ["git", "-C", str(root), "rev-parse", "HEAD"],
        capture_output=True,
        text=True,
        check=False,
    )
    if result.returncode != 0:
        raise RuntimeError(f"cannot read upstream git HEAD: {result.stderr.strip()}")
    return result.stdout.strip()


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--lock", type=Path, required=True, help="validated media lock JSON")
    parser.add_argument("--source", type=Path, required=True, help="mpv-android buildscripts source checkout")
    parser.add_argument("--upstream-commit", help="already-verified source HEAD when --source is a copied buildscripts subdirectory")
    args = parser.parse_args()
    try:
        lock = json.loads(args.lock.read_text(encoding="utf-8"))
        errors = validate(lock)
        if errors:
            raise RuntimeError("invalid media lock: " + "; ".join(errors))
        upstream = next(item for item in lock["components"] if item["name"] == "mpv-android-buildscripts")
        root = args.source.resolve()
        actual = args.upstream_commit or _head(root)
        if actual != upstream["commit"]:
            raise RuntimeError(f"mpv-android build scripts HEAD does not match lock: {actual} != {upstream['commit']}")
        apply_recipe(root, lock["android"]["ndk"], lock["android"]["minSdk"])
    except (OSError, json.JSONDecodeError, RuntimeError, ValueError, StopIteration) as error:
        print(f"media recipe patch failed: {error}", file=sys.stderr)
        return 1
    print(f"applied non-GPL Android media recipe to {upstream['commit']}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
