---
schema: 1
id: BUG-01MAPJ99F1Y91XABQ8Q3SFFNES
kind: bug
title: "UX rule-проверки: selector_without_affordance/input_without_label ложно срабатывают — chevron \U000F0043 и label рендерятся, но не видны правилам"
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T12:19:49.857666093Z
updated_at: 2026-12-25T18:11:59.452707631Z
completed_at: null
reopened_at: null
deleted_at: null
---

Что делал: сценарий change-theme, сессия UXS-01MAPGJHS42WYA6NAT3PADTMPG, отчёт RPT-01MAPGJHS42WYA6NAT3PADTMPG, экран settings.

Что произошло: rule-based находки selector_without_affordance (6 шт.: settings.theme, settings.scope, settings.locale, settings.nerdfont, settings.agents, settings.reset-key) и input_without_label (settings.keys). При этом в отрисованном тексте экрана у всех этих селекторов виден индикатор dropdown — glyph «󰁃» (chevron-down) сразу после значения (например, «Theme: Catppuccin Mocha 󰁃»). Правило, по-видимому, проверяет метаданные контрола, а не отрисованный текст, поэтому видимый в UI индикатор не засчитывается.

Блокирующий эффект: ложноположительные находки засоряют каждый отчёт по экрану настроек (7 находок medium на сценарий), отвлекают от реальных проблем и размывают ценность rule-проверок; любой сценарий, открывающий settings, получает эти находки независимо от реального состояния UI.

## Прогресс 2026-12-25

Часть selector_without_affordance исправлена коммитом e3a50b3 (закрыт дочерний BUG-01MAPR2RH72PK3YD8YW2S3C995): правило теперь проверяет отрисованную строку контрола по bounds и принимает «▼» и nerd-font chevron U+F0043. Остаётся часть input_without_label (settings.keys).
