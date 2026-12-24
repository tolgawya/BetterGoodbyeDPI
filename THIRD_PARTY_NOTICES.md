# Third-party notices

BetterGoodbyeDPI is licensed under the Apache License 2.0 (see `LICENSE`).
The release zip contains the following third-party components.

## Separate files in `goodbyedpi/` (from the GoodbyeDPI 0.2.3rc3 release, x86_64, unmodified)

| Component | Files | License | Source |
|---|---|---|---|
| GoodbyeDPI, © ValdikSS | `goodbyedpi.exe` | Apache License 2.0 | https://github.com/ValdikSS/GoodbyeDPI |
| WinDivert, © basil00 | `WinDivert.dll`, `WinDivert64.sys` | LGPL-3.0 (or GPL-2.0, at your option) | https://github.com/basil00/WinDivert |
| getline (used by GoodbyeDPI), © The NetBSD Foundation | in `goodbyedpi.exe` | BSD-2-Clause | |
| uthash (used by GoodbyeDPI) | in `goodbyedpi.exe` | BSD-style, see `payload/licenses/LICENSE-uthash.txt` | https://troydhanson.github.io/uthash/ |

The full license texts are in `payload/licenses/` and are installed with the program
in `%ProgramData%\BetterGoodbyeDPI\licenses`.

WinDivert is used as a separate, unmodified dynamic library and driver, and the
LGPL lets you replace it: put your own `WinDivert.dll` / `WinDivert64.sys` builds
in `payload/` and rebuild (update the hashes in `scripts/fetch-goodbyedpi.*` and
`internal/bundle/bundle.go`), or replace the
installed files in `%ProgramData%\BetterGoodbyeDPI` while the service is stopped.
WinDivert source code: https://github.com/basil00/WinDivert

## Go modules (compiled into the executable)

License texts: `payload/licenses/LICENSE-go*.txt`, `LICENSE-webview2-sdk.txt` (also installed with the program).

| Module | License |
|---|---|
| github.com/jchv/go-webview2 | MIT |
| ↳ Microsoft WebView2 SDK loader (`WebView2Loader.dll`, embedded by go-webview2 and shipped next to the exe) | BSD-3-Clause, © Microsoft Corporation |
| github.com/jchv/go-winloader | ISC |
| golang.org/x/sys | BSD-3-Clause |
| Go standard library | BSD-3-Clause |

## Build tools (not distributed)

| Tool | License |
|---|---|
| github.com/tc-hib/go-winres | 0BSD |
