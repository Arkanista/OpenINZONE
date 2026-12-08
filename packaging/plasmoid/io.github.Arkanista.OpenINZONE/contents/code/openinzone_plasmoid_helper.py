#!/usr/bin/env python3
"""Zero-dependency helper bridging KDE Plasma 6 Plasmoid with OpenINZONE."""

from __future__ import annotations

import argparse
import json
import os
from pathlib import Path
import shutil
import socket
import subprocess
import tempfile
import time

APP_ID = "openinzone"
FLATPAK_APP_ID = "io.github.Arkanista.OpenINZONE"
STATUS_FILENAME = "openinzone-status.json"
STATUS_SCHEMA_VERSION = 1
MAX_SNAPSHOT_AGE_SEC = 35.0

ANC_MODES = {
    "1": "anc",
    "anc": "anc",
    "noise_canceling": "anc",
    "nc": "anc",
    "2": "ambient",
    "ambient": "ambient",
    "ambient_aware": "ambient",
    "3": "custom",
    "custom": "custom",
    "talk_thru": "custom",
    "talkthru": "custom",
    "0": "off",
    "off": "off",
}


def _candidate_runtime_dirs() -> list[Path]:
    dirs: list[Path] = []
    xdg_runtime = os.environ.get("XDG_RUNTIME_DIR")
    if xdg_runtime:
        dirs.append(Path(xdg_runtime))
        dirs.append(Path(xdg_runtime) / "app" / FLATPAK_APP_ID)
    dirs.append(Path(tempfile.gettempdir()) / f"openinzone-{os.getuid()}")

    deduped: list[Path] = []
    seen: set[str] = set()
    for d in dirs:
        s = str(d)
        if s not in seen:
            seen.add(s)
            deduped.append(d)
    return deduped


def _pid_is_alive(pid: int) -> bool:
    if pid <= 0:
        return False
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        return True
    except OSError:
        return False
    return True


def _empty_status(source: str = "none") -> dict[str, object]:
    return {
        "schema": STATUS_SCHEMA_VERSION,
        "version": "",
        "source": source,
        "app_running": False,
        "demo": False,
        "pid": 0,
        "ts": time.time(),
        "status_code": "disconnected",
        "connected": False,
        "earbuds_connected": False,
        "is_buds": True,
        "permission_denied": False,
        "device_name": "",
        "usb_pid": "",
        "hidraw_path": "",
        "firmware": "",
        "anc_mode": "unknown",
        "ambient_level": 50,
        "voice_focus": False,
        "battery": {
            "headset": None,
            "left": None,
            "right": None,
            "case": None,
            "headset_charging": False,
            "left_charging": False,
            "right_charging": False,
            "case_charging": False,
            "updated_at": 0.0,
        },
        "audio": {
            "available": False,
            "card_name": "",
            "output_volume": 0,
            "output_max": 30,
            "output_muted": False,
            "mic_volume": 0,
            "mic_muted": False,
        },
    }


def read_live_snapshot(max_age_sec: float = MAX_SNAPSHOT_AGE_SEC) -> dict[str, object] | None:
    now = time.time()
    newest: dict[str, object] | None = None
    newest_ts = float("-inf")

    for base in _candidate_runtime_dirs():
        path = base / STATUS_FILENAME
        try:
            parsed = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            continue
        if not isinstance(parsed, dict) or parsed.get("schema") != STATUS_SCHEMA_VERSION:
            continue
        ts = parsed.get("ts")
        if not isinstance(ts, (int, float)) or isinstance(ts, bool):
            continue
        if (now - float(ts)) > max_age_sec:
            continue
        if parsed.get("app_running"):
            pid = parsed.get("pid")
            if isinstance(pid, bool) or not isinstance(pid, int) or not _pid_is_alive(pid):
                continue
        if float(ts) > newest_ts:
            newest = parsed
            newest_ts = float(ts)

    return newest


def send_ipc(command: str) -> bool:
    payload = (command.strip() + "\n").encode("utf-8")
    for base in _candidate_runtime_dirs():
        sock_path = base / f"{APP_ID}.sock"
        if not sock_path.exists():
            continue
        cli = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        try:
            cli.settimeout(0.5)
            cli.connect(str(sock_path))
            cli.sendall(payload)
            return True
        except OSError:
            continue
        finally:
            cli.close()
    return False


def _has_flatpak_openinzone() -> bool:
    flatpak = shutil.which("flatpak")
    if not flatpak:
        return False
    try:
        res = subprocess.run(
            [flatpak, "info", FLATPAK_APP_ID],
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            timeout=2.0,
            check=False,
        )
        return res.returncode == 0
    except (OSError, subprocess.SubprocessError):
        return False


def _probe_command(*extra_args: str) -> list[str] | None:
    bin_path = shutil.which("openinzone")
    if bin_path:
        return [bin_path, *extra_args]
    if _has_flatpak_openinzone():
        flatpak = shutil.which("flatpak")
        if flatpak:
            return [flatpak, "run", FLATPAK_APP_ID, *extra_args]
    return None


def run_probe_json() -> dict[str, object] | None:
    cmd = _probe_command("--status-json")
    if not cmd:
        return None
    try:
        res = subprocess.run(
            cmd,
            capture_output=True,
            text=True,
            timeout=6.0,
            check=False,
        )
    except (OSError, subprocess.SubprocessError):
        return None
    if res.returncode != 0 or not res.stdout.strip():
        return None
    try:
        parsed = json.loads(res.stdout)
    except ValueError:
        return None
    return parsed if isinstance(parsed, dict) else None


def read_sysfs_fallback() -> dict[str, object] | None:
    psy_root = Path("/sys/class/power_supply")
    if not psy_root.is_dir():
        return None

    nodes = sorted(psy_root.glob("inzone_battery_*"))
    if not nodes:
        return None

    status = _empty_status(source="sysfs")
    batt = status["battery"]
    assert isinstance(batt, dict)

    any_found = False
    is_buds = False
    model_name = ""

    for node in nodes:
        name = node.name
        cap_file = node / "capacity"
        try:
            pct = int(cap_file.read_text(encoding="utf-8").strip())
        except (OSError, ValueError):
            continue
        if not (0 <= pct <= 100):
            continue

        charging = False
        try:
            st = (node / "status").read_text(encoding="utf-8").strip().lower()
            charging = st == "charging"
        except OSError:
            pass

        if not model_name:
            try:
                raw_name = (node / "model_name").read_text(encoding="utf-8").strip()
                for suffix in (" Case", " Left", " Right", " Headset"):
                    if raw_name.endswith(suffix):
                        raw_name = raw_name[: -len(suffix)].strip()
                model_name = raw_name
            except OSError:
                pass

        if name.startswith("inzone_battery_left_"):
            batt["left"] = pct
            batt["left_charging"] = charging
            is_buds = True
            any_found = True
        elif name.startswith("inzone_battery_right_"):
            batt["right"] = pct
            batt["right_charging"] = charging
            is_buds = True
            any_found = True
        elif name.startswith("inzone_battery_case_"):
            batt["case"] = pct
            batt["case_charging"] = charging
            is_buds = True
            any_found = True
        elif name.startswith("inzone_battery_headset_"):
            batt["headset"] = pct
            batt["headset_charging"] = charging
            any_found = True

    if not any_found:
        return None

    now = time.time()
    batt["updated_at"] = now
    status["ts"] = now
    status["connected"] = True
    status["is_buds"] = is_buds
    status["device_name"] = model_name or ("INZONE Buds" if is_buds else "Sony INZONE")
    earbuds_ok = (batt["left"] is not None or batt["right"] is not None) if is_buds else (batt["headset"] is not None)
    status["earbuds_connected"] = earbuds_ok
    status["status_code"] = "connected" if earbuds_ok else "in_case"
    return status


def get_status(allow_probe: bool = True) -> dict[str, object]:
    snap = read_live_snapshot()
    if snap is not None:
        return snap
    if allow_probe:
        probed = run_probe_json()
        if probed is not None:
            return probed
        sysfs = read_sysfs_fallback()
        if sysfs is not None:
            return sysfs
    return _empty_status(source="none")


def set_anc(mode: str, allow_probe: bool = True) -> dict[str, object]:
    norm = ANC_MODES.get(mode.strip().lower())
    if not norm:
        return {"ok": False, "error": f"Unknown ANC mode: {mode}"}

    if send_ipc(f"SET_ANC:{norm}"):
        return {"ok": True, "via": "ipc", "mode": norm}

    if allow_probe:
        cmd = _probe_command("--set-anc", norm)
        if cmd:
            try:
                res = subprocess.run(
                    cmd,
                    capture_output=True,
                    text=True,
                    timeout=6.0,
                    check=False,
                )
                return {"ok": res.returncode == 0, "via": "probe", "mode": norm}
            except (OSError, subprocess.SubprocessError) as exc:
                return {"ok": False, "error": str(exc)}

    return {"ok": False, "error": "OpenINZONE not running and direct probe unavailable"}


def open_app() -> dict[str, object]:
    if send_ipc("SHOW"):
        return {"ok": True, "via": "ipc"}

    launchers: list[list[str]] = []
    app_bin = shutil.which("openinzone")
    if app_bin:
        launchers.append([app_bin])
    if _has_flatpak_openinzone():
        flatpak = shutil.which("flatpak")
        if flatpak:
            launchers.append([flatpak, "run", FLATPAK_APP_ID])
    gtk_launch = shutil.which("gtk-launch")
    if gtk_launch:
        launchers.append([gtk_launch, APP_ID])

    for cmd in launchers:
        try:
            subprocess.Popen(
                cmd,
                stdin=subprocess.DEVNULL,
                stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL,
                start_new_session=True,
            )
            return {"ok": True, "via": cmd[0]}
        except OSError:
            continue

    return {"ok": False, "error": "OpenINZONE launcher not found"}


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="OpenINZONE KDE Plasma 6 plasmoid helper")
    parser.add_argument("--status", action="store_true", help="Print status JSON snapshot")
    parser.add_argument("--refresh", action="store_true", help="Trigger refresh via IPC and print status JSON")
    parser.add_argument("--set-anc", type=str, help="Switch ANC mode (anc, ambient, custom, off)")
    parser.add_argument("--open-app", action="store_true", help="Raise or launch the OpenINZONE desktop window")
    parser.add_argument("--allow-probe", action="store_true", help="Allow direct openinzone / sysfs fallback")
    args = parser.parse_args(argv)

    if args.open_app:
        print(json.dumps(open_app(), ensure_ascii=False))
        return 0
    if args.set_anc:
        print(json.dumps(set_anc(args.set_anc, allow_probe=args.allow_probe), ensure_ascii=False))
        return 0
    if args.refresh:
        if send_ipc("REFRESH"):
            time.sleep(0.25)
    print(json.dumps(get_status(allow_probe=args.allow_probe), ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
