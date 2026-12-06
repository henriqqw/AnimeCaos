import importlib.util
import sys
import tempfile
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts" / "normalize_scripts.py"
sys.path.insert(0, str(ROOT / "scripts"))
SPEC = importlib.util.spec_from_file_location("normalize_scripts", SCRIPT)
normalize_scripts = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(normalize_scripts)


class NormalizeScriptsTests(unittest.TestCase):
    def test_normalizes_shebang_text_files_and_is_idempotent(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / "run.sh").write_bytes(b"#!/bin/bash -e\r\necho ok\r\n")
            (root / "config.py").write_bytes(b"#!/usr/bin/env python3\r\nprint('ok')\r\n")
            (root / "configure").write_bytes(b"#!/bin/sh\r\nexit 0\r\n")
            (root / "bootstrap").write_bytes(b"#!/bin/sh\r\nexit 0\r\n")
            (root / "Makefile.am").write_bytes(b"ACLOCAL_AMFLAGS = -I m4\r\n")
            (root / "allcodecs.c").write_bytes(b"#define CONFIG_AAC_DECODER 1\r\n")
            expected = {
                "run.sh": b"#!/bin/bash -e\necho ok\n",
                "config.py": b"#!/usr/bin/env python3\nprint('ok')\n",
                "configure": b"#!/bin/sh\nexit 0\n",
                "bootstrap": b"#!/bin/sh\nexit 0\n",
                "Makefile.am": b"ACLOCAL_AMFLAGS = -I m4\n",
                "allcodecs.c": b"#define CONFIG_AAC_DECODER 1\n",
            }

            normalize_scripts.normalize_tree(root)
            for name, content in expected.items():
                self.assertEqual((root / name).read_bytes(), content)
            self.assertEqual(normalize_scripts.normalize_tree(root), 0)

    def test_does_not_rewrite_binary_or_unselected_files(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            binary = b"\x7fELF\x00\r\n"
            (root / "script.sh").write_bytes(binary)
            (root / "notes.txt").write_bytes(b"keep\r\n")

            normalize_scripts.normalize_tree(root)

            self.assertEqual((root / "script.sh").read_bytes(), binary)
            self.assertEqual((root / "notes.txt").read_bytes(), b"keep\r\n")

    def test_normalizes_release_metadata_used_to_generate_version_headers(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / "VERSION").write_bytes(b"9.0.2\r\n")
            (root / "RELEASE").write_bytes(b"9.0.2\r\n")
            (root / "RELEASEVERSION").write_bytes(b"0.17.4\r\n")

            normalize_scripts.normalize_tree(root)

            self.assertEqual((root / "VERSION").read_bytes(), b"9.0.2\n")
            self.assertEqual((root / "RELEASE").read_bytes(), b"9.0.2\n")
            self.assertEqual((root / "RELEASEVERSION").read_bytes(), b"0.17.4\n")

    def test_normalizes_unicode_database_text_read_in_c_text_mode(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / "ArabicShaping.txt").write_bytes(b"# heading\r\n\r\n0620 ; KASHMIRI YEH ; D ; YEH\r\n")
            (root / "UnicodeData.txt").write_bytes(b"0620;KASHMIRI YEH;Lo;0;AL;;;;;N;;;;;\r\n")
            (root / "BidiMirroring.txt").write_bytes(b"# heading\r\n\r\n0028; 0029 # LEFT PARENTHESIS\r\n")
            (root / "BidiBrackets.txt").write_bytes(b"# heading\r\n\r\n0028; 0029; o # LEFT PARENTHESIS\r\n")

            normalize_scripts.normalize_tree(root)

            self.assertEqual((root / "ArabicShaping.txt").read_bytes(), b"# heading\n\n0620 ; KASHMIRI YEH ; D ; YEH\n")
            self.assertEqual((root / "UnicodeData.txt").read_bytes(), b"0620;KASHMIRI YEH;Lo;0;AL;;;;;N;;;;;\n")
            self.assertEqual((root / "BidiMirroring.txt").read_bytes(), b"# heading\n\n0028; 0029 # LEFT PARENTHESIS\n")
            self.assertEqual((root / "BidiBrackets.txt").read_bytes(), b"# heading\n\n0028; 0029; o # LEFT PARENTHESIS\n")


if __name__ == "__main__":
    unittest.main()
