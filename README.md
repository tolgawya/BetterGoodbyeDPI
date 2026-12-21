<p align="center">
  <img src="docs/logo.png" width="96" alt="BetterGoodbyeDPI logo">
</p>

<h1 align="center">BetterGoodbyeDPI</h1>

<p align="center">
  A modern Windows app for <a href="https://github.com/ValdikSS/GoodbyeDPI">GoodbyeDPI</a>. It finds the setting that works on <b>your</b> line, installs it as a service, and keeps the rest of the internet unbroken.
</p>

<p align="center">
  <b>English</b> · <a href="README.tr.md">Türkçe</a>
</p>

<p align="center">
  <img src="docs/screenshot-en.png" width="820" alt="BetterGoodbyeDPI main window">
</p>

---

## Why

GoodbyeDPI works well, but picking the right flags is trial and error. A flag that opens Discord on one ISP can do nothing on another. It can also quietly break unrelated sites, for example by leaving Pinterest without its CSS or Steam without its store pages. BetterGoodbyeDPI adds:

- **Automatic test.** It runs 47 settings against your connection and ranks them by: no broken sites → Discord works → blocked sites unlocked → speed.
- **Scope control.** You can apply GoodbyeDPI only to a list of hosts (Discord by default) or to every connection.
- **DNS fix for the Discord app.** Discord does its own plain DNS lookups. Some ISPs delay them, which makes the app hang on the splash screen. BetterGoodbyeDPI can redirect those lookups to Quad9 or Yandex on a non-standard port.
- **One-click service.** Settings are installed as a Windows service that starts at boot, and older GoodbyeDPI services are removed cleanly.
- **Three languages.** English, Türkçe and Русский. The app follows the Windows display language and can be switched at any time.

## Features

| | |
|---|---|
| **47 methods** | TTL, auto-TTL, wrong-seq / wrong-checksum, fragmentation and fake-packet variants, plus the built-in `-1`…`-9` presets. A custom argument field is also available. |
| **Two-stage test** | Stage 1 screens every method with one probe. Stage 2 measures the survivors with 5 probes and checks 16 everyday sites and 4 commonly blocked ones against a baseline. |
| **Site check** | Shows, for each site, whether it worked without GoodbyeDPI and whether it works now. |
| **Scopes** | *List only* · *List + hidden SNI* · *Everywhere* |
| **DNS redirect** | Quad9 `9.9.9.9:9953` or Yandex `77.88.8.8:1253` (IPv4 + IPv6). This only affects programs that send plain DNS themselves; Windows' own DoH is left alone. |
| **Clean uninstall** | Removes the service, the WinDivert driver and the program data. |
| **Single exe** | GoodbyeDPI and WinDivert are embedded and unpacked to `%ProgramData%\BetterGoodbyeDPI` on install. |

<p align="center">
  <img src="docs/test-en.png" width="49%" alt="Auto test running">
  <img src="docs/sites-en.png" width="49%" alt="Site check">
</p>

## Download

Get `BetterGoodbyeDPI.exe` from [Releases](../../releases). Each release also has a `.sha256` file.

**Requirements:** Windows 10/11 x64, administrator rights (WinDivert loads a kernel driver), and the [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/). WebView2 is already installed on Windows 11 and on most Windows 10 machines.

## Usage

1. Run `BetterGoodbyeDPI.exe` and accept the UAC prompt.
2. Click **Auto test** and wait 1–3 minutes.
3. Click **Install this setting** on the best result.

Done. The service starts with Windows. To change the method, scope or DNS later, select the new values and click **Apply changes**.

### Scope

| Scope | What gets processed | When to use |
|---|---|---|
| **List only** | Hosts in `blacklist.txt` (Discord by default) | Safest. Nothing else is touched. |
| **+ Hidden SNI** | List plus connections whose hostname can't be read | Blocked sites usually open too |
| **Everywhere** | Every HTTPS/HTTP connection | Opens all blocked sites. Run the test first to make sure your method breaks nothing. |

Click **Site list** to edit `blacklist.txt`. The service restarts when you close the editor.

## How it works

BetterGoodbyeDPI is a manager. It does **not** change GoodbyeDPI. The app:

1. embeds the original `goodbyedpi.exe` / `WinDivert.dll` / `WinDivert64.sys` (x86_64) from GoodbyeDPI **0.2.3rc3**;
2. for tests, starts GoodbyeDPI as a temporary process with each candidate flag set and probes Discord endpoints over TLS;
3. on install, writes the files to `%ProgramData%\BetterGoodbyeDPI` and registers a service named `BetterGoodbyeDPI` with the chosen arguments.

The UI is HTML rendered in WebView2 ([go-webview2](https://github.com/jchv/go-webview2)). The back end is Go.

## Build from source

The GoodbyeDPI binaries are not stored in this repository. The fetch script downloads the official release and **checks each file against a pinned SHA-256** (see [`payload/README.md`](payload/README.md)). The build stops if any hash differs.

**Windows (PowerShell):**

```powershell
.\build.ps1 -Version v1.0.0
```

**Linux / macOS (cross-compile):**

```bash
VERSION=v1.0.0 bash build.sh
```

Requires Go 1.26+. Both scripts run [go-winres](https://github.com/tc-hib/go-winres) to embed the icon, manifest and version info.

**CI:** every push builds the exe in GitHub Actions. Pushing a `v*` tag creates a release with the exe and its checksum:

```bash
git tag v1.0.0 && git push origin v1.0.0
```

## FAQ

**Is my traffic encrypted? Is this a VPN?**
No. GoodbyeDPI changes how packets are split and sent, so the ISP's DPI box can't read the hostname. Your IP and route stay the same. Sites that are blocked by IP address will still be blocked.

**Antivirus flags the exe.**
WinDivert is a packet-capture driver, and some scanners flag every program that bundles it. You can compare the hashes in `payload/README.md` with the official GoodbyeDPI release, or build the exe yourself.

**Will it affect games?**
In *List only* mode, no. In every mode GoodbyeDPI handles only HTTP/HTTPS on TCP ports 80/443, plus plain DNS on UDP 53 when redirect is on. Game traffic usually goes over other UDP ports and is not touched. The `-9` preset also blocks QUIC (UDP 443), so browsers fall back to TCP.

**The site lists are Turkey-specific.**
The compatibility and blocked-site lists in the test were chosen on Turkish ISPs (Türk Telekom, Vodafone). Pull requests for other countries are welcome.

## Disclaimer

BetterGoodbyeDPI is an independent project. It is **not affiliated with or endorsed by** ValdikSS or the GoodbyeDPI project. GoodbyeDPI and WinDivert are redistributed unmodified under their own licenses. You are responsible for following the laws of your country.

## License

[Apache License 2.0](LICENSE). Third-party components and their licenses are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
