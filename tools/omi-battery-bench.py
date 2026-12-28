#!/usr/bin/env python3
"""Android Pixel battery & energy benchmark CLI for Omi wearables.

Captures reproducible Android `dumpsys battery` and `dumpsys batterystats`
(`--checkin` + per-UID power breakdown) metrics over ADB for Omi-Pixel
(`com.ghchinoy.omi_pixel`) or any other Android companion package (such as
upstream Omi builds for BasedHardware/omi#19565).

Zero external dependencies — runs with plain `python3` or `uv run`.

Examples:
    # Read-only snapshot of current battery stats since last charge
    python3 tools/omi-battery-bench.py snapshot

    # GitHub-ready Markdown report for a labeled state
    python3 tools/omi-battery-bench.py snapshot --state connected-silence --markdown

    # Reset Android batterystats before an unplugged 30-min run, then snapshot after
    python3 tools/omi-battery-bench.py reset --out /tmp/omi-bench-start.json
    # ... unplug Pixel for 30 minutes (or use wireless ADB) ...
    python3 tools/omi-battery-bench.py snapshot --since /tmp/omi-bench-start.json --state live-speech --markdown

    # Guided timed run (supports --unplug-sim for USB-tethered testing)
    python3 tools/omi-battery-bench.py run --duration 300 --state live-speech --unplug-sim --markdown
"""

from __future__ import annotations

import argparse
import csv
import datetime as dt
import io
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import time
from typing import Any

DEFAULT_PACKAGE = "com.ghchinoy.omi_pixel"
BLUETOOTH_PACKAGE = "com.google.android.bluetooth"
BLUETOOTH_UID = 1002

_UID_POWER_RE = re.compile(
    r"^\s*UID\s+(?P<uid>u\d+a\d+|\d+):\s+(?P<total>[0-9.eE+-]+)(?P<rest>.*)$"
)
_POWER_COMPONENT_RE = re.compile(r"\b(fg|bg|fgs|cached):\s*([0-9.eE+-]+)")
_KV_RE = re.compile(r"^\s*([A-Za-z0-9 _-]+?):\s*(.+?)\s*$")


def format_android_uid(uid: int) -> str:
    """Format a numeric Android app UID (e.g. 10509 -> 'u0a509', 1002 -> '1002')."""
    if uid >= 10000:
        user_id = uid // 100000
        app_id = (uid % 100000) - 10000
        return f"u{user_id}a{app_id}"
    return str(uid)


def _safe_int(val: str, default: int = 0) -> int:
    try:
        return int(val.strip())
    except (ValueError, AttributeError):
        return default


def _safe_float(val: str, default: float = 0.0) -> float:
    try:
        return float(val.strip())
    except (ValueError, AttributeError):
        return default


def parse_battery_service(text: str) -> dict[str, Any]:
    """Parse `adb shell dumpsys battery` output."""
    raw: dict[str, str] = {}
    for line in text.splitlines():
        m = _KV_RE.match(line)
        if m:
            raw[m.group(1).strip().lower()] = m.group(2).strip()

    ac = raw.get("ac powered", "false").lower() == "true"
    usb = raw.get("usb powered", "false").lower() == "true"
    wireless = raw.get("wireless powered", "false").lower() == "true"
    dock = raw.get("dock powered", "false").lower() == "true"
    charge_counter_uah = _safe_int(raw.get("charge counter", "0"))
    level = _safe_int(raw.get("level", "0"))
    scale = _safe_int(raw.get("scale", "100"), 100) or 100
    voltage_mv = _safe_int(raw.get("voltage", "0"))
    temp_tenths = _safe_int(raw.get("temperature", "0"))

    return {
        "level_pct": round((level / scale) * 100.0, 2),
        "charge_counter_uah": charge_counter_uah,
        "charge_counter_mah": round(charge_counter_uah / 1000.0, 2),
        "voltage_mv": voltage_mv,
        "temperature_c": round(temp_tenths / 10.0, 1),
        "ac_powered": ac,
        "usb_powered": usb,
        "wireless_powered": wireless,
        "dock_powered": dock,
        "is_charging": ac or usb or wireless or dock,
    }


def parse_uid_power_breakdown(human_text: str, uid: int) -> dict[str, float]:
    """Extract `fg`, `bg`, `fgs`, and `cached` mAh breakdown from human batterystats."""
    uid_label = format_android_uid(uid)
    for line in human_text.splitlines():
        m = _UID_POWER_RE.match(line)
        if not m or m.group("uid") != uid_label:
            continue
        out: dict[str, float] = {"total_mah": _safe_float(m.group("total"))}
        for key, val in _POWER_COMPONENT_RE.findall(m.group("rest")):
            out[f"{key}_mah"] = _safe_float(val)
        return out
    return {}


def _empty_uid_metrics(uid: int, package: str) -> dict[str, Any]:
    return {
        "uid": uid,
        "uid_label": format_android_uid(uid),
        "package": package,
        "estimated_mah": 0.0,
        "cpu_user_ms": 0,
        "cpu_system_ms": 0,
        "cpu_fg_ms": 0,
        "cpu_total_ms": 0,
        "mobile_rx_bytes": 0,
        "mobile_tx_bytes": 0,
        "wifi_rx_bytes": 0,
        "wifi_tx_bytes": 0,
        "total_rx_bytes": 0,
        "total_tx_bytes": 0,
        "mobile_rx_packets": 0,
        "mobile_tx_packets": 0,
        "wifi_rx_packets": 0,
        "wifi_tx_packets": 0,
        "fg_time_ms": 0,
        "fg_count": 0,
        "fgs_time_ms": 0,
        "fgs_count": 0,
        "partial_wakelock_ms": 0,
        "partial_wakelock_count": 0,
        "full_wakelock_ms": 0,
        "full_wakelock_count": 0,
        "alarm_wakeups": 0,
        "ble_scan_ms": 0,
        "ble_scan_count": 0,
        "wakelocks": {},
    }


def _parse_wl_row(row: list[str], metrics: dict[str, Any]) -> None:
    """Parse an Android checkin `wl` row.

    Format:
      9,<uid>,l,wl,<name>,<fullMs>,f,<fullCount>,...,<partMs>,p,<partCount>,...
    The marker tokens 'f', 'p', 'bp', 'w' appear immediately after each bucket's
    duration (in ms) and immediately before its count.
    """
    if len(row) < 6:
        return
    name = row[4]
    i = 5
    while i + 2 < len(row):
        marker = row[i + 1]
        if marker in ("f", "p", "bp", "w"):
            dur_ms = _safe_int(row[i])
            count = _safe_int(row[i + 2])
            if marker == "p":
                metrics["partial_wakelock_ms"] += dur_ms
                metrics["partial_wakelock_count"] += count
                if dur_ms > 0 or count > 0:
                    prev = metrics["wakelocks"].get(name, {"ms": 0, "count": 0})
                    metrics["wakelocks"][name] = {
                        "ms": prev["ms"] + dur_ms,
                        "count": prev["count"] + count,
                    }
            elif marker == "f":
                metrics["full_wakelock_ms"] += dur_ms
                metrics["full_wakelock_count"] += count
            i += 3
        else:
            i += 1


def parse_checkin(checkin_text: str, package: str) -> dict[str, Any]:
    """Parse `adb shell dumpsys batterystats --checkin` for global, app, and BT metrics."""
    pkg_to_uid: dict[str, int] = {}
    rows: list[list[str]] = []

    reader = csv.reader(io.StringIO(checkin_text))
    for row in reader:
        if len(row) < 4:
            continue
        rows.append(row)
        if row[2] == "i" and row[3] == "uid" and len(row) >= 6:
            uid_val = _safe_int(row[4], -1)
            pkg_name = row[5].strip()
            if uid_val >= 0 and pkg_name:
                pkg_to_uid[pkg_name] = uid_val

    target_uid = pkg_to_uid.get(package)
    bt_uid = pkg_to_uid.get(BLUETOOTH_PACKAGE, BLUETOOTH_UID)

    global_info: dict[str, Any] = {
        "build_start": "",
        "build_end": "",
        "battery_realtime_ms": 0,
        "battery_uptime_ms": 0,
        "total_realtime_ms": 0,
        "total_uptime_ms": 0,
        "screen_off_realtime_ms": 0,
        "screen_doze_ms": 0,
        "estimated_capacity_mah": 0.0,
        "total_discharge_mah": 0.0,
        "screen_off_discharge_mah": 0.0,
        "screen_doze_discharge_mah": 0.0,
        "discharge_pct_low": 0,
        "discharge_pct_high": 0,
    }

    target_metrics = _empty_uid_metrics(target_uid, package) if target_uid is not None else None
    bt_metrics = _empty_uid_metrics(bt_uid, BLUETOOTH_PACKAGE)

    for row in rows:
        uid_col = _safe_int(row[1], -1)
        agg = row[2]
        section = row[3]

        if uid_col == 0 and agg == "i" and section == "vers" and len(row) >= 8:
            global_info["build_start"] = row[6]
            global_info["build_end"] = row[7]
            continue

        if uid_col == 0 and agg == "l":
            if section == "bt" and len(row) >= 13:
                global_info["battery_realtime_ms"] = _safe_int(row[5])
                global_info["battery_uptime_ms"] = _safe_int(row[6])
                global_info["total_realtime_ms"] = _safe_int(row[7])
                global_info["total_uptime_ms"] = _safe_int(row[8])
                global_info["screen_off_realtime_ms"] = _safe_int(row[10])
                global_info["estimated_capacity_mah"] = _safe_float(row[12])
                if len(row) >= 16:
                    global_info["screen_doze_ms"] = _safe_int(row[15])
            elif section == "dc" and len(row) >= 10:
                global_info["discharge_pct_low"] = _safe_int(row[4])
                global_info["discharge_pct_high"] = _safe_int(row[5])
                global_info["total_discharge_mah"] = _safe_float(row[8])
                global_info["screen_off_discharge_mah"] = _safe_float(row[9])
                if len(row) >= 12:
                    global_info["screen_doze_discharge_mah"] = _safe_float(row[11])
            continue

        if agg != "l":
            continue

        bucket = None
        if target_metrics is not None and uid_col == target_uid:
            bucket = target_metrics
        elif uid_col == bt_uid:
            bucket = bt_metrics
        if bucket is None:
            continue

        if section == "pwi" and len(row) >= 6 and row[4] == "uid":
            bucket["estimated_mah"] = _safe_float(row[5])
        elif section == "cpu" and len(row) >= 7:
            bucket["cpu_user_ms"] += _safe_int(row[4])
            bucket["cpu_system_ms"] += _safe_int(row[5])
            bucket["cpu_fg_ms"] += _safe_int(row[6])
            bucket["cpu_total_ms"] = bucket["cpu_user_ms"] + bucket["cpu_system_ms"]
        elif section == "nt" and len(row) >= 12:
            bucket["mobile_rx_bytes"] += _safe_int(row[4])
            bucket["mobile_tx_bytes"] += _safe_int(row[5])
            bucket["wifi_rx_bytes"] += _safe_int(row[6])
            bucket["wifi_tx_bytes"] += _safe_int(row[7])
            bucket["mobile_rx_packets"] += _safe_int(row[8])
            bucket["mobile_tx_packets"] += _safe_int(row[9])
            bucket["wifi_rx_packets"] += _safe_int(row[10])
            bucket["wifi_tx_packets"] += _safe_int(row[11])
            bucket["total_rx_bytes"] = bucket["mobile_rx_bytes"] + bucket["wifi_rx_bytes"]
            bucket["total_tx_bytes"] = bucket["mobile_tx_bytes"] + bucket["wifi_tx_bytes"]
        elif section == "fg" and len(row) >= 6:
            bucket["fg_time_ms"] += _safe_int(row[4])
            bucket["fg_count"] += _safe_int(row[5])
        elif section == "fgs" and len(row) >= 6:
            bucket["fgs_time_ms"] += _safe_int(row[4])
            bucket["fgs_count"] += _safe_int(row[5])
        elif section == "wl":
            _parse_wl_row(row, bucket)
        elif section == "apk" and len(row) >= 5:
            bucket["alarm_wakeups"] += _safe_int(row[4])
        elif section == "ble" and len(row) >= 6:
            bucket["ble_scan_ms"] += _safe_int(row[4])
            bucket["ble_scan_count"] += _safe_int(row[5])

    return {
        "global": global_info,
        "app": target_metrics,
        "bluetooth": bt_metrics,
    }


def compute_rates(snapshot: dict[str, Any], baseline: dict[str, Any] | None = None) -> dict[str, Any]:
    """Compute summary rates (mAh/hr, %/hr, CPU ms/hr, bytes/hr) for a snapshot or delta."""
    g = snapshot["global"]
    app = snapshot.get("app")
    bt = snapshot.get("bluetooth")
    batt = snapshot["battery"]

    elapsed_wall_s: float | None = None
    charge_delta_mah: float | None = None
    level_delta_pct: float | None = None

    if baseline is not None:
        t0 = baseline.get("captured_at_epoch_s")
        t1 = snapshot.get("captured_at_epoch_s")
        if isinstance(t0, (int, float)) and isinstance(t1, (int, float)) and t1 > t0:
            elapsed_wall_s = round(t1 - t0, 2)
        b_batt = baseline.get("battery") or {}
        if b_batt.get("charge_counter_uah") and batt.get("charge_counter_uah"):
            charge_delta_mah = round(
                (b_batt["charge_counter_uah"] - batt["charge_counter_uah"]) / 1000.0, 2
            )
        if "level_pct" in b_batt and "level_pct" in batt:
            level_delta_pct = round(b_batt["level_pct"] - batt["level_pct"], 2)

    battery_hours = g["battery_realtime_ms"] / 3_600_000.0 if g["battery_realtime_ms"] > 0 else 0.0
    if battery_hours <= 0 and elapsed_wall_s and elapsed_wall_s > 0:
        battery_hours = elapsed_wall_s / 3600.0

    capacity = g["estimated_capacity_mah"] or 0.0
    b_charging = bool((baseline or {}).get("battery", {}).get("is_charging", False)) if baseline else False
    any_charging = b_charging or bool(batt.get("is_charging", False))

    if g["total_discharge_mah"] > 0:
        phone_discharge_mah = g["total_discharge_mah"]
        phone_discharge_source = "batterystats_dc"
    elif charge_delta_mah is not None and charge_delta_mah > 0 and not any_charging:
        phone_discharge_mah = charge_delta_mah
        phone_discharge_source = "charge_counter_delta"
    else:
        phone_discharge_mah = g["total_discharge_mah"]
        phone_discharge_source = "batterystats_dc"

    def per_hour(val: float | int) -> float:
        return round(val / battery_hours, 3) if battery_hours > 0 else 0.0

    app_mah = app["estimated_mah"] if app else 0.0
    bt_mah = bt["estimated_mah"] if bt else 0.0
    app_pct_of_capacity = round((app_mah / capacity) * 100.0, 4) if capacity > 0 else 0.0
    phone_pct_per_hr = (
        round(((phone_discharge_mah / capacity) * 100.0) / battery_hours, 2)
        if (capacity > 0 and battery_hours > 0)
        else 0.0
    )

    return {
        "battery_window_hours": round(battery_hours, 4),
        "elapsed_wall_seconds": elapsed_wall_s,
        "charge_counter_delta_mah": charge_delta_mah,
        "battery_level_delta_pct": level_delta_pct,
        "phone_discharge_mah": round(phone_discharge_mah, 2),
        "phone_discharge_source": phone_discharge_source,
        "screen_off_discharge_mah": round(g.get("screen_off_discharge_mah", 0.0), 2),
        "phone_discharge_mah_per_hr": per_hour(phone_discharge_mah),
        "phone_discharge_pct_per_hr": phone_pct_per_hr,
        "app_mah": round(app_mah, 4),
        "app_mah_per_hr": per_hour(app_mah),
        "app_pct_of_capacity": app_pct_of_capacity,
        "app_pct_of_capacity_per_hr": per_hour(app_pct_of_capacity),
        "bluetooth_uid_mah": round(bt_mah, 4),
        "bluetooth_uid_mah_per_hr": per_hour(bt_mah),
        "app_cpu_ms_per_hr": per_hour(app["cpu_total_ms"]) if app else 0.0,
        "app_tx_bytes_per_hr": per_hour(app["total_tx_bytes"]) if app else 0.0,
        "app_rx_bytes_per_hr": per_hour(app["total_rx_bytes"]) if app else 0.0,
        "app_partial_wakelock_ms_per_hr": per_hour(app["partial_wakelock_ms"]) if app else 0.0,
        "app_alarm_wakeups_per_hr": per_hour(app["alarm_wakeups"]) if app else 0.0,
    }


def _fmt_duration_ms(ms: int) -> str:
    if ms < 1000:
        return f"{ms} ms"
    secs = ms / 1000.0
    if secs < 60:
        return f"{secs:.1f} s"
    mins = int(secs // 60)
    rem_s = int(secs % 60)
    if mins < 60:
        return f"{mins}m {rem_s}s"
    hrs = mins // 60
    rem_m = mins % 60
    return f"{hrs}h {rem_m}m {rem_s}s"


def _fmt_bytes(num: int) -> str:
    if num < 1024:
        return f"{num} B"
    if num < 1024 * 1024:
        return f"{num / 1024.0:.1f} KB"
    return f"{num / (1024.0 * 1024.0):.2f} MB"


def format_markdown(report: dict[str, Any]) -> str:
    """Format a GitHub-ready Markdown energy report (aligned with BasedHardware/omi#19565)."""
    dev = report["device"]
    g = report["global"]
    app = report.get("app")
    bt = report.get("bluetooth")
    batt = report["battery"]
    rates = report["rates"]
    state = report.get("state") or "unspecified"
    sim_flag = " *(simulated USB unplug via `dumpsys battery unplug`)*" if report.get("simulated_unplug") else ""

    screen_off_note = (
        f" (screen-off `{rates['screen_off_discharge_mah']:.1f} mAh`)"
        if rates.get("screen_off_discharge_mah", 0.0) > 0
        else ""
    )

    lines = [
        f"### Android Battery Benchmark — `{report['package']}` (`{state}`)",
        "",
        f"- **Device:** `{dev.get('model', 'unknown')}` (Android `{dev.get('android_release', '?')}`, build `{dev.get('build_id', g.get('build_end', '?'))}`)",
        f"- **App version:** `{dev.get('app_version', 'unknown')}` | **Capacity:** `{g['estimated_capacity_mah']:.0f} mAh`",
        f"- **On-battery window:** `{_fmt_duration_ms(g['battery_realtime_ms'])}` (`{rates['battery_window_hours']:.2f} h`){sim_flag}",
        f"- **Battery state at capture:** `{batt['level_pct']:.0f}%` (`{batt['charge_counter_mah']:.0f} mAh`, `{batt['voltage_mv']} mV`, `{batt['temperature_c']:.1f} °C`, charging=`{batt['is_charging']}`)",
        "",
        "| Metric | Window Total | Rate (/hr) |",
        "| --- | ---: | ---: |",
        f"| Whole-phone discharge | `{rates['phone_discharge_mah']:.1f} mAh`{screen_off_note} | `{rates['phone_discharge_mah_per_hr']:.1f} mAh/hr` (`{rates['phone_discharge_pct_per_hr']:.2f}%/hr`) |",
    ]
    if app is not None:
        pb = app.get("power_breakdown") or {}
        pb_note = ""
        if pb:
            parts = [f"{k.replace('_mah', '')}={v:.3f}" for k, v in pb.items() if k != "total_mah"]
            if parts:
                pb_note = " (" + ", ".join(parts) + ")"
        lines.extend(
            [
                f"| App UID (`{app['uid_label']}`) estimated energy | `{app['estimated_mah']:.3f} mAh`{pb_note} | `{rates['app_mah_per_hr']:.3f} mAh/hr` (`{rates['app_pct_of_capacity_per_hr']:.3f}%/hr`) |",
                f"| App CPU (user + sys) | `{_fmt_duration_ms(app['cpu_total_ms'])}` (`u={app['cpu_user_ms']}ms`, `s={app['cpu_system_ms']}ms`) | `{rates['app_cpu_ms_per_hr']:.0f} ms/hr` |",
                f"| App partial wakelocks | `{_fmt_duration_ms(app['partial_wakelock_ms'])}` (`{app['partial_wakelock_count']}x`) | `{rates['app_partial_wakelock_ms_per_hr']:.0f} ms/hr` |",
                f"| App alarm wakeups | `{app['alarm_wakeups']}` | `{rates['app_alarm_wakeups_per_hr']:.1f}/hr` |",
                f"| App network TX / RX | `{_fmt_bytes(app['total_tx_bytes'])}` / `{_fmt_bytes(app['total_rx_bytes'])}` | `{_fmt_bytes(int(rates['app_tx_bytes_per_hr']))}/hr` / `{_fmt_bytes(int(rates['app_rx_bytes_per_hr']))}/hr` |",
                f"| App foreground / FGS time | `{_fmt_duration_ms(app['fg_time_ms'])}` / `{_fmt_duration_ms(app['fgs_time_ms'])}` | — |",
            ]
        )
        if app["ble_scan_count"] > 0 or app["ble_scan_ms"] > 0:
            lines.append(
                f"| App BLE scans | `{_fmt_duration_ms(app['ble_scan_ms'])}` (`{app['ble_scan_count']}x`) | — |"
            )
    else:
        lines.append(f"| App UID (`{report['package']}`) | *not found in batterystats* | — |")

    if bt is not None:
        lines.append(
            f"| System Bluetooth (`UID {bt['uid']}`) | `{bt['estimated_mah']:.3f} mAh` (`cpu={_fmt_duration_ms(bt['cpu_total_ms'])}`) | `{rates['bluetooth_uid_mah_per_hr']:.3f} mAh/hr` |"
        )

    return "\n".join(lines)


def format_human(report: dict[str, Any]) -> str:
    """Format a compact terminal summary."""
    dev = report["device"]
    g = report["global"]
    app = report.get("app")
    bt = report.get("bluetooth")
    batt = report["battery"]
    rates = report["rates"]

    lines = [
        f"Device:   {dev.get('model', 'unknown')} (Android {dev.get('android_release', '?')}, {dev.get('build_id', g.get('build_end', '?'))})",
        f"Package:  {report['package']} ({dev.get('app_version', 'unknown')})",
        f"State:    {report.get('state') or 'unspecified'}",
        f"Window:   {_fmt_duration_ms(g['battery_realtime_ms'])} on battery ({rates['battery_window_hours']:.2f} h), capacity {g['estimated_capacity_mah']:.0f} mAh",
        f"Battery:  {batt['level_pct']:.0f}% ({batt['charge_counter_mah']:.0f} mAh, {batt['voltage_mv']} mV, {batt['temperature_c']:.1f} C, charging={batt['is_charging']})",
        f"Phone:    {rates['phone_discharge_mah']:.1f} mAh (screen-off {rates['screen_off_discharge_mah']:.1f} mAh; {rates['phone_discharge_mah_per_hr']:.1f} mAh/hr, {rates['phone_discharge_pct_per_hr']:.2f}%/hr)",
    ]
    if app is not None:
        lines.extend(
            [
                f"App UID:  {app['uid_label']} ({app['uid']})",
                f"  Power:  {app['estimated_mah']:.3f} mAh ({rates['app_mah_per_hr']:.3f} mAh/hr, {rates['app_pct_of_capacity_per_hr']:.3f}%/hr)",
                f"  CPU:    {_fmt_duration_ms(app['cpu_total_ms'])} (user={app['cpu_user_ms']}ms, sys={app['cpu_system_ms']}ms; {rates['app_cpu_ms_per_hr']:.0f} ms/hr)",
                f"  Locks:  partial={_fmt_duration_ms(app['partial_wakelock_ms'])} ({app['partial_wakelock_count']}x), wakeups={app['alarm_wakeups']}",
                f"  Net:    TX={_fmt_bytes(app['total_tx_bytes'])} ({_fmt_bytes(int(rates['app_tx_bytes_per_hr']))}/hr), RX={_fmt_bytes(app['total_rx_bytes'])} ({_fmt_bytes(int(rates['app_rx_bytes_per_hr']))}/hr)",
                f"  FG/FGS: fg={_fmt_duration_ms(app['fg_time_ms'])} ({app['fg_count']}x), fgs={_fmt_duration_ms(app['fgs_time_ms'])} ({app['fgs_count']}x)",
            ]
        )
        if app["wakelocks"]:
            top = sorted(app["wakelocks"].items(), key=lambda kv: kv[1]["ms"], reverse=True)[:5]
            summary = ", ".join(f"{k}={_fmt_duration_ms(v['ms'])}({v['count']}x)" for k, v in top)
            lines.append(f"  Top WL: {summary}")
    else:
        lines.append(f"App UID:  {report['package']} not present in batterystats (launch app or reset stats)")

    if bt is not None:
        lines.append(
            f"BT UID:   {bt['estimated_mah']:.3f} mAh ({rates['bluetooth_uid_mah_per_hr']:.3f} mAh/hr), CPU={_fmt_duration_ms(bt['cpu_total_ms'])}"
        )

    if batt["is_charging"] and not report.get("simulated_unplug"):
        lines.append(
            "Note:     Device is currently charging; for clean discharge runs unplug Pixel (use wireless ADB) or pass --unplug-sim."
        )
    return "\n".join(lines)


def _adb_cmd(serial: str | None, *args: str) -> list[str]:
    cmd = ["adb"]
    if serial:
        cmd.extend(["-s", serial])
    cmd.extend(args)
    return cmd


def _run_adb(serial: str | None, *args: str) -> str:
    proc = subprocess.run(
        _adb_cmd(serial, *args),
        capture_output=True,
        text=True,
        check=False,
    )
    if proc.returncode != 0:
        err = (proc.stderr or proc.stdout).strip()
        raise RuntimeError(f"adb {' '.join(args)} failed (exit {proc.returncode}): {err}")
    return proc.stdout


def collect_device_info(serial: str | None, package: str) -> dict[str, str]:
    model = _run_adb(serial, "shell", "getprop", "ro.product.model").strip()
    release = _run_adb(serial, "shell", "getprop", "ro.build.version.release").strip()
    build_id = _run_adb(serial, "shell", "getprop", "ro.build.id").strip()
    pkg_dump = _run_adb(serial, "shell", "dumpsys", "package", package)
    ver_name = ""
    ver_code = ""
    for line in pkg_dump.splitlines():
        s = line.strip()
        if s.startswith("versionName=") and not ver_name:
            ver_name = s.split("=", 1)[1].strip()
        elif "versionCode=" in s and not ver_code:
            m = re.search(r"versionCode=(\d+)", s)
            if m:
                ver_code = m.group(1)
    app_version = f"{ver_name}+{ver_code}" if ver_name and ver_code else (ver_name or "unknown")
    return {
        "model": model or "unknown",
        "android_release": release or "unknown",
        "build_id": build_id or "unknown",
        "app_version": app_version,
    }


def capture_snapshot(
    serial: str | None,
    package: str,
    state: str = "",
    baseline: dict[str, Any] | None = None,
    simulated_unplug: bool = False,
) -> dict[str, Any]:
    device_info = collect_device_info(serial, package)
    battery_text = _run_adb(serial, "shell", "dumpsys", "battery")
    checkin_text = _run_adb(serial, "shell", "dumpsys", "batterystats", "--checkin")
    human_text = _run_adb(serial, "shell", "dumpsys", "batterystats", "--charged", package)

    battery = parse_battery_service(battery_text)
    parsed = parse_checkin(checkin_text, package)
    if parsed["app"] is not None:
        parsed["app"]["power_breakdown"] = parse_uid_power_breakdown(
            human_text, parsed["app"]["uid"]
        )

    now = time.time()
    report: dict[str, Any] = {
        "captured_at_utc": dt.datetime.fromtimestamp(now, tz=dt.timezone.utc).isoformat(),
        "captured_at_epoch_s": round(now, 3),
        "package": package,
        "state": state,
        "simulated_unplug": simulated_unplug,
        "device": device_info,
        "battery": battery,
        "global": parsed["global"],
        "app": parsed["app"],
        "bluetooth": parsed["bluetooth"],
    }
    report["rates"] = compute_rates(report, baseline=baseline)
    return report


def _emit_report(report: dict[str, Any], args: argparse.Namespace) -> None:
    if args.out:
        out_path = Path(args.out)
        out_path.parent.mkdir(parents=True, exist_ok=True)
        out_path.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    if args.json:
        print(json.dumps(report, indent=2))
    elif args.markdown:
        print(format_markdown(report))
    else:
        print(format_human(report))


def cmd_snapshot(args: argparse.Namespace) -> int:
    baseline = None
    if args.since:
        baseline = json.loads(Path(args.since).read_text(encoding="utf-8"))
    report = capture_snapshot(
        serial=args.serial,
        package=args.package,
        state=args.state,
        baseline=baseline,
    )
    _emit_report(report, args)
    return 0


def cmd_reset(args: argparse.Namespace) -> int:
    _run_adb(args.serial, "shell", "dumpsys", "batterystats", "--reset")
    battery = parse_battery_service(_run_adb(args.serial, "shell", "dumpsys", "battery"))
    now = time.time()
    marker = {
        "captured_at_utc": dt.datetime.fromtimestamp(now, tz=dt.timezone.utc).isoformat(),
        "captured_at_epoch_s": round(now, 3),
        "package": args.package,
        "state": args.state,
        "battery": battery,
    }
    if args.out:
        out_path = Path(args.out)
        out_path.parent.mkdir(parents=True, exist_ok=True)
        out_path.write_text(json.dumps(marker, indent=2) + "\n", encoding="utf-8")
    print(
        f"Reset Android batterystats (level={battery['level_pct']:.0f}%, "
        f"charge={battery['charge_counter_mah']:.0f} mAh, charging={battery['is_charging']})."
    )
    if battery["is_charging"]:
        print(
            "Tip: Unplug USB (or connect over wireless ADB) before starting your measurement window "
            "so Android records true on-battery discharge."
        )
    return 0


def cmd_run(args: argparse.Namespace) -> int:
    if not args.no_reset:
        _run_adb(args.serial, "shell", "dumpsys", "batterystats", "--reset")

    if args.unplug_sim:
        _run_adb(args.serial, "shell", "dumpsys", "battery", "unplug")

    try:
        start_battery = parse_battery_service(_run_adb(args.serial, "shell", "dumpsys", "battery"))
        start_now = time.time()
        baseline = {
            "captured_at_epoch_s": round(start_now, 3),
            "battery": start_battery,
        }
        if args.duration > 0:
            print(
                f"Benchmarking '{args.package}' (state={args.state or 'unspecified'}) "
                f"for {args.duration}s (start={start_battery['level_pct']:.0f}%, "
                f"{start_battery['charge_counter_mah']:.0f} mAh)...",
                file=sys.stderr,
            )
            time.sleep(args.duration)
        else:
            print(
                f"Benchmark started for '{args.package}' (state={args.state or 'unspecified'}). "
                "Press Enter when ready to capture report...",
                file=sys.stderr,
            )
            input()

        report = capture_snapshot(
            serial=args.serial,
            package=args.package,
            state=args.state,
            baseline=baseline,
            simulated_unplug=args.unplug_sim,
        )
        _emit_report(report, args)
        return 0
    finally:
        if args.unplug_sim:
            try:
                _run_adb(args.serial, "shell", "dumpsys", "battery", "reset")
            except RuntimeError as exc:
                print(f"Warning: failed to reset simulated battery state: {exc}", file=sys.stderr)


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="Android Pixel battery & energy benchmark CLI for Omi companion apps.",
    )
    parser.add_argument(
        "--package",
        default=os.environ.get("OMI_ANDROID_PACKAGE", DEFAULT_PACKAGE),
        help=f"Android package name to inspect (default: {DEFAULT_PACKAGE})",
    )
    parser.add_argument(
        "--serial",
        default=os.environ.get("ADB_SERIAL") or None,
        help="Optional ADB device serial (-s)",
    )
    sub = parser.add_subparsers(dest="command", required=True)

    p_snap = sub.add_parser("snapshot", help="Capture read-only batterystats snapshot")
    p_snap.add_argument("--state", default="", help="Benchmark state label (e.g. live-speech, connected-silence)")
    p_snap.add_argument("--since", default="", help="Optional baseline JSON file from `reset --out`")
    p_snap.add_argument("--out", default="", help="Optional path to save JSON report")
    p_snap.add_argument("--json", action="store_true", help="Emit JSON output")
    p_snap.add_argument("--markdown", action="store_true", help="Emit GitHub-ready Markdown table")
    p_snap.set_defaults(func=cmd_snapshot)

    p_reset = sub.add_parser("reset", help="Reset Android batterystats before a timed run")
    p_reset.add_argument("--state", default="", help="Optional benchmark state label")
    p_reset.add_argument("--out", default="", help="Optional path to save start baseline JSON")
    p_reset.set_defaults(func=cmd_reset)

    p_run = sub.add_parser("run", help="Run a timed benchmark window and emit energy report")
    p_run.add_argument(
        "--duration",
        type=int,
        default=1800,
        help="Duration in seconds (default: 1800 = 30 min; pass 0 to stop interactively on Enter)",
    )
    p_run.add_argument("--state", default="", help="Benchmark state label (e.g. live-speech, connected-silence)")
    p_run.add_argument("--no-reset", action="store_true", help="Skip `dumpsys batterystats --reset` before run")
    p_run.add_argument(
        "--unplug-sim",
        action="store_true",
        help="Simulate battery unplug over USB via `dumpsys battery unplug` (always restored on exit)",
    )
    p_run.add_argument("--out", default="", help="Optional path to save JSON report")
    p_run.add_argument("--json", action="store_true", help="Emit JSON output")
    p_run.add_argument("--markdown", action="store_true", help="Emit GitHub-ready Markdown table")
    p_run.set_defaults(func=cmd_run)

    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    try:
        return int(args.func(args))
    except RuntimeError as exc:
        print(f"Error: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
