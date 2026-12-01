<div align="center">

<img src="Meta.png" alt="Meta Kernel" width="120">

# Clash.Meta — FlClashZ Core

**Независимое ядро FlClashZ на базе Mihomo / Independent Mihomo-based FlClashZ core**

[![Core release](https://img.shields.io/github/v/release/geliopat/Clash.Meta?style=flat-square&label=Core)](https://github.com/geliopat/Clash.Meta/releases/latest) [![License](https://img.shields.io/github/license/geliopat/Clash.Meta?style=flat-square)](LICENSE)

</div>

## Русский

Основное ядро проекта [FlClashZ](https://github.com/geliopat/FlClashZ). Разрабатывается и выпускается отдельно от клиента. Поддерживает прокси-протоколы Mihomo, TUN, DNS, правила маршрутизации, группы и провайдеры.

- Целевая платформа независимых релизов: Windows x64.
- Собственные ревизии ядра Z и подписанные обновления через совместимый клиент.
- Ревизия Z6 интегрирует Mihomo Alpha с изменениями Z5 и сохраняет IPC revision 1 для клиента 1.2.1.
- В релиз ядра входят `FlClashCore.exe` и `core-manifest.json`.

Проверки Z6: сборка ядра, IPC smoke test и выбранные Go-тесты. Полная сборка клиента и установщика, а также ручная Windows-приёмка не входили в этот выпуск.

## English

The primary core of FlClashZ, developed and released independently of the client. Supports Mihomo proxy protocols, TUN, DNS, routing rules, groups and providers.

- Independent release target: Windows x64.
- Dedicated Z core revisions and signed updates through a compatible client.
- Z6 integrates Mihomo Alpha with Z5 changes and retains IPC revision 1 for client 1.2.1.
- Core releases contain `FlClashCore.exe` and `core-manifest.json`.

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
