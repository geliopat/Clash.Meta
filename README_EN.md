<div align="center">

<img src="Meta.png" alt="Meta Kernel" width="120">

# Clash.Meta — FlClashZ Core

**The primary Mihomo-based FlClashZ core with custom enhancements**

[Русский](README.md) · **English**

[![Core release](https://img.shields.io/github/v/release/geliopat/Clash.Meta?style=flat-square&label=Core)](https://github.com/geliopat/Clash.Meta/releases/latest) ![Downloads](https://img.shields.io/github/downloads/geliopat/Clash.Meta/total?style=flat-square) [![License](https://img.shields.io/github/license/geliopat/Clash.Meta?style=flat-square)](LICENSE)

[FlClashZ Windows client](https://github.com/geliopat/FlClashZ)

[Mihomo documentation](https://wiki.metacubex.one/) · [Configuration example](https://github.com/MetaCubeX/mihomo/blob/Alpha/docs/config.yaml) · [Web dashboard](https://github.com/MetaCubeX/metacubexd) · [Builds](https://github.com/geliopat/Clash.Meta/actions)

</div>

Clash.Meta is the primary FlClashZ networking engine. Based on Mihomo, it contains custom engine changes and works with the client's Go adapter. The core has an independent release cycle; packaged FlClashZ Core releases target Windows x64.

## Features

| Component | Purpose |
| --- | --- |
| Protocols | VLESS, VMess, Shadowsocks, Trojan, Snell, TUIC, Hysteria |
| Inbound connections | Authenticated HTTP/SOCKS, TUN |
| DNS | DoH, DoT, fake-IP |
| Routing | Domain, IP, GEOIP and process rules |
| Proxy groups | Node selection, automatic latency-based selection, load balancing, fallback |
| Providers | Remote node and rule lists (proxy-providers, rule-providers) |
| Control | Mihomo HTTP REST API and FlClashZ IPC integration |

## Custom enhancements

- **Z4:** per-profile geographic resources (Patch 23).
- **Z5:** active speed-test cancellation by unique request ID through the `speed-test-cancel-v1` capability; cancellation during profile replacement, network listener startup/shutdown and core termination. Legacy speed-test IPC is retained. These changes belong to the client's Go adapter.
- **Z6:** integration of Mihomo Alpha `faf5a5e0` with Z5 enhancements while retaining IPC revision 1 and the FlClashZ 1.2.1 adapter.

## Usage and updates

For normal use, install FlClashZ using the link above. When compatible, the core is updated independently through the client without reinstalling the application. Manual executable replacement is not required.

Independent release packages contain:

| File | Purpose |
| --- | --- |
| `FlClashCore.exe` | Windows amd64 core executable |
| `core-manifest.json` | Signed manifest for update version and integrity verification |

Z revisions identify the FlClashZ core's own release history, not new official Mihomo versions. Exact base versions, engine and adapter revisions, and validation results are recorded in the release notes. Individual IPC capabilities depend on the client version.

## For providers

The core accepts compatible Mihomo YAML configurations, including proxy groups, remote node lists, routing rules and DNS. Use `proxy-providers` and `rule-providers` for dynamic list updates.

Remnawave integration, HWID, branding, subscription metadata, renewal buttons and interface management through HTTP headers belong to the FlClashZ client. Their configuration is described in the client documentation, not the core configuration.

When using new Mihomo features, check profile compatibility with the specific core revision and target client version.

## Release validation

Z6 passed the independent core build, IPC smoke test and selected Go tests. A full client/installer build and manual Windows acceptance were not part of this release. The signed release records build provenance and the verified artifact.

## Upstream projects

- [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo)
- [Dreamacro/clash](https://github.com/Dreamacro/clash)
- [SagerNet/sing-box](https://github.com/SagerNet/sing-box)
- [riobard/go-shadowsocks2](https://github.com/riobard/go-shadowsocks2)
- [v2ray/v2ray-core](https://github.com/v2ray/v2ray-core)
- [WireGuard/wireguard-go](https://github.com/WireGuard/wireguard-go)
- [yaling888/clash-plus-pro](https://github.com/yaling888/clash)

GPL-3.0. Upstream license terms are retained. This is not an official MetaCubeX release.

**In addition, any downstream projects not affiliated with `MetaCubeX` shall not contain the word `mihomo` in their names.**
