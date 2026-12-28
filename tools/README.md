# Omi-Pixel Tools (`tools/`)

Standalone hardware and developer CLI utilities for working with [Omi](https://www.omi.me/) wearables alongside Omi-Pixel.

- **Cloud / GCP provisioning & deployment scripts** live in [`infra/`](../infra/).
- **Wearable & local developer utilities** live here in `tools/` and are exposed through the root [`Makefile`](../Makefile) (`make help`).

---

## `omi-firmware.py` — BLE Firmware Inspector & OTA Fetcher

Inspects nearby Omi wearables (CV1 & DevKit 2) over Bluetooth LE, reads standard BLE **Device Information Service (`0x180A`)** metadata (`0x2A24` Model, `0x2A26` Firmware Revision, `0x2A27` Hardware Revision, `0x2A29` Manufacturer), checks upstream [`BasedHardware/omi`](https://github.com/BasedHardware/omi/releases) releases, computes required step-up upgrade chains, downloads the OTA ZIP(s), and pushes them to a USB-connected Pixel via `adb push`.

Uses [PEP 723](https://peps.python.org/pep-0723/) inline script metadata, so [`uv`](https://docs.astral.sh/uv/) manages `bleak` automatically with zero global Python installs.

### Quick Usage

```bash
# Scan nearby Omi over Mac BLE and check for firmware updates
make check-omi-firmware

# Download required step-up OTA ZIP(s) into .cache/omi-firmware/ and push to Pixel Downloads
make fetch-omi-firmware

# Offline / explicit check without BLE scanning
make check-omi-firmware FROM=3.0.18 MODEL=cv1
make fetch-omi-firmware FROM=3.0.18 MODEL=cv1

# Machine-readable JSON output
make check-omi-firmware JSON=1
```

Direct invocation:

```bash
uv run tools/omi-firmware.py check --timeout 8
uv run tools/omi-firmware.py fetch --out .cache/omi-firmware --no-push
```

### How Upstream Step-Up Upgrades Work (`minimum_firmware_required`)

If you browse [`BasedHardware/omi/releases`](https://github.com/BasedHardware/omi/releases) in a web browser, **step-up requirements are invisible in the rendered Markdown**. Upstream embeds machine-readable gating metadata inside an HTML comment at the bottom of each release body:

```html
<!-- KEY_VALUE_START
release_firmware_version:3.0.26
minimum_firmware_required:3.0.21
is_legacy_secure_dfu:False
blocked:false
changelog:...
KEY_VALUE_END -->
```

- The official Omi mobile app queries Omi's backend (`backend/routers/firmware.py`), which filters releases where `release_version > current_version` **and** `current_version >= minimum_firmware_required`, returning the highest eligible hop. After that hop flashes and reboots, the app checks again and offers the next hop.
- **`omi-firmware.py` mirrors that exact eligibility algorithm** (`compute_upgrade_chain`) and solves the **entire multi-hop chain upfront** (for example, `v3.0.18 → v3.0.24 → v3.0.26` or `v3.0.18 → v3.0.21 → v3.0.26`), skipping `blocked:true`, draft, and prerelease tags.
- *(Note: If a future upstream release introduces a `required_bootloader_sha256` gate in `KEY_VALUE_START`, verify your pendant's bootloader before flashing manually.)*

### Flashing on Android Without the Official Omi App

1. Install **nRF Connect Device Manager** from Google Play (by **Nordic Semiconductor ASA**, package `no.nordicsemi.android.nrfconnectdevicemanager`). It natively supports Zephyr MCUmgr/SMP multi-image `manifest.json` bundles (including dual-core nRF5340 app + `ipc_radio.bin` BLE radio updates).
2. Disconnect/close **Omi-Pixel** so the pendant advertises freely (Omi holds only one active BLE connection at a time).
3. Run `make fetch-omi-firmware` to download and `adb push` the required OTA ZIP(s) into `/sdcard/Download/`.
4. Open **nRF Connect Device Manager** → select your Omi pendant → **Image** tab → pick each ZIP **in order** → **Start** (**Test and Confirm**).
   - **Dual-core ZIPs** (containing `ipc_radio.bin` for `nrf5340/cpunet`, flagged as `DUAL-CORE` by `fetch-omi-firmware`): wait **~20–30 seconds after 100%** for the radio core copy and reboot before flashing the next step.
   - **Anti-rollback:** Omi CV1's MCUboot enforces `CONFIG_MCUBOOT_DOWNGRADE_PREVENTION=y` — once upgraded over BLE, you cannot downgrade to a lower `X.Y.Z` without SWD/J-Link.
   - **Stale BLE pairing (`CBErrorDomain Code=14` / `Peer removed pairing information`):** Omi CV1 firmware `>= v3.0.19` removed BLE bond-key persistence. If macOS or Android rejects reconnection after crossing `v3.0.19`, forget the old **`Omi`** entry in system Bluetooth settings and scan again (`v3.0.26+` advertises as **`Omi <4-hex>`**).

---

## `omi-battery-bench.py` — Android Pixel Battery & Energy Benchmark CLI

Captures reproducible Android battery, power, CPU, wakelock, alarm wakeup, and network traffic metrics over ADB using `dumpsys battery`, `dumpsys batterystats --checkin`, and `dumpsys batterystats --charged <pkg>`.

Zero external dependencies — runs with plain `python3` (no `uv` or third-party packages needed). Defaults to `com.ghchinoy.omi_pixel`, and accepts `--package` / `PKG=` to benchmark any Android companion app (including upstream Omi builds for [`BasedHardware/omi#19565`](https://github.com/BasedHardware/omi/issues/19565)).

### Quick Usage

```bash
# Read-only snapshot of current batterystats since last charge
make bench-battery

# GitHub-ready Markdown report with state label
make bench-battery STATE=baseline MD=1

# JSON output saved to a file
make bench-battery JSON=1 OUT=.cache/battery-baseline.json

# Benchmark another package (e.g. upstream Omi app)
make bench-battery PKG=com.friend.ios.dev STATE=connected-silence MD=1
```

### Clean Unplugged Measurement Workflow (Recommended for `#19565`)

Android only accumulates true on-battery discharge while the phone is **not charging**. Over USB, the host charges the battery, so choose one of two clean workflows:

1. **Best (true unplugged discharge):**
   ```bash
   # 1. Reset batterystats while plugged in (saves starting charge counter µAh)
   python3 tools/omi-battery-bench.py reset --out /tmp/omi-start.json

   # 2. Unplug USB and run the target state for 30+ minutes
   #    (e.g. disconnected-idle, connected-muted, live-speech,
   #     connected-silence, offline-catch-up, weak-network)

   # 3. Plug USB back in (or keep wireless ADB attached) and capture delta
   python3 tools/omi-battery-bench.py snapshot --since /tmp/omi-start.json --state live-speech --markdown
   ```
2. **USB-tethered quick smoke test (`--unplug-sim`):**
   ```bash
   make bench-battery CMD=run DURATION=300 STATE=live-speech UNPLUG=1 MD=1
   ```
   `--unplug-sim` runs `adb shell dumpsys battery unplug` for the timed window and **always restores `dumpsys battery reset`** in a `finally:` block. Note that USB still physically supplies current, so `dumpsys batterystats` estimated mAh / CPU / wakelocks / network bytes are meaningful, while raw coulomb-counter (`Charge counter` µAh) discharge requires physical unplugging.

### Bluetooth Stack Attribution (`UID 1002`)

Android attributes BLE radio and GATT transport overhead to the system Bluetooth UID (`1002`, `com.google.android.bluetooth`) rather than the app UID (`u0aXXX`). `omi-battery-bench.py` reports **both** the target app UID and `UID 1002` so BLE streaming changes (such as CV1 firmware power optimizations) are visible end-to-end.

---

## Testing

Unit tests use only the Python standard library (zero network, ADB, or BLE hardware required):

```bash
python3 -m unittest discover -s tools -p 'test_*.py' -v
```
