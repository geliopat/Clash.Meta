<div align="center">

<img src="Meta.png" alt="Meta Kernel" width="120">

# Clash.Meta — FlClashZ Core

**Независимое ядро FlClashZ на базе Mihomo / Independent Mihomo-based FlClashZ core**

[![Core release](https://img.shields.io/github/v/release/geliopat/Clash.Meta?style=flat-square&label=Core)](https://github.com/geliopat/Clash.Meta/releases/latest) [![License](https://img.shields.io/github/license/geliopat/Clash.Meta?style=flat-square)](LICENSE)

[Клиент FlClashZ для Windows / FlClashZ Windows client](https://github.com/geliopat/FlClashZ)

</div>

## Русский

Основное ядро проекта FlClashZ. Разрабатывается и выпускается отдельно от клиента. Поддерживает прокси-протоколы Mihomo, TUN, DNS, правила маршрутизации, группы и провайдеры.

- Целевая платформа независимых релизов: Windows x64.
- Собственные ревизии ядра Z и подписанные обновления через совместимый клиент.
- Ревизия Z6 интегрирует Mihomo Alpha с изменениями Z5 и сохраняет IPC revision 1 для клиента 1.2.1.
- В релиз ядра входят `FlClashCore.exe` и `core-manifest.json`.

### Возможности и отличия от upstream

- VLESS, VMess, Shadowsocks, Trojan, Snell, TUIC и Hysteria; локальные HTTP/SOCKS-прокси с аутентификацией.
- DNS с DoH/DoT и fake-ip, правила по доменам, IP и процессам, удалённые proxy/rule providers, балансировка и автоматический выбор узлов.
- Собственные доработки FlClashZ: профильные геоданные (Z4), отмена активных тестов скорости через согласуемый IPC capability `speed-test-cancel-v1` (Z5), обновление движка до Alpha (Z6).
- Для провайдеров: совместимые YAML-конфигурации Mihomo и удалённые провайдеры правил/узлов. HWID, брендинг и HTTP-заголовки подписок обрабатываются клиентом FlClashZ, а не ядром.

Для обычного использования установите клиент по ссылке выше. Совместимое ядро обновляется отдельно через клиент с проверкой подписанного манифеста; вручную заменять исполняемый файл не требуется.

Проверки Z6: сборка ядра, IPC smoke test и выбранные Go-тесты. Полная сборка клиента и установщика, а также ручная Windows-приёмка не входили в этот выпуск.

## English

The primary core of FlClashZ, developed and released independently of the client. Supports Mihomo proxy protocols, TUN, DNS, routing rules, groups and providers.

- Independent release target: Windows x64.
- Dedicated Z core revisions and signed updates through a compatible client.
- Z6 integrates Mihomo Alpha with Z5 changes and retains IPC revision 1 for client 1.2.1.
- Core releases contain `FlClashCore.exe` and `core-manifest.json`.

### Features and upstream differences

- VLESS, VMess, Shadowsocks, Trojan, Snell, TUIC and Hysteria; local HTTP/SOCKS proxies with authentication.
- DNS with DoH/DoT and fake-IP, domain/IP/process routing rules, remote proxy/rule providers, load balancing and automatic node selection.
- FlClashZ-specific changes: per-profile geodata (Z4), active speed-test cancellation via the negotiated `speed-test-cancel-v1` IPC capability (Z5), and the Alpha engine update (Z6).
- For providers: compatible Mihomo YAML configurations and remote rule/node providers. HWID, branding and subscription HTTP headers are handled by the FlClashZ client, not the core.

For normal use, install the client linked above. A compatible core is updated independently through the client using a verified signed manifest; manual executable replacement is not required.

Z6 validation covered the core build, IPC smoke test and selected Go tests. A full client/installer build and manual Windows acceptance were not part of this release.

## Документация / Documentation

[Документация Mihomo / Mihomo documentation](https://wiki.metacubex.one/) · [Пример конфигурации / Configuration example](https://github.com/MetaCubeX/mihomo/blob/Alpha/docs/config.yaml) · [Web dashboard](https://github.com/MetaCubeX/metacubexd) · [Сборки / Actions](https://github.com/geliopat/Clash.Meta/actions)

## Исходные проекты / Credits

- [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo)
- [Dreamacro/clash](https://github.com/Dreamacro/clash)
- [SagerNet/sing-box](https://github.com/SagerNet/sing-box)
- [riobard/go-shadowsocks2](https://github.com/riobard/go-shadowsocks2)
- [v2ray/v2ray-core](https://github.com/v2ray/v2ray-core)
- [WireGuard/wireguard-go](https://github.com/WireGuard/wireguard-go)
- [yaling888/clash-plus-pro](https://github.com/yaling888/clash)

## Лицензия / License

GPL-3.0. Сохраняются условия лицензии и требования исходного проекта. / Upstream license terms and requirements are retained.

**In addition, any downstream projects not affiliated with `MetaCubeX` shall not contain the word `mihomo` in their names.**
