#!/usr/bin/env python3
# /// script
# requires-python = ">=3.11"
# dependencies = ["bleak>=0.22"]
# ///
"""Omi wearable BLE firmware inspector & OTA package fetcher.

Scans nearby Omi wearables (CV1 / DevKit 2) over Bluetooth LE, reads standard
Device Information Service (0x180A) metadata, compares against upstream
BasedHardware/omi GitHub Releases, computes required `minimum_firmware_required`
step-up chains, downloads OTA ZIPs, and optionally pushes them to a connected
Pixel via `adb push` for flashing with Nordic's nRF Connect Device Manager.

Usage:
  uv run tools/omi-firmware.py check [--timeout 8] [--json]
  uv run tools/omi-firmware.py check --model cv1 --from 3.0.18
  uv run tools/omi-firmware.py fetch [--out .cache/omi-firmware] [--no-push]
  uv run tools/omi-firmware.py fetch --model cv1 --from 3.0.18
"""

from __future__ import annotations

import argparse
import asyncio
from dataclasses import asdict, dataclass, field
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import urllib.error
import urllib.request
import zipfile

UPSTREAM_REPO = "BasedHardware/omi"
RELEASES_API_URL = f"https://api.github.com/repos/{UPSTREAM_REPO}/releases?per_page=100"

AUDIO_SVC = "19b10000-e8f2-537e-4f6c-d104768a1214"
AUDIO_CODEC = "19b10002-e8f2-537e-4f6c-d104768a1214"
DIS_MODEL = "00002a24-0000-1000-8000-00805f9b34fb"
DIS_FIRMWARE = "00002a26-0000-1000-8000-00805f9b34fb"
DIS_HARDWARE = "00002a27-0000-1000-8000-00805f9b34fb"
DIS_MANUFACTURER = "00002a29-0000-1000-8000-00805f9b34fb"
BATTERY_LEVEL = "00002a19-0000-1000-8000-00805f9b34fb"
MCUMGR_SMP_SVC = "8d53dc1d-1db7-4cd3-868b-8a527460aa84"
LEGACY_DFU_SVC = "0000fe59-0000-1000-8000-00805f9b34fb"

CODEC_NAMES = {
    0: "PCM 16-bit (16kHz)",
    1: "PCM 8-bit (8kHz)",
    20: "Opus 10ms / 100fps (DevKit)",
    21: "Opus FS320 20ms / 50fps (CV1)",
}

SEMVER_RE = re.compile(r"^v?(\d+)\.(\d+)\.(\d+)(?:\+.*)?$")
CV1_TAG_RE = re.compile(r"^Omi_CV1_v(\d+\.\d+\.\d+)$")
DK2_TAG_RE = re.compile(r"^Omi_DK2_v(\d+\.\d+\.\d+)$")


@dataclass
class FirmwareRelease:
    """Normalized upstream BasedHardware/omi firmware release."""

    family: str  # "cv1" or "dk2"
    tag: str
    version: str
    published_at: str
    html_url: str
    ota_asset_name: str
    ota_asset_url: str
    ota_asset_size: int
    min_firmware_required: str | None = None
    is_legacy_secure_dfu: bool = False
    blocked: bool = False
    changelog: list[str] = field(default_factory=list)


@dataclass
class ScannedOmiDevice:
    """Live BLE readout from a nearby Omi wearable."""

    address: str
    cached_name: str
    adv_name: str
    rssi: int
    family: str | None = None
    model_number: str | None = None
    firmware_revision: str | None = None
    hardware_revision: str | None = None
    manufacturer_name: str | None = None
    codec_id: int | None = None
    codec_label: str | None = None
    battery_level: int | None = None
    has_mcumgr: bool = False
    has_legacy_dfu: bool = False
    connect_error: str | None = None


def parse_semver(version: str | None) -> tuple[int, int, int] | None:
    """Parses `X.Y.Z` (ignoring optional leading `v` or `+build` metadata)."""
    if not version:
        return None
    m = SEMVER_RE.match(version.strip())
    if not m:
        return None
    return (int(m.group(1)), int(m.group(2)), int(m.group(3)))


def detect_hardware_family(
    model_number: str | None = None,
    codec_id: int | None = None,
    firmware_revision: str | None = None,
) -> str | None:
    """Classifies an Omi wearable as `cv1` or `dk2` from DIS / codec / version."""
    m = (model_number or "").strip().lower()
    if "cv" in m or "cv1" in m:
        return "cv1"
    if "dk2" in m or "devkit" in m or "dev kit" in m or "friend" in m:
        return "dk2"
    if codec_id == 21:
        return "cv1"
    if codec_id == 20:
        return "dk2"
    sv = parse_semver(firmware_revision)
    if sv is not None:
        if sv[0] >= 3:
            return "cv1"
        if sv[0] == 2:
            return "dk2"
    return None


def parse_release_metadata(body: str) -> dict[str, str]:
    """Extracts `KEY_VALUE_START`..`KEY_VALUE_END` fields from a release body."""
    if not body:
        return {}
    start = body.find("KEY_VALUE_START")
    end = body.find("KEY_VALUE_END")
    if start == -1 or end == -1 or end <= start:
        return {}
    block = body[start + len("KEY_VALUE_START") : end]
    kv: dict[str, str] = {}
    for raw_line in block.splitlines():
        line = raw_line.strip()
        if not line or ":" not in line:
            continue
        key, val = line.split(":", 1)
        kv[key.strip()] = val.strip()
    return kv


def select_firmware_releases(
    raw_releases: list[dict], family: str
) -> list[FirmwareRelease]:
    """Filters raw GitHub release JSON into sorted non-blocked OTA releases."""
    tag_re = CV1_TAG_RE if family == "cv1" else DK2_TAG_RE
    results: list[FirmwareRelease] = []

    for rel in raw_releases:
        if rel.get("draft") or rel.get("prerelease"):
            continue
        tag = str(rel.get("tag_name") or "")
        m = tag_re.match(tag)
        if not m:
            continue
        version = m.group(1)
        assets = rel.get("assets") or []
        ota_asset = None
        for asset in assets:
            name = str(asset.get("name") or "")
            if name.endswith(".zip") and "OTA" in name.upper():
                ota_asset = asset
                break
        if ota_asset is None:
            continue

        meta = parse_release_metadata(str(rel.get("body") or ""))
        if meta.get("blocked", "").lower() == "true":
            continue

        min_fw = meta.get("minimum_firmware_required") or None
        if min_fw and parse_semver(min_fw) is None:
            min_fw = None

        changelog_raw = meta.get("changelog") or ""
        changelog = [c.strip() for c in changelog_raw.split("|") if c.strip()]

        results.append(
            FirmwareRelease(
                family=family,
                tag=tag,
                version=version,
                published_at=str(rel.get("published_at") or ""),
                html_url=str(rel.get("html_url") or ""),
                ota_asset_name=str(ota_asset.get("name") or ""),
                ota_asset_url=str(ota_asset.get("browser_download_url") or ""),
                ota_asset_size=int(ota_asset.get("size") or 0),
                min_firmware_required=min_fw,
                is_legacy_secure_dfu=meta.get("is_legacy_secure_dfu", "").lower()
                == "true",
                blocked=False,
                changelog=changelog,
            )
        )

    results.sort(key=lambda r: parse_semver(r.version) or (0, 0, 0))
    return results


def compute_upgrade_chain(
    current_version: str,
    releases: list[FirmwareRelease],
    target_version: str | None = None,
) -> list[FirmwareRelease]:
    """Computes the minimal ordered OTA step-up chain from `current_version`.

    Respects each release's `minimum_firmware_required` floor by greedily
    selecting the highest release installable from the current version until
    reaching the target (or latest) version.
    """
    cur_sv = parse_semver(current_version)
    if cur_sv is None or not releases:
        return []

    ordered = sorted(releases, key=lambda r: parse_semver(r.version) or (0, 0, 0))
    if target_version:
        target_sv = parse_semver(target_version)
        if target_sv is None:
            raise ValueError(f"Invalid target version: {target_version!r}")
        ordered = [
            r for r in ordered if (parse_semver(r.version) or (0, 0, 0)) <= target_sv
        ]
        if not ordered:
            return []

    goal_sv = parse_semver(ordered[-1].version)
    if goal_sv is None or cur_sv >= goal_sv:
        return []

    chain: list[FirmwareRelease] = []
    step_sv = cur_sv

    for _ in range(len(ordered) + 1):
        if step_sv >= goal_sv:
            break
        # Check if goal itself is directly installable from step_sv.
        candidates = []
        for rel in ordered:
            rel_sv = parse_semver(rel.version)
            if rel_sv is None or rel_sv <= step_sv:
                continue
            min_sv = parse_semver(rel.min_firmware_required)
            if min_sv is None or step_sv >= min_sv:
                candidates.append(rel)

        if not candidates:
            raise RuntimeError(
                f"No installable firmware step found from v{'.'.join(map(str, step_sv))} "
                f"toward v{ordered[-1].version} (check minimum_firmware_required)."
            )

        # Pick the highest directly installable release.
        best = candidates[-1]
        chain.append(best)
        step_sv = parse_semver(best.version) or step_sv

    return chain


def inspect_ota_zip(zip_path: Path) -> dict:
    """Summarizes images inside an MCUmgr/DFU `manifest.json` OTA ZIP."""
    info = {
        "path": str(zip_path),
        "size": zip_path.stat().st_size,
        "images": [],
        "is_dual_core": False,
    }
    with zipfile.ZipFile(zip_path) as zf:
        if "manifest.json" not in zf.namelist():
            return info
        manifest = json.loads(zf.read("manifest.json").decode("utf-8"))
        files = manifest.get("files") or []
        for entry in files:
            board = str(entry.get("board") or "")
            fname = str(entry.get("file") or "")
            info["images"].append(
                {
                    "image_index": str(entry.get("image_index", "")),
                    "board": board,
                    "file": fname,
                    "size": int(entry.get("size") or 0),
                    "version": str(
                        entry.get("version_MCUBOOT") or entry.get("version") or ""
                    ),
                }
            )
            if "cpunet" in board.lower() or "ipc_radio" in fname.lower():
                info["is_dual_core"] = True
    return info


def _github_token() -> str | None:
    token = os.environ.get("GITHUB_TOKEN") or os.environ.get("GH_TOKEN")
    if token:
        return token.strip()
    if shutil.which("gh"):
        try:
            proc = subprocess.run(
                ["gh", "auth", "token"],
                capture_output=True,
                text=True,
                timeout=3,
                check=False,
            )
            if proc.returncode == 0 and proc.stdout.strip():
                return proc.stdout.strip()
        except Exception:
            pass
    return None


def fetch_github_releases(max_pages: int = 3) -> list[dict]:
    """Fetches recent releases from BasedHardware/omi via GitHub REST API."""
    headers = {
        "Accept": "application/vnd.github+json",
        "User-Agent": "omi-pixel-firmware-tool",
    }
    token = _github_token()
    if token:
        headers["Authorization"] = f"Bearer {token}"

    all_releases: list[dict] = []
    for page in range(1, max_pages + 1):
        url = f"{RELEASES_API_URL}&page={page}"
        req = urllib.request.Request(url, headers=headers)
        try:
            with urllib.request.urlopen(req, timeout=15) as resp:
                chunk = json.loads(resp.read().decode("utf-8"))
        except urllib.error.HTTPError as exc:
            raise RuntimeError(
                f"GitHub API request failed (HTTP {exc.code}): {exc.reason}"
            ) from exc
        except urllib.error.URLError as exc:
            raise RuntimeError(f"Network error querying GitHub API: {exc.reason}") from exc

        if not isinstance(chunk, list) or not chunk:
            break
        all_releases.extend(chunk)
        # Stop early once we have seen CV1 releases back through 3.0.18+.
        if any(
            str(r.get("tag_name") or "").startswith("Omi_CV1_v3.0.21")
            for r in all_releases
        ) and any(
            str(r.get("tag_name") or "").startswith("Omi_DK2_v")
            for r in all_releases
        ):
            break

    return all_releases


def _is_likely_omi(name: str, service_uuids: list[str]) -> bool:
    n = (name or "").strip().lower()
    if any(k in n for k in ("omi", "friend", "devkit", "cv1")):
        return True
    return any(u.lower() == AUDIO_SVC for u in service_uuids)


async def scan_omi_devices(timeout: float = 8.0) -> list[ScannedOmiDevice]:
    """Scans nearby BLE devices and reads DIS/codec/battery from Omi wearables."""
    try:
        from bleak import BleakClient, BleakScanner
    except ImportError as exc:
        raise RuntimeError(
            "bleak is required for BLE scanning. Run via: uv run tools/omi-firmware.py check"
        ) from exc

    found = await BleakScanner.discover(timeout=timeout, return_adv=True)
    candidates = []
    for _addr, (dev, adv) in found.items():
        cached_name = dev.name or ""
        adv_name = adv.local_name or ""
        uuids = list(adv.service_uuids or [])
        if _is_likely_omi(adv_name or cached_name, uuids):
            candidates.append((dev, adv, cached_name, adv_name))

    results: list[ScannedOmiDevice] = []
    for dev, adv, cached_name, adv_name in candidates:
        item = ScannedOmiDevice(
            address=dev.address,
            cached_name=cached_name,
            adv_name=adv_name or cached_name,
            rssi=adv.rssi,
        )
        try:
            async with BleakClient(dev, timeout=15.0) as client:
                svcs = {s.uuid.lower() for s in client.services}
                item.has_mcumgr = MCUMGR_SMP_SVC in svcs
                item.has_legacy_dfu = LEGACY_DFU_SVC in svcs

                async def _read_str(uuid: str) -> str | None:
                    try:
                        raw = await client.read_gatt_char(uuid)
                        text = raw.decode("utf-8", errors="replace").rstrip("\x00").strip()
                        return text or None
                    except Exception:
                        return None

                item.model_number = await _read_str(DIS_MODEL)
                item.firmware_revision = await _read_str(DIS_FIRMWARE)
                item.hardware_revision = await _read_str(DIS_HARDWARE)
                item.manufacturer_name = await _read_str(DIS_MANUFACTURER)

                try:
                    raw_codec = await client.read_gatt_char(AUDIO_CODEC)
                    if raw_codec:
                        item.codec_id = int(raw_codec[0])
                        item.codec_label = CODEC_NAMES.get(item.codec_id, "Unknown")
                except Exception:
                    pass

                try:
                    raw_bat = await client.read_gatt_char(BATTERY_LEVEL)
                    if raw_bat:
                        item.battery_level = int(raw_bat[0])
                except Exception:
                    pass

                item.family = detect_hardware_family(
                    item.model_number, item.codec_id, item.firmware_revision
                )
        except Exception as exc:
            item.connect_error = str(exc)

        results.append(item)

    return results


def download_release_zip(rel: FirmwareRelease, out_dir: Path) -> Path:
    """Downloads `rel.ota_asset_url` into `out_dir`, reusing verified cached copies."""
    out_dir.mkdir(parents=True, exist_ok=True)
    dest = out_dir / rel.ota_asset_name
    if dest.exists() and rel.ota_asset_size > 0 and dest.stat().st_size == rel.ota_asset_size:
        return dest

    req = urllib.request.Request(
        rel.ota_asset_url, headers={"User-Agent": "omi-pixel-firmware-tool"}
    )
    tmp = dest.with_suffix(".zip.tmp")
    try:
        with urllib.request.urlopen(req, timeout=60) as resp, tmp.open("wb") as fh:
            shutil.copyfileobj(resp, fh)
        if rel.ota_asset_size > 0 and tmp.stat().st_size != rel.ota_asset_size:
            raise RuntimeError(
                f"Downloaded size mismatch for {rel.ota_asset_name}: "
                f"got {tmp.stat().st_size}, expected {rel.ota_asset_size}"
            )
        tmp.replace(dest)
    finally:
        if tmp.exists():
            tmp.unlink(missing_ok=True)
    return dest


def connected_adb_devices() -> list[str]:
    """Returns connected ADB device serials in `device` state."""
    if not shutil.which("adb"):
        return []
    proc = subprocess.run(
        ["adb", "devices"], capture_output=True, text=True, timeout=5, check=False
    )
    if proc.returncode != 0:
        return []
    serials = []
    for line in proc.stdout.splitlines()[1:]:
        parts = line.split()
        if len(parts) >= 2 and parts[1] == "device":
            serials.append(parts[0])
    return serials


def push_to_pixel_downloads(local_path: Path) -> str:
    """Pushes a firmware ZIP to `/sdcard/Download/` on the connected Pixel."""
    remote = f"/sdcard/Download/{local_path.name}"
    proc = subprocess.run(
        ["adb", "push", str(local_path), remote],
        capture_output=True,
        text=True,
        timeout=30,
        check=False,
    )
    if proc.returncode != 0:
        raise RuntimeError(
            f"adb push failed for {local_path.name}: {proc.stderr.strip() or proc.stdout.strip()}"
        )
    return remote


def _print_pairing_hint(device: ScannedOmiDevice) -> None:
    print("\n[!] BLE GATT connection failed:", device.connect_error)
    if "Peer removed pairing" in (device.connect_error or "") or "Code=14" in (
        device.connect_error or ""
    ):
        print(
            "    Note: Omi CV1 firmware >= v3.0.19 removed BLE bond-key persistence.\n"
            "    Fix: Open macOS System Settings -> Bluetooth, click (i) next to 'Omi',\n"
            "         choose 'Forget This Device', then re-run `make check-omi-firmware`."
        )
    else:
        print(
            "    Tip: Ensure your Omi pendant is disconnected from your Pixel / Omi-Pixel app\n"
            "         (Omi supports only one active BLE connection at a time)."
        )


def _resolve_device_and_plan(args: argparse.Namespace) -> dict:
    device: ScannedOmiDevice | None = None
    family: str | None = args.model
    current_fw: str | None = args.from_version

    if not current_fw:
        if not args.json:
            print(f"Scanning for nearby Omi wearables over BLE ({args.timeout:.0f}s)...")
        devices = asyncio.run(scan_omi_devices(timeout=args.timeout))
        if not devices:
            return {"status": "no_device", "devices": []}
        device = devices[0]
        if device.connect_error:
            return {"status": "connect_error", "device": asdict(device)}
        family = family or device.family or "cv1"
        current_fw = device.firmware_revision
    else:
        family = family or detect_hardware_family(firmware_revision=current_fw) or "cv1"

    raw_releases = fetch_github_releases()
    releases = select_firmware_releases(raw_releases, family)
    if not releases:
        raise RuntimeError(f"No upstream OTA releases found for family={family!r}")

    latest = releases[-1]
    chain = (
        compute_upgrade_chain(current_fw, releases, target_version=args.target)
        if current_fw
        else [latest]
    )
    return {
        "status": "ok",
        "device": asdict(device) if device else None,
        "family": family,
        "current_version": current_fw,
        "latest_version": latest.version,
        "latest_tag": latest.tag,
        "up_to_date": bool(current_fw and not chain),
        "upgrade_chain": [asdict(r) for r in chain],
        "_chain_objs": chain,
        "_latest_obj": latest,
    }


def _cmd_check(args: argparse.Namespace) -> int:
    result = _resolve_device_and_plan(args)
    status = result["status"]

    if args.json:
        printable = {k: v for k, v in result.items() if not k.startswith("_")}
        print(json.dumps(printable, indent=2))
        return 0 if status == "ok" else 1

    if status == "no_device":
        print(
            "No advertising Omi wearable found.\n"
            "Tip: Disconnect your Omi from Omi-Pixel (or toggle Pixel Bluetooth off briefly) "
            "so the pendant advertises, then re-run.\n"
            "Or check offline with: make check-omi-firmware FROM=3.0.18 MODEL=cv1"
        )
        return 1

    if status == "connect_error":
        dev = ScannedOmiDevice(**result["device"])
        print(
            f"Found advertising Omi: adv_name={dev.adv_name!r} "
            f"(cached={dev.cached_name!r}, rssi={dev.rssi} dBm)"
        )
        _print_pairing_hint(dev)
        return 1

    if result["device"]:
        d = result["device"]
        print("\nConnected Omi Wearable:")
        print(f"  Advertised Name : {d['adv_name']} (RSSI {d['rssi']} dBm)")
        print(f"  Model (0x2A24)  : {d['model_number'] or 'unknown'} (family={result['family'].upper()})")
        print(f"  Firmware(0x2A26): {d['firmware_revision'] or 'unknown'}")
        print(f"  Hardware(0x2A27): {d['hardware_revision'] or 'unknown'}")
        print(f"  Manufacturer    : {d['manufacturer_name'] or 'unknown'}")
        if d["codec_id"] is not None:
            print(f"  Audio Codec     : {d['codec_id']} ({d['codec_label']})")
        if d["battery_level"] is not None:
            print(f"  Battery (0x2A19): {d['battery_level']}%")
        print(
            f"  OTA Transport   : MCUmgr/SMP={d['has_mcumgr']}, "
            f"Legacy Nordic DFU={d['has_legacy_dfu']}"
        )
    else:
        print(
            f"\nOffline Firmware Check: family={result['family'].upper()} "
            f"current=v{result['current_version']}"
        )

    print(f"\nUpstream Latest ({UPSTREAM_REPO}): {result['latest_tag']}")
    if result["up_to_date"]:
        print(f"Status: UP TO DATE (v{result['current_version']} >= v{result['latest_version']})")
        return 0

    chain: list[FirmwareRelease] = result["_chain_objs"]
    hops = " -> ".join([f"v{result['current_version']}"] + [f"v{r.version}" for r in chain])
    print(f"Status: UPDATE AVAILABLE ({hops})")
    for idx, rel in enumerate(chain, 1):
        req_note = (
            f" (requires >= v{rel.min_firmware_required})"
            if rel.min_firmware_required
            else ""
        )
        print(f"  Step {idx}: {rel.tag} — {rel.ota_asset_name} ({rel.ota_asset_size // 1024} KB){req_note}")
        for item in rel.changelog[:4]:
            print(f"          • {item}")

    print("\nNext step: Run `make fetch-omi-firmware` to download and push the OTA ZIP(s) to your Pixel.")
    return 0


def _cmd_fetch(args: argparse.Namespace) -> int:
    result = _resolve_device_and_plan(args)
    status = result["status"]
    if status != "ok":
        if status == "no_device":
            print(
                "No advertising Omi wearable found. Pass FROM=<version> MODEL=cv1|dk2 "
                "or disconnect Omi from your Pixel and retry."
            )
        elif status == "connect_error":
            dev = ScannedOmiDevice(**result["device"])
            print(f"Found advertising Omi: {dev.adv_name!r}")
            _print_pairing_hint(dev)
        return 1

    chain: list[FirmwareRelease] = result["_chain_objs"]
    if not chain:
        print(
            f"Already up to date (v{result['current_version']} >= v{result['latest_version']}). "
            "Nothing to download."
        )
        return 0

    out_dir = Path(args.out)
    adb_serials = [] if args.no_push else connected_adb_devices()
    downloaded: list[tuple[FirmwareRelease, Path, dict, str | None]] = []

    for idx, rel in enumerate(chain, 1):
        print(f"\n[{idx}/{len(chain)}] Fetching {rel.ota_asset_name}...")
        local_path = download_release_zip(rel, out_dir)
        zip_info = inspect_ota_zip(local_path)
        img_desc = ", ".join(
            f"img{im['image_index']}:{im['file']}" for im in zip_info["images"]
        ) or "legacy DFU"
        core_label = "DUAL-CORE (app + BLE radio cpunet)" if zip_info["is_dual_core"] else "app-only"
        print(f"  Saved : {local_path} ({zip_info['size'] // 1024} KB, {core_label}: {img_desc})")

        remote_path = None
        if adb_serials:
            remote_path = push_to_pixel_downloads(local_path)
            print(f"  Pushed: {remote_path} (Pixel {adb_serials[0]})")
        downloaded.append((rel, local_path, zip_info, remote_path))

    if not adb_serials and not args.no_push:
        print("\nNote: No Pixel detected over ADB — copy the ZIP(s) above to your Pixel's Downloads folder.")

    print("\n=== How to Flash on Android (Nordic nRF Connect Device Manager) ===")
    print("1. Install 'nRF Connect Device Manager' from Google Play (by Nordic Semiconductor ASA).")
    print("2. Disconnect/close Omi-Pixel so the pendant is free to advertise.")
    for idx, (rel, _path, zip_info, _remote) in enumerate(downloaded, 1):
        wait_note = (
            " (allow ~20-30s after 100% for dual-core BLE radio reboot)"
            if zip_info["is_dual_core"]
            else " (allow ~10s for reboot)"
        )
        print(
            f"{idx + 2}. Open nRF Connect Device Manager -> select your Omi -> Image tab -> "
            f"pick `{rel.ota_asset_name}` from Downloads -> Start (Test and Confirm){wait_note}."
        )
    print(
        f"{len(downloaded) + 3}. Reconnect in Omi-Pixel and confirm the Home device card shows "
        f"FW {chain[-1].version} (if BLE rejects stale pairing after a radio update, forget 'Omi' in Bluetooth settings first)."
    )
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="Inspect nearby Omi BLE wearables and fetch upstream OTA firmware packages."
    )
    sub = parser.add_subparsers(dest="command", required=True)

    for name, help_text in (
        ("check", "Scan nearby Omi over BLE and compare against upstream GitHub Releases"),
        ("fetch", "Download required step-up OTA ZIP(s) and optionally push to Pixel via ADB"),
    ):
        p = sub.add_parser(name, help=help_text)
        p.add_argument("--timeout", type=float, default=8.0, help="BLE scan duration in seconds (default: 8)")
        p.add_argument("--from", dest="from_version", default=None, help="Skip BLE scan and check from explicit firmware version (e.g. 3.0.18)")
        p.add_argument("--model", choices=("cv1", "dk2"), default=None, help="Hardware family override (cv1 or dk2)")
        p.add_argument("--target", default=None, help="Optional target firmware version (default: latest)")
        p.add_argument("--json", action="store_true", help="Output machine-readable JSON (check subcommand)")
        if name == "fetch":
            p.add_argument("--out", default=".cache/omi-firmware", help="Local download directory (default: .cache/omi-firmware)")
            p.add_argument("--no-push", action="store_true", help="Do not run adb push to connected Pixel")

    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    try:
        if args.command == "check":
            return _cmd_check(args)
        if args.command == "fetch":
            return _cmd_fetch(args)
        parser.error(f"Unknown command: {args.command}")
        return 2
    except Exception as exc:
        print(f"Error: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
