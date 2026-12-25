"""Offline unit tests for tools/omi-firmware.py."""

from __future__ import annotations

import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
import zipfile

MODULE_PATH = Path(__file__).resolve().parent / "omi-firmware.py"
SPEC = importlib.util.spec_from_file_location("omi_firmware", MODULE_PATH)
assert SPEC is not None and SPEC.loader is not None
omi_fw = importlib.util.module_from_spec(SPEC)
import sys

sys.modules["omi_firmware"] = omi_fw
SPEC.loader.exec_module(omi_fw)


def _sample_cv1_releases() -> list[dict]:
    return [
        {
            "tag_name": "v0.12.598+12598-macos",
            "draft": False,
            "prerelease": False,
            "published_at": "2026-12-25T07:18:20Z",
            "html_url": "https://github.com/BasedHardware/omi/releases/tag/v0.12.598+12598-macos",
            "assets": [{"name": "Omi.zip", "browser_download_url": "https://example.invalid/Omi.zip", "size": 100}],
            "body": "Desktop release",
        },
        {
            "tag_name": "Omi_CV1_v3.0.21",
            "draft": False,
            "prerelease": False,
            "published_at": "2026-08-05T19:07:25Z",
            "html_url": "https://github.com/BasedHardware/omi/releases/tag/Omi_CV1_v3.0.21",
            "assets": [
                {
                    "name": "Omi_CV1_OTA_v3.0.21.zip",
                    "browser_download_url": "https://example.invalid/Omi_CV1_OTA_v3.0.21.zip",
                    "size": 424966,
                }
            ],
            "body": (
                "## Omi CV1 Firmware v3.0.21\n"
                "<!-- KEY_VALUE_START\n"
                "minimum_firmware_required:3.0.6\n"
                "is_legacy_secure_dfu:False\n"
                "changelog:fix audio sync issue\n"
                "KEY_VALUE_END -->"
            ),
        },
        {
            "tag_name": "Omi_CV1_v3.0.25",
            "draft": False,
            "prerelease": False,
            "published_at": "2026-12-01T00:00:00Z",
            "html_url": "https://github.com/BasedHardware/omi/releases/tag/Omi_CV1_v3.0.25",
            "assets": [
                {
                    "name": "Omi_CV1_OTA_v3.0.25.zip",
                    "browser_download_url": "https://example.invalid/Omi_CV1_OTA_v3.0.25.zip",
                    "size": 190000,
                }
            ],
            "body": (
                "<!-- KEY_VALUE_START\n"
                "minimum_firmware_required:3.0.21\n"
                "blocked:true\n"
                "KEY_VALUE_END -->"
            ),
        },
        {
            "tag_name": "Omi_CV1_v3.0.26",
            "draft": False,
            "prerelease": False,
            "published_at": "2026-12-07T21:39:30Z",
            "html_url": "https://github.com/BasedHardware/omi/releases/tag/Omi_CV1_v3.0.26",
            "assets": [
                {
                    "name": "Omi_CV1_OTA_v3.0.26.zip",
                    "browser_download_url": "https://example.invalid/Omi_CV1_OTA_v3.0.26.zip",
                    "size": 200467,
                }
            ],
            "body": (
                "## Omi CV1 Firmware v3.0.26\n"
                "<!-- KEY_VALUE_START\n"
                "minimum_firmware_required:3.0.21\n"
                "is_legacy_secure_dfu:False\n"
                "blocked:false\n"
                "changelog:Reliable offline sync|Adaptive Bluetooth intervals\n"
                "KEY_VALUE_END -->"
            ),
        },
    ]


class OmiFirmwareToolTest(unittest.TestCase):
    def test_parse_semver(self):
        self.assertEqual(omi_fw.parse_semver("3.0.18"), (3, 0, 18))
        self.assertEqual(omi_fw.parse_semver("v3.0.26+exp1"), (3, 0, 26))
        self.assertIsNone(omi_fw.parse_semver(""))
        self.assertIsNone(omi_fw.parse_semver("not-a-version"))

    def test_detect_hardware_family(self):
        self.assertEqual(omi_fw.detect_hardware_family(model_number="Omi CV 1"), "cv1")
        self.assertEqual(omi_fw.detect_hardware_family(model_number="Omi DevKit 2"), "dk2")
        self.assertEqual(omi_fw.detect_hardware_family(codec_id=21), "cv1")
        self.assertEqual(omi_fw.detect_hardware_family(codec_id=20), "dk2")
        self.assertEqual(omi_fw.detect_hardware_family(firmware_revision="3.0.18"), "cv1")
        self.assertEqual(omi_fw.detect_hardware_family(firmware_revision="2.0.10"), "dk2")

    def test_select_releases_and_step_up_chain(self):
        releases = omi_fw.select_firmware_releases(_sample_cv1_releases(), "cv1")
        self.assertEqual([r.version for r in releases], ["3.0.21", "3.0.26"])
        self.assertEqual(releases[1].changelog, ["Reliable offline sync", "Adaptive Bluetooth intervals"])

        # 3.0.18 must step up through 3.0.21 before 3.0.26
        chain = omi_fw.compute_upgrade_chain("3.0.18", releases)
        self.assertEqual([r.version for r in chain], ["3.0.21", "3.0.26"])

        # 3.0.21 jumps directly to 3.0.26
        direct = omi_fw.compute_upgrade_chain("3.0.21", releases)
        self.assertEqual([r.version for r in direct], ["3.0.26"])

        # 3.0.26 is already up to date
        self.assertEqual(omi_fw.compute_upgrade_chain("3.0.26", releases), [])

    def test_inspect_ota_zip_detects_dual_core(self):
        with tempfile.TemporaryDirectory() as tmp:
            dual_zip = Path(tmp) / "dual.zip"
            with zipfile.ZipFile(dual_zip, "w") as zf:
                zf.writestr(
                    "manifest.json",
                    json.dumps(
                        {
                            "files": [
                                {"image_index": "0", "board": "omi", "file": "omi.signed.bin", "size": 100},
                                {
                                    "image_index": "1",
                                    "board": "omi/nrf5340/cpunet",
                                    "file": "ipc_radio.bin",
                                    "size": 50,
                                },
                            ]
                        }
                    ),
                )
            info = omi_fw.inspect_ota_zip(dual_zip)
            self.assertTrue(info["is_dual_core"])
            self.assertEqual(len(info["images"]), 2)

            app_zip = Path(tmp) / "app.zip"
            with zipfile.ZipFile(app_zip, "w") as zf:
                zf.writestr(
                    "manifest.json",
                    json.dumps(
                        {
                            "files": [
                                {"image_index": "0", "board": "omi", "file": "omi.signed.bin", "size": 120}
                            ]
                        }
                    ),
                )
            info2 = omi_fw.inspect_ota_zip(app_zip)
            self.assertFalse(info2["is_dual_core"])
            self.assertEqual(len(info2["images"]), 1)


if __name__ == "__main__":
    unittest.main()
