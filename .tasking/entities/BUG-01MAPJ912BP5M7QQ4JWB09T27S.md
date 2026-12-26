---
schema: 1
id: BUG-01MAPJ912BP5M7QQ4JWB09T27S
kind: bug
title: 'UX evaluator: критерии со снятым evidence помечаются failed (связь criteria→step snapshots теряется)'
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Исправлено, зафиксировано коммитом 5dc0792 + авто-коммиты baseline b1a6af0.

    Коренные причины (все проявления — от захвата снапшотов, не от оценщика):
    1. uxActiveViewport для страницы настроек использовал Form.GetInnerRect() как единственный clip-регион: кнопки settings.save/apply-session/reset/cancel (ButtonBar) и settings.sources (правая колонка) получали Visible=false при реальных bounds → 6 критериев не находили evidence ни в одном step-снапшоте. Исправлено: видимость оценивается относительно региона-владельца (form inner / ButtonBar / Sources), тест TestUXSettingsButtonsAndSourcesReportVisibility.
    2. tview.DropDown не отдаёт опции публичным API, Text контрола был пуст → критерии доступности тем (latte/frappe/macchiato) нес satisfiable. Исправлено: Text settings.theme = joined DisplayName() тем.
    3. Replay старого отчёта (без поля locale) сбрасывал goal_achieved: ApplySession/Save перезагружали конфиг сервера (locale: ru-RU), ApplyLocale внутри загрузки менял глобальную локаль сессии → критерии project_scope/user_scope/user_write_protected падали. Исправлено: пиннинг локали в базовую конфигурацию UX-приложения (pinConfigLocale), тест TestUXAppLocalePinSurvivesSettingsReload.
    4. status.level в снапшоте определялся хардкод-префиксом "Error:" → при не-английской локали level всегда info. Исправлено: сравнение с l10n.Tr("tui.error").

    Проверки: go test ./... зелёный; race на internal/tui, internal/ux, internal/mcpserver чист, кроме пресуществующей гонки TestConfirmDeleteButtonsAreSeparatedAndSafeToClick (BUG-01MAQ7F97ESREEPTJA8EWE0CN1). go vet, go build — ок.

    Воспроизведение: replay RPT-01MAPGJHS42WYA6NAT3PADTMPG на свежем бинарнике — 45 шагов, goal_achieved=true (источник тоже true), 0 failed-критериев из 21, все criteria same:true. Baselines change-theme.json/.md перезаписаны через tasking_ux_save_baseline; tasking_ux_compare против нового baseline — чистый (нет regressed/new, goal_changed=false).
created_at: 2026-12-25T12:19:41.259933332Z
updated_at: 2026-12-26T08:32:32.307813095Z
completed_at: 2026-12-26T08:32:32.307813095Z
reopened_at: null
deleted_at: null
---

Что делал: сценарий change-theme, сессия UXS-01MAPGJHS42WYA6NAT3PADTMPG, 45 шагов. Все ключевые действия выполнены и зафиксированы в step-снапшотах: apply session нажат 4 раза (шаги 8, 13, 17, 25 — статус «Session settings applied (temporary)», theme source=session); save в project-конфиг (шаг 41 — «Settings saved», theme value=catppuccin-mocha source=project); user-scope save отклонён (шаг 33 — статус level=error «Error: user configuration is read-only during UX research»); reset project key theme (шаг 44 — theme source=base value=light, статус info).

Что произошло: tasking_ux_finish оценил 9 из 21 критерия как failed, присвоив им единственное evidence «screen-final» вместо шагов, где поведение реально зафиксировано: apply_available, apply_session, save_available, reset_available, reset_project_override, user_write_protected. Примеры: apply_session провален, хотя шаги 8/13/17/25 содержат явный статус применения сессии; user_write_protected провален, хотя шаг 33 содержит error-статус блокировки user-конфигурации. Дополнительно: replay того же отчёта сбрасывает goal_achieved с true на false (source_goal_achieved=true, replay goal_achieved=false), хотя все 45 шагов проигрались и все критерии same:true.

Блокирующий эффект: результат оценки UX-сценариев ненадёжен — подтверждённое поведение помечается невыполненным; доверие к goal_achieved и метрикам criteria снижается, отчёты требуют ручной перепроверки по steps.jsonl.
