---
schema: 1
id: BUG-01MAPJ99F1Y91XABQ8Q3SFFNES
kind: bug
title: "UX rule-проверки: selector_without_affordance/input_without_label ложно срабатывают — chevron \U000F0043 и label рендерятся, но не видны правилам"
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено коммитом a7ac950. По evidence отчёта RPT-01MAPGJHS42WYA6NAT3PADTMPG установлено, что находка input_without_label (settings.keys) была истинной, а не ложной: у YAML-редактора ключей не было ни метаданных label, ни отрисованного лейбла (строки y=29–33 между «Agents» и «Project key to reset:» пустые). Исправление: добавлен l10n-ключ tui.key_bindings во все 9 локалей через localetl (validate OK) и SetLabel для s.Keys в configureAgentsAndKeys (internal/tui/settings.go:266). Правило selector_without_affordance уже было исправлено ранее (e3a50b3). Проверки: gofmt, go build, go vet, go test ./..., go test -race ./... — все зелёные; добавлен тест на непустой label settings.keys/settings.agents (internal/tui/ux_controls_test.go). Проверка через UX MCP показала, что long-running MCP-сервер обслуживает бинарник до пересборки — для UX-проверок фикса сервер должен быть перезапущен (бинарник ~/go/bin/tasking пересобран).'
created_at: 2026-12-25T12:19:49.857666093Z
updated_at: 2026-12-26T12:57:34.302367425Z
completed_at: 2026-12-26T12:57:34.302367425Z
reopened_at: null
deleted_at: null
---

Что делал: сценарий change-theme, сессия UXS-01MAPGJHS42WYA6NAT3PADTMPG, отчёт RPT-01MAPGJHS42WYA6NAT3PADTMPG, экран settings.

Что произошло: rule-based находки selector_without_affordance (6 шт.: settings.theme, settings.scope, settings.locale, settings.nerdfont, settings.agents, settings.reset-key) и input_without_label (settings.keys). При этом в отрисованном тексте экрана у всех этих селекторов виден индикатор dropdown — glyph «󰁃» (chevron-down) сразу после значения (например, «Theme: Catppuccin Mocha 󰁃»). Правило, по-видимому, проверяет метаданные контрола, а не отрисованный текст, поэтому видимый в UI индикатор не засчитывается.

Блокирующий эффект: ложноположительные находки засоряют каждый отчёт по экрану настроек (7 находок medium на сценарий), отвлекают от реальных проблем и размывают ценность rule-проверок; любой сценарий, открывающий settings, получает эти находки независимо от реального состояния UI.

## Прогресс 2026-12-25

Часть selector_without_affordance исправлена коммитом e3a50b3 (закрыт дочерний BUG-01MAPR2RH72PK3YD8YW2S3C995): правило теперь проверяет отрисованную строку контрола по bounds и принимает «▼» и nerd-font chevron U+F0043. Остаётся часть input_without_label (settings.keys).
