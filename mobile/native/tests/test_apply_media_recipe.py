import importlib.util
import tempfile
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
RECIPE = ROOT / "scripts" / "apply_media_recipe.py"
sys_path = str(ROOT / "scripts")
import sys

sys.path.insert(0, sys_path)
SPEC = importlib.util.spec_from_file_location("apply_media_recipe", RECIPE)
apply_media_recipe = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(apply_media_recipe)


class ApplyMediaRecipeTests(unittest.TestCase):
    def create_upstream_fixture(self, root):
        files = {
            "include/depinfo.sh": "v_ndk=r30\nv_ndk_n=30.0.16248370\ndep_mpv=(ffmpeg libass lua libplacebo curl)\n",
            "buildall.sh": "\tlocal apilvl=23\nexport LDFLAGS=\"-Wl,-z,max-page-size=16384\"\n",
            "scripts/ffmpeg.sh": "\t--enable-{jni,mediacodec,mbedtls,libdav1d,libxml2} --disable-vulkan\n\t--disable-static --enable-shared --enable-{gpl,version3}\n\t--enable-encoder=mjpeg,png\n\t--enable-muxer=mov,matroska,mpegts\n",
            "scripts/mpv.sh": "\t-Diconv=disabled -D{lua,libcurl}=enabled \\\n\t-Dlibmpv=true -Dcplayer=false -Dmanpage-build=disabled\n",
            "scripts/mbedtls.sh": "make -j$cores no_test\nmake DESTDIR=\"$prefix_dir\" install\n",
            "scripts/unibreak.sh": "#!/bin/bash -e\n\nbuild=_build$ndk_suffix\n\nmkdir -p $build\ncd $build\n../configure \\\n\t--host=$ndk_triple --with-pic \\\n",
        }
        for relative, content in files.items():
            path = root / relative
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(content, encoding="utf-8")
        return files

    def test_patches_upstream_to_locked_android_policy(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            self.create_upstream_fixture(root)

            apply_media_recipe.apply_recipe(root)

            depinfo = (root / "include/depinfo.sh").read_text(encoding="utf-8")
            buildall = (root / "buildall.sh").read_text(encoding="utf-8")
            ffmpeg = (root / "scripts/ffmpeg.sh").read_text(encoding="utf-8")
            mpv = (root / "scripts/mpv.sh").read_text(encoding="utf-8")
            mbedtls = (root / "scripts/mbedtls.sh").read_text(encoding="utf-8")
            unibreak = (root / "scripts/unibreak.sh").read_text(encoding="utf-8")
            self.assertIn("v_ndk=r29", depinfo)
            self.assertIn("v_ndk_n=29.0.14206865", depinfo)
            self.assertIn("dep_mpv=(ffmpeg libass libplacebo)", depinfo)
            self.assertIn("local apilvl=26", buildall)
            self.assertIn("max-page-size=16384", buildall)
            self.assertIn("--disable-gpl --enable-version3 --disable-nonfree", ffmpeg)
            self.assertNotIn("--enable-gpl", ffmpeg)
            self.assertNotIn("--disable-version3", ffmpeg)
            self.assertNotIn("--enable-encoder", ffmpeg)
            self.assertIn("-Dgpl=false", mpv)
            self.assertIn("-Dlua=disabled", mpv)
            self.assertIn("-Dlibcurl=disabled", mpv)
            self.assertIn("make -j$cores lib", mbedtls)
            self.assertNotIn("no_test", mbedtls)
            self.assertIn("libmbedtls.*", mbedtls)
            self.assertIn('"$prefix_dir/include"', mbedtls)
            self.assertIn('NOCONFIGURE=1 ./autogen.sh', unibreak)
            self.assertLess(unibreak.index('NOCONFIGURE=1 ./autogen.sh'), unibreak.index('mkdir -p $build'))

    def test_rejects_upstream_drift_without_partial_edits(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            files = self.create_upstream_fixture(root)
            (root / "scripts/ffmpeg.sh").write_text("unexpected upstream revision\n", encoding="utf-8")

            with self.assertRaisesRegex(RuntimeError, "expected upstream text"):
                apply_media_recipe.apply_recipe(root)

            for relative, content in files.items():
                actual = (root / relative).read_text(encoding="utf-8")
                if relative == "scripts/ffmpeg.sh":
                    self.assertEqual(actual, "unexpected upstream revision\n")
                else:
                    self.assertEqual(actual, content)


if __name__ == "__main__":
    unittest.main()
