<div align="center">

<img src="Meta.png" alt="Meta Kernel" width="120">

# Clash.Meta — FlClashZ Core

**Основное ядро FlClashZ на базе Mihomo с собственными доработками**

**Русский** · [English](README_EN.md)

[![Core release](https://img.shields.io/github/v/release/geliopat/Clash.Meta?style=flat-square&label=Core)](https://github.com/geliopat/Clash.Meta/releases/latest) ![Downloads](https://img.shields.io/github/downloads/geliopat/Clash.Meta/total?style=flat-square) [![License](https://img.shields.io/github/license/geliopat/Clash.Meta?style=flat-square)](LICENSE)

[Клиент FlClashZ для Windows](https://github.com/geliopat/FlClashZ)

[Документация Mihomo](https://wiki.metacubex.one/) · [Пример конфигурации](https://github.com/MetaCubeX/mihomo/blob/Alpha/docs/config.yaml) · [Веб-панель](https://github.com/MetaCubeX/metacubexd) · [Сборки](https://github.com/geliopat/Clash.Meta/actions)

</div>

Clash.Meta — основной сетевой движок FlClashZ. Разрабатывается на базе Mihomo, содержит собственные изменения движка и используется вместе с Go-адаптером клиента. Ядро имеет независимый цикл выпуска; целевая платформа готовых сборок FlClashZ Core — Windows x64.

## Возможности

| Компонент | Назначение |
| --- | --- |
| Протоколы | VLESS, VMess, Shadowsocks, Trojan, Snell, TUIC, Hysteria |
| Входящие подключения | HTTP/SOCKS с аутентификацией, TUN |
| DNS | DoH, DoT, fake-ip |
| Маршрутизация | Правила по доменам, IP, GEOIP и процессам |
| Группы прокси | Выбор узла, автоматический выбор по задержке, балансировка, резервирование |
| Провайдеры | Удалённые списки узлов и правил (proxy-providers, rule-providers) |
| Управление | HTTP REST API Mihomo и IPC-интеграция с FlClashZ |

## Собственные доработки

- **Z4:** отдельные географические ресурсы для профилей (Patch 23).
- **Z5:** отмена активных тестов скорости по уникальному идентификатору запроса через capability `speed-test-cancel-v1`; отмена при замене профиля, запуске/остановке сетевых слушателей и завершении ядра. Прежний IPC измерений сохранён. Изменения относятся к Go-адаптеру клиента.
- **Z6:** интеграция Mihomo Alpha `faf5a5e0` с наработками Z5 при сохранении IPC revision 1 и адаптера FlClashZ 1.2.1.

## Использование и обновления

Для обычного использования установите FlClashZ по ссылке в шапке. При совместимости ядро обновляется отдельно через клиент без переустановки приложения. Ручная замена исполняемого файла не требуется.

Пакет независимого релиза содержит:

| Файл | Назначение |
| --- | --- |
| `FlClashCore.exe` | Исполняемый файл ядра Windows amd64 |
| `core-manifest.json` | Подписанный манифест для проверки версии и целостности обновления |

Ревизии Z обозначают собственную историю ядра FlClashZ, а не новые официальные версии Mihomo. Точная базовая версия, ревизии движка и адаптера, результаты проверок указаны в описаниях релизов. Поддержка конкретных возможностей IPC зависит от версии клиента.

## Для провайдеров

Ядро работает с совместимыми YAML-конфигурациями Mihomo, включая группы прокси, удалённые списки узлов, правила маршрутизации и DNS. Для динамического обновления списков используются `proxy-providers` и `rule-providers`.

Интеграция Remnawave, HWID, брендинг, данные подписки, кнопки продления и управление интерфейсом через HTTP-заголовки относятся к клиенту FlClashZ. Их настройка описана в документации клиента, а не в конфигурации ядра.

При использовании новых возможностей Mihomo проверяйте совместимость профиля с конкретной ревизией ядра и целевой версией клиента.

## Проверки релизов

Для Z6 успешно выполнены сборка независимого ядра, IPC smoke test и выбранные Go-тесты. Полная сборка клиента/установщика и ручная Windows-приёмка не входили в этот выпуск. Подписанный релиз содержит сведения о происхождении сборки и проверенном артефакте.

## Исходные проекты

- [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo)
- [Dreamacro/clash](https://github.com/Dreamacro/clash)
- [SagerNet/sing-box](https://github.com/SagerNet/sing-box)
- [riobard/go-shadowsocks2](https://github.com/riobard/go-shadowsocks2)
- [v2ray/v2ray-core](https://github.com/v2ray/v2ray-core)
- [WireGuard/wireguard-go](https://github.com/WireGuard/wireguard-go)
- [yaling888/clash-plus-pro](https://github.com/yaling888/clash)

GPL-3.0. Сохраняются условия лицензии исходного проекта. Проект не является официальным релизом MetaCubeX.

**In addition, any downstream projects not affiliated with `MetaCubeX` shall not contain the word `mihomo` in their names.**
