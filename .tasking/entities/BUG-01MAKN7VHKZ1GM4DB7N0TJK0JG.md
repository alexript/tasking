---
schema: 1
id: BUG-01MAKN7VHKZ1GM4DB7N0TJK0JG
kind: bug
title: Заголовок TUI показывает сырые mode.* ключи на экранах без локализации режима
priority: 400
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
result: 'Исправлено: заголовок TUI показывает локализованные названия режимов вместо сырых mode.* ключей. Добавлены 29 ключей mode.* для всех полноэкранных страниц (regressions, regression-plan(+form/preview), regression-run(+summary), resource(+preview/conflict/save), scenario/criteria/fixture/persona формы и preview/smoke-панели, ux-resources/relations/replay/compare/baseline/baseline-save, общий mode.ux-report для динамических страниц «ux-report-<id>») во все 9 локалей через localetl (validate OK, 715 ключей в каждой). setMode в internal/tui/presentation.go: 10 транзиентных оверлеев-модалок (confirm-delete, group-delete, agent-permission, regression-plan-delete/-form-confirm, regression-run-confirm, resource-confirm, persona/scenario-save-confirm, ux-baseline-save-confirm) сохраняют режим, заголовок и подсказки нижнего экрана; страницы без ключа не переключают режим; modeKey маппит префикс ux-report- на mode.ux-report. Добавлены l10n.Has/HasIn (internal/l10n/l10n.go). Контракт-тест internal/tui/presentation_mode_test.go сканирует литералы AddAndSwitchToPage/SwitchToPage/AddPage/showSaveWarningsConfirm в исходниках пакета и требует ключ во всех локалях либо регистрацию в transientModePages; SimulationScreen-тест проверяет заголовки regressions/regression-plan и сохранение режима под модалкой. Проверки: go test ./..., go test -race ./..., go vet, go build, coverage 83.6% (минимум 60%). Ограничение: перезапись docs/demo.gif пропущена по явному разрешению пользователя после двух OOM-прерываний записи (vhs поднимает headless Chromium); GIF восстановлен из HEAD, фикс без GIF, перезапись отслеживается в TSK-01MAKQGE4N1EHJZRRH74VC00AV.'
created_at: 2026-12-24T09:13:45.267475581Z
updated_at: 2026-12-24T09:53:54.080771352Z
completed_at: 2026-12-24T09:53:54.080771352Z
reopened_at: null
deleted_at: null
---

Проявление: заголовок TUI показывает сырой ключ локализации вместо названия режима. setMode (internal/tui/presentation.go:41-43) вызывает l10n.Tr("mode."+page); при отсутствии ключа l10n возвращает сам ключ (internal/l10n/l10n.go:141), и пользователь видит «tasking · <root> · mode.regressions» и т.п.

Воспроизведение: открыть любой экран регрессий ('g' в дереве) — заголовок «mode.regressions»; открыть план — «mode.regression-plan»; форма редактирования — «mode.regression-plan-form»; экран запуска — «mode.regression-run»; история — «mode.regression-run-summary». Всё время видимо, не мигает.

Диагностика: сравнение имён страниц (AddAndSwitchToPage/SwitchToPage в internal/tui) с ключами mode.* в internal/l10n/locales/en-US/messages.yml даёт 35 страниц без ключей. Полноэкранные с видимым заголовком: regressions, regression-plan, regression-plan-form, regression-run, regression-run-summary, resource, scenario-form, criteria-form, fixture-form, persona-form, persona-preview, persona-smoke, persona-smoke-issues, persona-smoke-pick, ux-resources, ux-relations, ux-replay, ux-compare, ux-baseline, ux-baseline-save, agent-permission. Транзиентные модалки (confirm-delete, *-confirm, *-preview, regression-plan-delete, resource-save и т.д.) перекрывают заголовок и требуют триажа при реализации. Режим regression-case-form (добавлен в SUB-01MAJCC94BVPN58NVHFHAK8RFW) локализован корректно — на него баг не распространяется.

Эффект: на всех основных экранах регрессий и UX-экранах пользователь видит технические ключи вместо названия режима; это нарушает смысл задачи TSK-01MA0K35MZWG8GM6WRP123VBZN «Показывать текущий режим в заголовке TUI».

Предлагаемое направление: добавить ключи mode.* для полноэкранных страниц во все 9 локалей (localetl); для транзиентных страниц решить — ключ или сохранение предыдущего режима в setMode; контракт-тест, что каждая страница, передаваемая в AddAndSwitchToPage/SwitchToPage, имеет ключ mode.* во всех локалях.
