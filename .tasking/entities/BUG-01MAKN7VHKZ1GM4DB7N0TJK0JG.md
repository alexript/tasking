---
schema: 1
id: BUG-01MAKN7VHKZ1GM4DB7N0TJK0JG
kind: bug
title: Заголовок TUI показывает сырые mode.* ключи на экранах без локализации режима
priority: 400
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
created_at: 2026-12-24T09:13:45.267475581Z
updated_at: 2026-12-24T09:13:45.267475581Z
completed_at: null
reopened_at: null
deleted_at: null
---

Проявление: заголовок TUI показывает сырой ключ локализации вместо названия режима. setMode (internal/tui/presentation.go:41-43) вызывает l10n.Tr("mode."+page); при отсутствии ключа l10n возвращает сам ключ (internal/l10n/l10n.go:141), и пользователь видит «tasking · <root> · mode.regressions» и т.п.

Воспроизведение: открыть любой экран регрессий ('g' в дереве) — заголовок «mode.regressions»; открыть план — «mode.regression-plan»; форма редактирования — «mode.regression-plan-form»; экран запуска — «mode.regression-run»; история — «mode.regression-run-summary». Всё время видимо, не мигает.

Диагностика: сравнение имён страниц (AddAndSwitchToPage/SwitchToPage в internal/tui) с ключами mode.* в internal/l10n/locales/en-US/messages.yml даёт 35 страниц без ключей. Полноэкранные с видимым заголовком: regressions, regression-plan, regression-plan-form, regression-run, regression-run-summary, resource, scenario-form, criteria-form, fixture-form, persona-form, persona-preview, persona-smoke, persona-smoke-issues, persona-smoke-pick, ux-resources, ux-relations, ux-replay, ux-compare, ux-baseline, ux-baseline-save, agent-permission. Транзиентные модалки (confirm-delete, *-confirm, *-preview, regression-plan-delete, resource-save и т.д.) перекрывают заголовок и требуют триажа при реализации. Режим regression-case-form (добавлен в SUB-01MAJCC94BVPN58NVHFHAK8RFW) локализован корректно — на него баг не распространяется.

Эффект: на всех основных экранах регрессий и UX-экранах пользователь видит технические ключи вместо названия режима; это нарушает смысл задачи TSK-01MA0K35MZWG8GM6WRP123VBZN «Показывать текущий режим в заголовке TUI».

Предлагаемое направление: добавить ключи mode.* для полноэкранных страниц во все 9 локалей (localetl); для транзиентных страниц решить — ключ или сохранение предыдущего режима в setMode; контракт-тест, что каждая страница, передаваемая в AddAndSwitchToPage/SwitchToPage, имеет ключ mode.* во всех локалях.
