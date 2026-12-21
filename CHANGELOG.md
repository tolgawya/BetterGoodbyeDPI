# Changelog

## v1.0.0

First public release. Earlier private builds were called DiscordDPI.

- WebView2 interface with an OLED-black theme.
- English, Turkish and Russian interface; follows the Windows display language.
- 47 methods (TTL, auto-TTL, wrong-seq/checksum, fragmentation, fake packets, `-1`…`-9`) plus custom arguments.
- Two-stage automatic test, with a check of 16 everyday sites and 4 blocked sites against a baseline.
- Scope: list only / list + hidden SNI / everywhere.
- Plain-DNS redirect to Quad9 or Yandex so the Discord app starts quickly.
- Installs as the `BetterGoodbyeDPI` service. Automatically replaces `DiscordDPI` services and folders, and can also remove the classic `GoodbyeDPI` service.
