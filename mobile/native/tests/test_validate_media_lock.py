import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VALIDATOR = ROOT / "scripts" / "validate_media_lock.py"
SYSTEM_PACKAGES = {
    "build-essential": "12.10ubuntu1",
    "autoconf": "2.71-3",
    "automake": "1:1.16.5-1.3ubuntu1",
    "libtool": "2.4.7-7build1",
    "pkg-config": "1.8.1-2build1",
    "ninja-build": "1.11.1-2",
    "unzip": "6.0-28ubuntu4.1",
    "wget": "1.21.4-1ubuntu4.5",
    "gperf": "3.1-1build1",
    "nasm": "2.16.01-1build1",
    "git": "1:2.43.0-1ubuntu7.4",
    "ca-certificates": "20260816ubuntu0.24.04.1",
    "python3": "3.12.3-0ubuntu2.1",
    "openjdk-21-jdk-headless": "21.0.12.1+1-1~24.04.4",
    "zlib1g-dev": "1:1.3.dfsg-3.1ubuntu2.3",
    "libexpat1-dev": "2.6.1-2ubuntu0.6",
    "libffi-dev": "3.4.6-1build1",
}


def valid_lock():
    names = ["mpv", "ffmpeg", "mpv-android-buildscripts", "mbedtls", "dav1d", "libxml2", "libass", "freetype2", "fontconfig", "fribidi", "harfbuzz", "libunibreak", "libplacebo"]
    return {
        "schemaVersion": 1,
        "container": {
            "image": "docker.io/library/ubuntu",
            "digest": "sha256:" + "a" * 64,
            "systemPackages": SYSTEM_PACKAGES,
        },
        "pythonWheels": {
            "meson": {
                "version": "1.11.0",
                "filename": "meson-1.11.0-py3-none-any.whl",
                "url": "https://files.pythonhosted.org/packages/08/84/1ae2022a3562ac011c80c090e387a07e189d077b01fe58a266759b8fc2ff/meson-1.11.0-py3-none-any.whl",
                "sha256": "9774eb62bbf2cb8043aa3feb771c09b510d112c0c382221e29aea7453ecce753",
            }
        },
        "android": {
            "ndk": "29.0.14206865",
            "ndkArchive": {"url": "https://dl.google.com/android/repository/android-ndk-r29-linux.zip", "sha1": "c" * 40, "size": 783549481},
            "sdkPlatform": 36,
            "buildTools": "36.1.0",
            "commandLineTools": {"revision": "11076708", "sha256": "b" * 64},
            "abis": ["arm64-v8a", "x86_64"],
        },
        "components": [
            {
                "name": name,
                "url": f"https://github.com/example/{name}.git",
                "ref": "v1.2.3",
                "commit": "1" * 40,
            }
            for name in names
        ],
        "configuration": {
            "mpv": ["-Dgpl=false", "-Dlibass=enabled"],
            "ffmpeg": ["--disable-gpl", "--enable-version3", "--disable-nonfree", "--enable-shared", "--enable-mbedtls"],
            "hlsMuxers": ["mov", "matroska", "mpegts"],
        },
        "licensing": {
            "ffmpeg": "LGPL-3.0-or-later",
            "reason": "mbedTLS 3 is in FFmpeg's version3 external-library list",
        },
    }


class ValidateMediaLockTests(unittest.TestCase):
    def run_validator(self, lock):
        with tempfile.TemporaryDirectory() as temp:
            lock_path = Path(temp) / "media-lock.json"
            lock_path.write_text(json.dumps(lock), encoding="utf-8")
            return subprocess.run(
                [sys.executable, str(VALIDATOR), "--lock", str(lock_path)],
                capture_output=True,
                text=True,
                check=False,
            )

    def test_repository_lock_contains_every_build_input(self):
        result = subprocess.run(
            [sys.executable, str(VALIDATOR), "--lock", str(ROOT / "media.lock.json")],
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_accepts_complete_immutable_non_gpl_lock(self):
        result = self.run_validator(valid_lock())
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_rejects_a_moving_source_ref(self):
        lock = valid_lock()
        lock["components"][0]["ref"] = "master"
        lock["components"][0]["commit"] = ""
        result = self.run_validator(lock)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("immutable", result.stderr.lower())

    def test_rejects_missing_transitive_media_sources(self):
        lock = valid_lock()
        lock["components"] = [entry for entry in lock["components"] if entry["name"] != "libass"]
        result = self.run_validator(lock)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("libass", result.stderr)

    def test_rejects_gpl_or_nonfree_configurations(self):
        lock = valid_lock()
        lock["configuration"]["ffmpeg"].append("--enable-gpl")
        result = self.run_validator(lock)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("GPL", result.stderr)

    def test_rejects_mbedtls3_without_version3_license_upgrade(self):
        lock = valid_lock()
        lock["configuration"]["ffmpeg"].remove("--enable-version3")
        lock["licensing"]["ffmpeg"] = "LGPL-2.1-or-later"
        result = self.run_validator(lock)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("version3", result.stderr.lower())

    def test_rejects_license_metadata_that_disagrees_with_ffmpeg_flags(self):
        lock = valid_lock()
        lock["licensing"]["ffmpeg"] = "LGPL-2.1-or-later"
        result = self.run_validator(lock)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("LGPL-3.0-or-later", result.stderr)

    def test_requires_muxers_used_by_offline_hls_remux(self):
        lock = valid_lock()
        lock["configuration"]["hlsMuxers"].remove("mpegts")
        result = self.run_validator(lock)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("mpegts", result.stderr)

    def test_rejects_missing_hash_for_android_command_line_tools(self):
        lock = valid_lock()
        del lock["android"]["commandLineTools"]["sha256"]
        result = self.run_validator(lock)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("commandLineTools.sha256", result.stderr)

    def test_rejects_missing_checksum_for_android_ndk_archive(self):
        lock = valid_lock()
        del lock["android"]["ndkArchive"]["sha1"]
        result = self.run_validator(lock)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("ndkArchive.sha1", result.stderr)

    def test_rejects_unpinned_container_package_versions(self):
        lock = valid_lock()
        lock["container"]["systemPackages"]["wget"] = "latest"
        result = self.run_validator(lock)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("wget", result.stderr)

    def test_rejects_meson_below_fontconfig_source_minimum(self):
        lock = valid_lock()
        lock["pythonWheels"]["meson"]["version"] = "1.3.2"
        result = self.run_validator(lock)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Meson 1.11.0", result.stderr)


if __name__ == "__main__":
    unittest.main()
