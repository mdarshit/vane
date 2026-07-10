#!/usr/bin/env python3
"""vane — weather + internet speed test in your terminal, fast and pretty.

Usage:
  vane            # weather + speed test
  vane weather    # weather only (auto-located by IP)
  vane speed      # speed test only
  vane weather --city "Tokyo"
"""

import argparse
import json
import math
import platform
import re
import socket
import ssl
import subprocess
import sys
import threading
import time
import urllib.parse
import urllib.request
from collections import deque
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime
from http.client import HTTPSConnection

from rich import box
from rich.console import Console, Group
from rich.live import Live
from rich.panel import Panel
from rich.table import Table
from rich.text import Text

console = Console()

UA = {"User-Agent": "vane-cli/1.0"}
SPARK = " ▁▂▃▄▅▆▇█"


def http_json(url, timeout=6):
    req = urllib.request.Request(url, headers=UA)
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return json.loads(r.read().decode())


# ---------------------------------------------------------------- weather ---

WMO = {
    0:  ("Clear sky", "sun"), 1: ("Mostly clear", "sun"), 2: ("Partly cloudy", "suncloud"),
    3:  ("Overcast", "cloud"), 45: ("Fog", "fog"), 48: ("Rime fog", "fog"),
    51: ("Light drizzle", "rain"), 53: ("Drizzle", "rain"), 55: ("Heavy drizzle", "rain"),
    56: ("Freezing drizzle", "rain"), 57: ("Freezing drizzle", "rain"),
    61: ("Light rain", "rain"), 63: ("Rain", "rain"), 65: ("Heavy rain", "rain"),
    66: ("Freezing rain", "rain"), 67: ("Freezing rain", "rain"),
    71: ("Light snow", "snow"), 73: ("Snow", "snow"), 75: ("Heavy snow", "snow"),
    77: ("Snow grains", "snow"), 80: ("Light showers", "rain"), 81: ("Showers", "rain"),
    82: ("Violent showers", "rain"), 85: ("Snow showers", "snow"), 86: ("Snow showers", "snow"),
    95: ("Thunderstorm", "storm"), 96: ("Storm + hail", "storm"), 99: ("Storm + hail", "storm"),
}

ICONS = {
    "sun": ("yellow", [
        r"    \   /    ",
        r"     .-.     ",
        r"  ― (   ) ―  ",
        r"     `-'     ",
        r"    /   \    ",
    ]),
    "suncloud": ("yellow", [
        r"   \  /      ",
        r" _ /\"\".-.    ",
        r"   \_(   ).  ",
        r"   /(___(__) ",
        r"             ",
    ]),
    "cloud": ("bright_black", [
        r"             ",
        r"     .--.    ",
        r"  .-(    ).  ",
        r" (___.__)__) ",
        r"             ",
    ]),
    "rain": ("blue", [
        r"     .-.     ",
        r"    (   ).   ",
        r"   (___(__)  ",
        r"  ‚ʻ‚ʻ‚ʻ‚ʻ   ",
        r"  ‚ʻ‚ʻ‚ʻ‚ʻ   ",
    ]),
    "snow": ("white", [
        r"     .-.     ",
        r"    (   ).   ",
        r"   (___(__)  ",
        r"   * * * *   ",
        r"  * * * *    ",
    ]),
    "fog": ("bright_black", [
        r"             ",
        r" _ - _ - _ - ",
        r"  _ - _ - _  ",
        r" _ - _ - _ - ",
        r"             ",
    ]),
    "storm": ("magenta", [
        r"     .-.     ",
        r"    (   ).   ",
        r"   (___(__)  ",
        r"    ⚡‚ʻ⚡‚ʻ   ",
        r"   ‚ʻ⚡‚ʻ     ",
    ]),
}

WIND_ARROWS = "↓↙←↖↑↗→↘"


def temp_color(t):
    if t <= 0:
        return "bright_cyan"
    if t <= 12:
        return "cyan"
    if t <= 22:
        return "green"
    if t <= 30:
        return "yellow"
    return "red"


def sparkline(values, width=None):
    vals = list(values)
    if width and len(vals) > width:
        step = len(vals) / width
        vals = [vals[int(i * step)] for i in range(width)]
    lo, hi = min(vals), max(vals)
    span = (hi - lo) or 1
    text = Text()
    for v in vals:
        idx = 1 + int((v - lo) / span * (len(SPARK) - 2))
        text.append(SPARK[idx], style=temp_color(v))
    return text


def geolocate():
    # ip-api's free tier is HTTP-only (no TLS); acceptable since the payload
    # is only our own public-IP metadata
    d = http_json("http://ip-api.com/json/?fields=status,city,country,lat,lon")
    if d.get("status") != "success":
        raise RuntimeError("IP geolocation failed")
    return d["lat"], d["lon"], f'{d["city"]}, {d["country"]}'


def geocode(city):
    q = urllib.parse.quote(city)
    d = http_json(f"https://geocoding-api.open-meteo.com/v1/search?name={q}&count=1")
    res = (d.get("results") or [None])[0]
    if not res:
        raise RuntimeError(f"City not found: {city}")
    place = ", ".join(filter(None, [res["name"], res.get("country")]))
    return res["latitude"], res["longitude"], place


def fetch_weather(lat, lon):
    url = (
        "https://api.open-meteo.com/v1/forecast"
        f"?latitude={lat}&longitude={lon}"
        "&current=temperature_2m,relative_humidity_2m,apparent_temperature,"
        "weather_code,wind_speed_10m,wind_direction_10m,surface_pressure"
        "&hourly=temperature_2m,precipitation_probability"
        "&daily=weather_code,temperature_2m_max,temperature_2m_min,"
        "precipitation_probability_max,sunrise,sunset"
        "&timezone=auto&forecast_days=7"
    )
    return http_json(url)


def weather_panel(data, place):
    cur = data["current"]
    code = cur["weather_code"]
    desc, icon_key = WMO.get(code, ("Unknown", "cloud"))
    color, art = ICONS[icon_key]
    t = cur["temperature_2m"]
    tcol = temp_color(t)

    icon = Text("\n".join(art), style=f"bold {color}")

    info = Table.grid(padding=(0, 2))
    info.add_column(justify="right", style="bright_black")
    info.add_column()
    big = Text(f"{t:.1f}°C", style=f"bold {tcol}")
    big.append(f"  {desc}", style=f"bold {color}")
    info.add_row("", big)
    info.add_row("feels like", Text(f'{cur["apparent_temperature"]:.1f}°C',
                                    style=temp_color(cur["apparent_temperature"])))
    arrow = WIND_ARROWS[int(((cur["wind_direction_10m"] + 22.5) % 360) // 45)]
    info.add_row("wind", f'{arrow} {cur["wind_speed_10m"]:.0f} km/h')
    info.add_row("humidity", f'{cur["relative_humidity_2m"]}%')
    info.add_row("pressure", f'{cur["surface_pressure"]:.0f} hPa')

    top = Table.grid(padding=(0, 3))
    top.add_column()
    top.add_column()
    top.add_row(icon, info)

    # next 24h sparkline — "now" must be location-local, so use the API's
    # current.time, not this machine's clock
    hourly = data["hourly"]
    now = cur["time"][:13] + ":00"
    try:
        start = hourly["time"].index(now)
    except ValueError:
        start = 0
    temps = hourly["temperature_2m"][start:start + 24]
    spark = Text("next 24h  ", style="bright_black")
    spark.append_text(sparkline(temps))
    spark.append(f"  {min(temps):.0f}° → {max(temps):.0f}°", style="bright_black")

    # 7-day forecast
    daily = data["daily"]
    week = Table(box=box.SIMPLE_HEAD, expand=False, padding=(0, 1))
    week.add_column("day", style="bold")
    week.add_column("")
    week.add_column("min", justify="right")
    week.add_column("", min_width=22)
    week.add_column("max", justify="right")
    week.add_column("rain", justify="right")

    all_min = min(daily["temperature_2m_min"])
    all_max = max(daily["temperature_2m_max"])
    span = (all_max - all_min) or 1
    for i, day in enumerate(daily["time"]):
        dname = "Today" if i == 0 else datetime.strptime(day, "%Y-%m-%d").strftime("%a")
        dcode = daily["weather_code"][i]
        ddesc, dkey = WMO.get(dcode, ("", "cloud"))
        dcolor = ICONS[dkey][0]
        lo, hi = daily["temperature_2m_min"][i], daily["temperature_2m_max"][i]
        bar_w = 20
        a = int((lo - all_min) / span * bar_w)
        b = max(a + 1, int((hi - all_min) / span * bar_w))
        bar = Text(" " * a)
        seg = b - a
        for s in range(seg):
            frac_t = lo + (hi - lo) * (s / max(seg - 1, 1))
            bar.append("━", style=temp_color(frac_t))
        pop = daily["precipitation_probability_max"][i]
        pop_txt = Text(f"{pop}%", style="blue" if pop >= 40 else "bright_black")
        week.add_row(
            dname, Text(ddesc, style=dcolor),
            Text(f"{lo:.0f}°", style=temp_color(lo)), bar,
            Text(f"{hi:.0f}°", style=temp_color(hi)), pop_txt,
        )

    sunrise = daily["sunrise"][0][-5:]
    sunset = daily["sunset"][0][-5:]
    sun = Text()
    sun.append("☀ rise ", style="bright_black")
    sun.append(sunrise, style="yellow")
    sun.append("   ☽ set ", style="bright_black")
    sun.append(sunset, style="magenta")

    body = Group(top, Text(), spark, Text(), week, sun)
    return Panel(body, title=f"[bold]☁  {place}[/]", border_style="cyan",
                 padding=(1, 2), expand=False)


# ----------------------------------------------------------- network info ---

def _run(cmd):
    try:
        out = subprocess.run(cmd, capture_output=True, text=True, timeout=4)
        return out.stdout if out.returncode == 0 else ""
    except (OSError, subprocess.TimeoutExpired):
        return ""


def wifi_info():
    """Return dict with ssid / signal / radio, best-effort per platform."""
    info = {}
    system = platform.system()
    if system == "Windows":
        out = _run(["netsh", "wlan", "show", "interfaces"])
        for key, pat in [("ssid", r"^\s*SSID\s*:\s*(.+)$"),
                         ("signal", r"^\s*Signal\s*:\s*(.+)$"),
                         ("radio", r"^\s*Radio type\s*:\s*(.+)$"),
                         ("band", r"^\s*Band\s*:\s*(.+)$")]:
            m = re.search(pat, out, re.MULTILINE)
            if m:
                info[key] = m.group(1).strip()
    elif system == "Linux":
        out = _run(["nmcli", "-t", "-f", "active,ssid,signal", "dev", "wifi"])
        for line in out.splitlines():
            parts = line.split(":")
            if parts[0] == "yes" and len(parts) >= 3:
                info["ssid"], info["signal"] = parts[1], parts[2] + "%"
                break
    elif system == "Darwin":
        out = _run(["networksetup", "-getairportnetwork", "en0"])
        m = re.search(r"Current Wi-Fi Network:\s*(.+)", out)
        if m:
            info["ssid"] = m.group(1).strip()
    return info


def local_ip():
    try:
        s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        s.connect(("8.8.8.8", 80))
        ip = s.getsockname()[0]
        s.close()
        return ip
    except OSError:
        return None


def net_info():
    """Wi-Fi + IP + ISP details; purely decorative — must never raise."""
    info = {}
    try:
        info.update(wifi_info())
        info["local_ip"] = local_ip()
    except Exception:
        pass
    try:
        # ip-api's free tier is HTTP-only; only our own public IP metadata
        # travels in the clear
        d = http_json("http://ip-api.com/json/?fields=status,isp,query,city", timeout=4)
        if d.get("status") == "success":
            info["isp"] = d.get("isp")
            info["public_ip"] = d.get("query")
            info["city"] = d.get("city")
    except Exception:
        pass
    return info


def net_lines(info):
    """Render network info as rich Text lines."""
    lines = []
    if info.get("ssid"):
        t = Text()
        t.append("   wifi ", style="bold")
        t.append(info["ssid"], style="bold cyan")
        extras = [x for x in (info.get("signal"), info.get("radio"), info.get("band")) if x]
        if extras:
            t.append("   " + " · ".join(extras), style="bright_black")
        lines.append(t)
    t = Text()
    t.append("    net ", style="bold")
    t.append(info.get("isp") or "unknown ISP", style="white")
    ips = " · ".join(filter(None, [info.get("public_ip"), info.get("local_ip")]))
    if ips:
        t.append(f"   {ips}", style="bright_black")
    lines.append(t)
    return lines


# ------------------------------------------------------------- speed test ---

CF_HOST = "speed.cloudflare.com"


def _ssl_ctx():
    return ssl.create_default_context()


def measure_latency(n=8):
    conn = HTTPSConnection(CF_HOST, timeout=6, context=_ssl_ctx())
    samples = []
    for i in range(n + 1):
        t0 = time.perf_counter()
        conn.request("GET", "/__down?bytes=0", headers=UA)
        conn.getresponse().read()
        dt = (time.perf_counter() - t0) * 1000
        if i:  # discard first (TLS handshake)
            samples.append(dt)
    conn.close()
    avg = sum(samples) / len(samples)
    jitter = sum(abs(samples[i] - samples[i - 1]) for i in range(1, len(samples))) / (len(samples) - 1)
    return min(samples), avg, jitter


class Meter:
    """Thread-safe byte counter with a sliding-window rate."""

    def __init__(self):
        self.lock = threading.Lock()
        self.total = 0
        self.samples = deque()  # (t, cumulative_bytes), sliding window
        self.first = None       # (t, cumulative_bytes) at first byte
        self.last = None

    def add(self, n):
        with self.lock:
            self.total += n
            now = time.perf_counter()
            if self.first is None:
                self.first = (now, self.total)
            self.last = (now, self.total)
            self.samples.append((now, self.total))

    def mbps_now(self, window=1.0):
        with self.lock:
            now = time.perf_counter()
            while len(self.samples) > 2 and self.samples[0][0] < now - window:
                self.samples.popleft()
            if len(self.samples) < 2:
                return 0.0
            (t0, b0), (t1, b1) = self.samples[0], self.samples[-1]
            if t1 <= t0:
                return 0.0
            return (b1 - b0) * 8 / (t1 - t0) / 1e6

    def mbps_avg(self):
        # first byte → last byte, so connection setup and teardown don't
        # dilute the measurement
        with self.lock:
            if not self.first or not self.last:
                return 0.0
            (t0, b0), (t1, b1) = self.first, self.last
            return (b1 - b0) * 8 / (t1 - t0) / 1e6 if t1 > t0 else 0.0


def _download_worker(meter, stop):
    while not stop.is_set():
        try:
            conn = HTTPSConnection(CF_HOST, timeout=8, context=_ssl_ctx())
            conn.request("GET", "/__down?bytes=52428800", headers=UA)
            r = conn.getresponse()
            while not stop.is_set():
                chunk = r.read(65536)
                if not chunk:
                    break
                meter.add(len(chunk))
            conn.close()
        except OSError:
            if stop.is_set():
                return
            time.sleep(0.2)


class _CountingBody:
    """File-like body that reports bytes to the meter as they hit the socket."""

    def __init__(self, size, meter, stop):
        self.remaining = size
        self.meter = meter
        self.stop = stop

    def read(self, n=8192):
        # Returning b"" on stop deliberately truncates the request below its
        # Content-Length: the connection is abandoned, never reused, and the
        # thread is a daemon — same abort strategy fast.com uses.
        if self.remaining <= 0 or self.stop.is_set():
            return b""
        n = min(n, self.remaining, 65536)
        self.remaining -= n
        self.meter.add(n)
        return b"\x00" * n


def _upload_worker(meter, stop):
    size = 4 << 20  # 4 MiB per POST
    while not stop.is_set():
        try:
            conn = HTTPSConnection(CF_HOST, timeout=8, context=_ssl_ctx())
            for _ in range(64):
                if stop.is_set():
                    break
                body = _CountingBody(size, meter, stop)
                headers = {**UA, "Content-Type": "application/octet-stream",
                           "Content-Length": str(size)}
                conn.request("POST", "/__up", body=body, headers=headers)
                conn.getresponse().read()
            conn.close()
        except OSError:
            if stop.is_set():
                return
            time.sleep(0.2)


def gauge(mbps, label, color, width=44):
    """Log-scaled speed gauge, 0..1000+ Mbps."""
    frac = min(math.log10(mbps + 1) / 3.0, 1.0)  # log10(1001)≈3
    filled = int(frac * width)
    bar = Text()
    for i in range(width):
        pos = i / width
        c = "green" if pos < 0.4 else ("yellow" if pos < 0.75 else "red")
        bar.append("█" if i < filled else "░", style=c if i < filled else "bright_black")
    line = Text()
    line.append(f"{label:>8}  ", style="bold")
    line.append_text(bar)
    line.append(f"  {mbps:7.1f} Mb/s", style=f"bold {color}")
    return line


def run_phase(label, color, worker, threads, duration, header):
    meter = Meter()
    stop = threading.Event()
    pool = [threading.Thread(target=worker, args=(meter, stop), daemon=True)
            for _ in range(threads)]
    peak = 0.0
    with Live(console=console, refresh_per_second=15, transient=True) as live:
        for t in pool:
            t.start()
        t_end = time.perf_counter() + duration
        while time.perf_counter() < t_end:
            now = meter.mbps_now()
            peak = max(peak, now)
            remain = t_end - time.perf_counter()
            body = Group(
                header,
                Text(),
                gauge(now, label, color),
                Text(f"          peak {peak:.1f} Mb/s · {remain:4.1f}s left",
                     style="bright_black"),
            )
            live.update(Panel(body, border_style=color, padding=(1, 2), expand=False,
                              title=f"[bold {color}]⚡ speed test[/]"))
            time.sleep(1 / 15)
        stop.set()
    for t in pool:  # daemon threads; don't wait on slow socket teardown
        t.join(timeout=0.2)
    return meter.mbps_avg(), peak


def speed_test(duration=5.0):
    with ThreadPoolExecutor(max_workers=1) as pool:
        info_future = pool.submit(net_info)
        with console.status("[bold cyan]measuring latency…", spinner="dots"):
            best, avg, jitter = measure_latency()
        try:  # info is garnish — a slow or dead lookup must not kill the test
            info = info_future.result(timeout=6)
        except Exception:
            info = {}

    ping = Text()
    ping.append("   ping ", style="bold")
    ping.append(f"{best:.1f} ms", style="bold cyan")
    ping.append(f"   avg {avg:.1f} ms · jitter {jitter:.1f} ms", style="bright_black")
    header = Group(*net_lines(info), ping)

    dl, dl_peak = run_phase("↓ down", "green", _download_worker, 4, duration, header)
    ul, ul_peak = run_phase("↑ up", "yellow", _upload_worker, 3, duration * 0.8, header)

    body = Group(
        header,
        Text(),
        gauge(dl, "↓ down", "green"),
        gauge(ul, "↑ up", "yellow"),
        Text(),
        Text(f"          peaks · down {dl_peak:.1f} · up {ul_peak:.1f} Mb/s",
             style="bright_black"),
        Text("          server · speed.cloudflare.com", style="bright_black"),
    )
    console.print(Panel(body, title="[bold cyan]⚡ speed test[/]",
                        border_style="cyan", padding=(1, 2), expand=False))


# ---------------------------------------------------------------- main ------

def show_weather(city=None):
    try:
        with console.status("[bold cyan]locating & fetching forecast…", spinner="dots"):
            lat, lon, place = geocode(city) if city else geolocate()
            data = fetch_weather(lat, lon)
        console.print(weather_panel(data, place))
    except Exception as e:
        console.print(f"[red]weather failed:[/] {e}")
        return 1
    return 0


def show_speed(duration=5.0):
    try:
        speed_test(duration)
    except Exception as e:
        console.print(f"[red]speed test failed:[/] {e}")
        return 1
    return 0


def main():
    ap = argparse.ArgumentParser(prog="vane", description="weather + speed test, fast & pretty")
    ap.add_argument("command", nargs="?", choices=["weather", "speed", "all"], default="all")
    ap.add_argument("--city", help="weather for a city instead of auto-location")
    ap.add_argument("--duration", type=float, default=5.0,
                    help="seconds per speed-test phase (default 5)")
    args = ap.parse_args()

    rc = 0
    t0 = time.perf_counter()
    if args.command in ("weather", "all"):
        rc |= show_weather(args.city)
    if args.command in ("speed", "all"):
        rc |= show_speed(args.duration)
    console.print(f"[bright_black]done in {time.perf_counter() - t0:.1f}s[/]")
    sys.exit(rc)


if __name__ == "__main__":
    main()
