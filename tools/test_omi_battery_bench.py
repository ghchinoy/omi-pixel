import importlib.util
from pathlib import Path
import unittest


def _load_module():
    path = Path(__file__).resolve().parent / "omi-battery-bench.py"
    spec = importlib.util.spec_from_file_location("omi_battery_bench", path)
    assert spec is not None and spec.loader is not None
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


BENCH = _load_module()

SAMPLE_BATTERY = """Current Battery Service state:
  AC powered: false
  USB powered: false
  Wireless powered: false
  Dock powered: false
  Charge counter: 4010000
  level: 84
  scale: 100
  voltage: 4349
  temperature: 292
"""

SAMPLE_CHECKIN = """9,0,i,vers,36,216,CD1A.260618.001.C2,CP4A.261205.008.B2
9,0,i,uid,1002,com.google.android.bluetooth
9,0,i,uid,10509,com.ghchinoy.omi_pixel
9,0,l,bt,0,3600000,1800000,3600000,1800000,1798474074115,3000000,1200000,4895,4882500,4882500,900000
9,0,l,dc,82,84,2,1,110,65,2,30,0,40
9,1002,l,pwi,uid,12.5,0,0,0
9,1002,l,cpu,2500,1200,0
9,10509,l,pwi,uid,4.25,0,0.5,4.25
9,10509,l,nt,1000,2000,112880,12946,10,20,108,60,0,0,0,0,0,0,0,0,0,144,0,0,0,2
9,10509,l,wl,*omi_ble_stream*,0,f,0,0,0,0,0,15000,p,12,0,0,0,bp,0,0,0,0,0,w,0,0,0,0
9,10509,l,wl,*foreground_audio*,500,f,1,0,0,0,0,5000,p,4,0,0,0,bp,0,0,0,0,0,w,0,0,0,0
9,10509,l,fg,40289,2
9,10509,l,fgs,1800000,1
9,10509,l,cpu,3956,1359,2100
9,10509,l,apk,3,com.ghchinoy.omi_pixel,0
9,10509,l,ble,8000,2,0,0
"""

SAMPLE_HUMAN = """  Estimated power use (mAh):
  UID u0a509: 4.25 fg: 0.422 (40s 289ms) bg: 0.0481 (5m 0s) fgs: 3.78 (30m 0s) cached: 0.0012 (29m 0s)
"""


class OmiBatteryBenchTest(unittest.TestCase):
    def test_format_android_uid(self):
        self.assertEqual(BENCH.format_android_uid(10509), "u0a509")
        self.assertEqual(BENCH.format_android_uid(1002), "1002")
        self.assertEqual(BENCH.format_android_uid(110042), "u1a42")

    def test_parse_battery_service(self):
        batt = BENCH.parse_battery_service(SAMPLE_BATTERY)
        self.assertEqual(batt["level_pct"], 84.0)
        self.assertEqual(batt["charge_counter_uah"], 4010000)
        self.assertEqual(batt["charge_counter_mah"], 4010.0)
        self.assertEqual(batt["voltage_mv"], 4349)
        self.assertEqual(batt["temperature_c"], 29.2)
        self.assertFalse(batt["is_charging"])

    def test_parse_checkin_and_power_breakdown(self):
        parsed = BENCH.parse_checkin(SAMPLE_CHECKIN, "com.ghchinoy.omi_pixel")
        g = parsed["global"]
        self.assertEqual(g["build_end"], "CP4A.261205.008.B2")
        self.assertEqual(g["battery_realtime_ms"], 3600000)
        self.assertEqual(g["estimated_capacity_mah"], 4895.0)
        self.assertEqual(g["total_discharge_mah"], 110.0)

        app = parsed["app"]
        self.assertIsNotNone(app)
        self.assertEqual(app["uid"], 10509)
        self.assertEqual(app["uid_label"], "u0a509")
        self.assertAlmostEqual(app["estimated_mah"], 4.25)
        self.assertEqual(app["cpu_user_ms"], 3956)
        self.assertEqual(app["cpu_system_ms"], 1359)
        self.assertEqual(app["cpu_total_ms"], 5315)
        self.assertEqual(app["total_rx_bytes"], 113880)
        self.assertEqual(app["total_tx_bytes"], 14946)
        self.assertEqual(app["fg_time_ms"], 40289)
        self.assertEqual(app["fgs_time_ms"], 1800000)
        self.assertEqual(app["partial_wakelock_ms"], 20000)
        self.assertEqual(app["partial_wakelock_count"], 16)
        self.assertEqual(app["full_wakelock_ms"], 500)
        self.assertEqual(app["alarm_wakeups"], 3)
        self.assertEqual(app["ble_scan_ms"], 8000)
        self.assertEqual(app["ble_scan_count"], 2)
        self.assertIn("*omi_ble_stream*", app["wakelocks"])

        bt = parsed["bluetooth"]
        self.assertEqual(bt["uid"], 1002)
        self.assertAlmostEqual(bt["estimated_mah"], 12.5)
        self.assertEqual(bt["cpu_total_ms"], 3700)

        pb = BENCH.parse_uid_power_breakdown(SAMPLE_HUMAN, 10509)
        self.assertAlmostEqual(pb["total_mah"], 4.25)
        self.assertAlmostEqual(pb["fgs_mah"], 3.78)
        self.assertAlmostEqual(pb["fg_mah"], 0.422)

    def test_compute_rates_and_markdown_output(self):
        parsed = BENCH.parse_checkin(SAMPLE_CHECKIN, "com.ghchinoy.omi_pixel")
        parsed["app"]["power_breakdown"] = BENCH.parse_uid_power_breakdown(SAMPLE_HUMAN, 10509)
        report = {
            "captured_at_utc": "2026-12-28T23:15:00+00:00",
            "captured_at_epoch_s": 10003600.0,
            "package": "com.ghchinoy.omi_pixel",
            "state": "live-speech",
            "simulated_unplug": False,
            "device": {
                "model": "Pixel 11 Pro",
                "android_release": "17",
                "build_id": "CP4A.261205.008.B2",
                "app_version": "0.6.1+23",
            },
            "battery": BENCH.parse_battery_service(SAMPLE_BATTERY),
            "global": parsed["global"],
            "app": parsed["app"],
            "bluetooth": parsed["bluetooth"],
        }
        baseline = {
            "captured_at_epoch_s": 10000000.0,
            "battery": {"charge_counter_uah": 4135000, "level_pct": 86.0, "is_charging": True},
        }
        report["rates"] = BENCH.compute_rates(report, baseline=baseline)

        self.assertAlmostEqual(report["rates"]["battery_window_hours"], 1.0)
        self.assertAlmostEqual(report["rates"]["charge_counter_delta_mah"], 125.0)
        # Prefers Android on-battery `dc` counter (110 mAh) over raw charge_counter delta
        # so brief USB charging around reset/snapshot never skews whole-phone discharge.
        self.assertEqual(report["rates"]["phone_discharge_source"], "batterystats_dc")
        self.assertAlmostEqual(report["rates"]["phone_discharge_mah"], 110.0)
        self.assertAlmostEqual(report["rates"]["screen_off_discharge_mah"], 65.0)
        self.assertAlmostEqual(report["rates"]["phone_discharge_mah_per_hr"], 110.0)
        self.assertAlmostEqual(report["rates"]["app_mah_per_hr"], 4.25)
        self.assertAlmostEqual(report["rates"]["bluetooth_uid_mah_per_hr"], 12.5)

        md = BENCH.format_markdown(report)
        self.assertIn("### Android Battery Benchmark — `com.ghchinoy.omi_pixel` (`live-speech`)", md)
        self.assertIn("`110.0 mAh` (screen-off `65.0 mAh`)", md)
        self.assertIn("`110.0 mAh/hr`", md)
        self.assertIn("`4.250 mAh/hr`", md)
        self.assertIn("`UID 1002`", md)
        self.assertIn("fgs=3.780", md)

        human = BENCH.format_human(report)
        self.assertIn("Pixel 11 Pro", human)
        self.assertIn("*omi_ble_stream*", human)

    def test_compute_rates_falls_back_to_charge_delta_only_when_unplugged(self):
        parsed = BENCH.parse_checkin(SAMPLE_CHECKIN, "com.ghchinoy.omi_pixel")
        parsed["global"]["total_discharge_mah"] = 0.0
        report = {
            "captured_at_epoch_s": 10003600.0,
            "battery": BENCH.parse_battery_service(SAMPLE_BATTERY),
            "global": parsed["global"],
            "app": parsed["app"],
            "bluetooth": parsed["bluetooth"],
        }
        unplugged_base = {
            "captured_at_epoch_s": 10000000.0,
            "battery": {"charge_counter_uah": 4070000, "level_pct": 85.0, "is_charging": False},
        }
        rates = BENCH.compute_rates(report, baseline=unplugged_base)
        self.assertEqual(rates["phone_discharge_source"], "charge_counter_delta")
        self.assertAlmostEqual(rates["phone_discharge_mah"], 60.0)

        charging_base = {
            "captured_at_epoch_s": 10000000.0,
            "battery": {"charge_counter_uah": 4070000, "level_pct": 85.0, "is_charging": True},
        }
        rates_charging = BENCH.compute_rates(report, baseline=charging_base)
        self.assertEqual(rates_charging["phone_discharge_source"], "batterystats_dc")
        self.assertAlmostEqual(rates_charging["phone_discharge_mah"], 0.0)


if __name__ == "__main__":
    unittest.main()
