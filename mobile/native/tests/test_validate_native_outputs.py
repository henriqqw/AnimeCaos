import importlib.util
import sys
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VALIDATOR = ROOT / "scripts" / "validate_native_outputs.py"
sys.path.insert(0, str(ROOT / "scripts"))
SPEC = importlib.util.spec_from_file_location("validate_native_outputs", VALIDATOR)
validate_native_outputs = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(validate_native_outputs)


class ValidateNativeOutputsTests(unittest.TestCase):
    def test_accepts_matching_abi_and_16kb_load_alignment(self):
        header = "Class: ELF64\nMachine: AArch64\n"
        program_headers = """Program Headers:
  Type           Offset   VirtAddr           PhysAddr           FileSiz  MemSiz   Flg Align
  LOAD           0x000000 0x0000000000000000 0x0000000000000000 0x000abc 0x000abc R E 0x4000
  LOAD           0x001000 0x0000000000005000 0x0000000000005000 0x000100 0x000100 RW  0x4000
"""
        validate_native_outputs.validate_elf_text(header, program_headers, "arm64-v8a")

    def test_rejects_wrong_machine_for_abi(self):
        with self.assertRaisesRegex(ValueError, "machine"):
            validate_native_outputs.validate_elf_text("Class: ELF64\nMachine: Advanced Micro Devices X86-64\n", "LOAD 0x0 0x0 0x0 0x0 0x0 R 0x4000", "arm64-v8a")

    def test_rejects_load_segment_below_16kb(self):
        headers = "  LOAD 0x000000 0x0000000000000000 0x0000000000000000 0x000abc 0x000abc R E 0x1000\n"
        with self.assertRaisesRegex(ValueError, "16 KB"):
            validate_native_outputs.validate_elf_text("Class: ELF64\nMachine: AArch64\n", headers, "arm64-v8a")

    def test_rejects_elf_without_load_segments(self):
        with self.assertRaisesRegex(ValueError, "PT_LOAD"):
            validate_native_outputs.validate_elf_text("Class: ELF64\nMachine: AArch64\n", "Program Headers: none\n", "arm64-v8a")


if __name__ == "__main__":
    unittest.main()
