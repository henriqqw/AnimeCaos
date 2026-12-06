#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "Usage: build_media.sh [--prepare-only]"
}

prepare_only=0
if [[ "${1:-}" == "--prepare-only" ]]; then
  prepare_only=1
elif [[ $# -gt 0 ]]; then
  usage >&2
  exit 2
fi

: "${MEDIA_SOURCE_DIR:?mount the checked-out source repositories at MEDIA_SOURCE_DIR}"
: "${MEDIA_OUTPUT_DIR:?mount an output directory at MEDIA_OUTPUT_DIR}"
: "${MEDIA_WORK_DIR:?set an ephemeral container-local MEDIA_WORK_DIR}"
: "${ANDROID_NDK_ARCHIVE:?mount the locked Linux NDK archive at ANDROID_NDK_ARCHIVE}"
repo_root="${PROJECT_DIR:-/repo}"
lock="$repo_root/mobile/native/media.lock.json"
validator="$repo_root/mobile/native/scripts/validate_media_lock.py"
patcher="$repo_root/mobile/native/scripts/apply_media_recipe.py"
normalizer="$repo_root/mobile/native/scripts/normalize_scripts.py"

python3 "$validator" --lock "$lock"
python3 - "$lock" <<'PY'
import json
import subprocess
import sys
from pathlib import Path

lock = json.loads(Path(sys.argv[1]).read_text(encoding="utf-8"))
for package, expected in lock["container"]["systemPackages"].items():
    actual = subprocess.check_output(["dpkg-query", "-W", "-f=${Version}", package], text=True).strip()
    if actual != expected:
        raise SystemExit(f"container package {package} differs from media lock: {actual} != {expected}")
PY
python3 - "$lock" "$MEDIA_SOURCE_DIR" <<'PY'
import json
import subprocess
import sys
from pathlib import Path

lock = json.loads(Path(sys.argv[1]).read_text(encoding="utf-8"))
sources = Path(sys.argv[2])
for component in lock["components"]:
    path = sources / component["name"]
    head = subprocess.check_output(["git", "-C", str(path), "rev-parse", "HEAD"], text=True).strip()
    if head != component["commit"]:
        raise SystemExit(f"{component['name']} HEAD differs from media lock: {head}")
    if component.get("submodules") == "recursive":
        status = subprocess.check_output(["git", "-C", str(path), "submodule", "status", "--recursive"], text=True)
        unresolved = [line for line in status.splitlines() if line and line[0] in "-+U"]
        if unresolved:
            raise SystemExit(f"{component['name']} has submodule revisions outside the locked gitlinks: {unresolved}")
PY

readarray -t ndk_details < <(python3 - "$lock" <<'PY'
import json, sys
from pathlib import Path
lock=json.loads(Path(sys.argv[1]).read_text(encoding="utf-8"))
archive=lock["android"]["ndkArchive"]
print(archive["sha1"])
print(archive["size"])
print("r" + lock["android"]["ndk"].split(".", 1)[0])
print(lock["android"]["ndk"])
PY
)
actual_size=$(stat -c '%s' "$ANDROID_NDK_ARCHIVE")
actual_sha1=$(sha1sum "$ANDROID_NDK_ARCHIVE" | cut -d ' ' -f 1)
if [[ "$actual_size" != "${ndk_details[1]}" || "$actual_sha1" != "${ndk_details[0]}" ]]; then
  echo "NDK archive checksum/size differs from media.lock.json" >&2
  exit 1
fi

run_name="run-$(date -u +%Y%m%dT%H%M%SZ)"
run_dir="$MEDIA_WORK_DIR/$run_name"
if [[ -e "$run_dir" ]]; then
  echo "Refusing to overwrite existing native build work directory: $run_dir" >&2
  exit 1
fi
mkdir -p "$run_dir"
work="$run_dir/buildscripts"
mkdir -p "$work"
on_failure_dump_config_logs() {
  status=$?
  trap - EXIT
  if [[ $status -ne 0 && -d "$work" ]]; then
    while IFS= read -r -d '' config_log; do
      echo "----- diagnostic: $config_log -----" >&2
      tail -n 80 "$config_log" >&2 || true
    done < <(find "$work/deps" -type f -name config.log -print0 2>/dev/null || true)
  fi
  exit "$status"
}
trap on_failure_dump_config_logs EXIT
tar -C "$MEDIA_SOURCE_DIR/mpv-android-buildscripts/buildscripts" --exclude=.git -cf - . | tar -C "$work" -xf -

mkdir -p "$work/deps"
for mapping in mpv:mpv ffmpeg:ffmpeg mbedtls:mbedtls dav1d:dav1d libxml2:libxml2 freetype2:freetype2 fribidi:fribidi harfbuzz:harfbuzz libunibreak:unibreak fontconfig:fontconfig libass:libass libplacebo:libplacebo; do
  IFS=: read -r source_name target <<< "$mapping"
  mkdir -p "$work/deps/$target"
  tar -C "$MEDIA_SOURCE_DIR/$source_name" --exclude=.git -cf - . | tar -C "$work/deps/$target" -xf -
done

python3 "$normalizer" --root "$work"
buildscripts_commit=$(git -C "$MEDIA_SOURCE_DIR/mpv-android-buildscripts" rev-parse HEAD)
python3 "$patcher" --lock "$lock" --source "$work" --upstream-commit "$buildscripts_commit"
mkdir -p "$work/sdk"
unzip -q "$ANDROID_NDK_ARCHIVE" -d "$work/sdk"
ndk_path="$work/sdk/android-ndk-${ndk_details[2]}"
if [[ ! -f "$ndk_path/source.properties" ]]; then
  echo "NDK archive did not contain expected path: $ndk_path" >&2
  exit 1
fi
grep -F "Pkg.Revision = ${ndk_details[3]}" "$ndk_path/source.properties" >/dev/null || {
  echo "NDK package revision differs from media lock" >&2
  exit 1
}
echo "Prepared pinned native sources at $run_dir"
if [[ $prepare_only -eq 1 ]]; then
  exit 0
fi

cores="${BUILD_CORES:-2}"
if ! [[ "$cores" =~ ^[1-9][0-9]*$ ]]; then
  echo "BUILD_CORES must be a positive integer" >&2
  exit 2
fi
for arch in arm64 x86_64; do
  echo "Building libmpv/FFmpeg and dependencies for $arch with $cores jobs"
  (cd "$work" && cores="$cores" ./buildall.sh --clean --arch "$arch" mpv)
done

for target in arm64 x86_64; do
  case "$target" in arm64) abi=arm64-v8a;; x86_64) abi=x86_64;; esac
  prefix="$work/prefix/$target/lib"
  if [[ ! -f "$prefix/libmpv.so" ]]; then
    echo "Missing libmpv.so for $abi" >&2
    exit 1
  fi
  mkdir -p "$run_dir/libs/$abi"
  shopt -s nullglob
  shared_libraries=("$prefix"/*.so*)
  shopt -u nullglob
  if [[ ${#shared_libraries[@]} -eq 0 ]]; then
    echo "No shared libraries were produced for $abi" >&2
    exit 1
  fi
  cp -a "${shared_libraries[@]}" "$run_dir/libs/$abi/"
done

output_run_dir="$MEDIA_OUTPUT_DIR/$run_name"
if [[ -e "$output_run_dir" ]]; then
  echo "Refusing to overwrite existing native output directory: $output_run_dir" >&2
  exit 1
fi
mkdir -p "$output_run_dir"
cp -a "$run_dir/libs" "$output_run_dir/libs"
cp "$lock" "$output_run_dir/media.lock.json"
printf '%s\n' "$output_run_dir" > "$output_run_dir/OUTPUT_PATH"
echo "Native media libraries built at $output_run_dir/libs; not yet integrated into the APK."
