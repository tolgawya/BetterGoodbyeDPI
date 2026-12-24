# Changelog

## v1.0.1

- GoodbyeDPI and WinDivert are no longer embedded in the exe. The release is now a zip with the original files in a `goodbyedpi` folder. The app checks them against pinned SHA-256 hashes before using them.
- Microsoft's signed `WebView2Loader.dll` ships next to the exe, so the app no longer unpacks its own copy in memory.
- The exe is built with its symbols (no `-s -w`).
- Unhandled crashes are written to `%LOCALAPPDATA%\BetterGoodbyeDPI\crash.log`.
- README: what to do when Microsoft Defender or Smart App Control blocks the app.

## v1.0.0

First public release. Earlier private builds were called DiscordDPI.

- WebView2 interface with an OLED-black theme.
- English, Turkish and Russian interface; follows the Windows display language.
- 47 methods (TTL, auto-TTL, wrong-seq/checksum, fragmentation, fake packets, `-1`…`-9`) plus custom arguments.
- Two-stage automatic test, with a check of 16 everyday sites and 4 blocked sites against a baseline.
- Scope: list only / list + hidden SNI / everywhere.
- Plain-DNS redirect to Quad9 or Yandex so the Discord app starts quickly.
- Installs as the `BetterGoodbyeDPI` service. Automatically replaces `DiscordDPI` services and folders, and can also remove the classic `GoodbyeDPI` service.
