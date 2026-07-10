# vane 🌦⚡

Your terminal already knows everything. It just needed to look better saying it.

**vane** is weather + internet speed test in one command. No API keys, no accounts, no browser tab with fourteen ads. Just Python, one dependency, and output pretty enough to screenshot.

```
vane                           # weather + speed test, back to back
vane weather                   # where you are, auto-located by IP
vane weather --city "Tokyo"    # anywhere else
vane speed                     # fast.com, but it lives in your terminal
vane speed --duration 8        # more patience, more accuracy
```

## What you get

**Weather** — colored ASCII art conditions, feels-like, wind, humidity, a 24-hour temperature sparkline, and a 7-day forecast with temperature-gradient bars and rain odds. Renders in about a second.

**Speed** — ping & jitter, then live-animated download/upload gauges against Cloudflare's edge, plus your Wi-Fi name, signal, ISP, and IPs. Like fast.com, minus the part where you open a browser.

## Install

```powershell
git clone https://github.com/<you>/vane && cd vane
pip install .
```

Needs Python 3.9+. If Windows plays dumb about the `vane` command, pip's script folder isn't on PATH:

```powershell
$scripts = python -c "import sysconfig; print(sysconfig.get_path('scripts', 'nt_user'))"
[Environment]::SetEnvironmentVariable("Path",
  [Environment]::GetEnvironmentVariable("Path","User") + ";$scripts", "User")
```

New terminal, done.

## Fine print

- Weather: [Open-Meteo](https://open-meteo.com). Location/ISP: ip-api.com. Speed: `speed.cloudflare.com`. All free, all keyless.
- Wi-Fi name on Windows needs Location services ON (Settings → Privacy & security → Location). Off? vane shrugs and skips it.
- Speed methodology: 4 parallel download streams, 3 upload, sliding-window meter, first-byte-to-last-byte averages, TLS handshake excluded from ping. It's a speed test, not a vibe.

MIT licensed. Take it, fork it, point it at your own sky.
