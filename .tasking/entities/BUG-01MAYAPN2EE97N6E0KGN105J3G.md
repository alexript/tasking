---
schema: 1
id: BUG-01MAYAPN2EE97N6E0KGN105J3G
kind: bug
title: Replay complete-reopen-hierarchy теряет entity-form.result
priority: 20
parent: TSK-01MAXZ2NKWJ1DPRYGEW38YM69A
result: 'Причина: старые coordinate-only клики по main.entities использовали абсолютные строки; добавление групповых строк сместило Standalone task и Ready subtask, из-за чего Enter открыл Parent task без entity-form.result. В ReplayReportWithProgress перед каждым действием текущий snapshot сопоставляется с recorded.Before. Для старых кликов восстанавливается контрол через ControlAtPoint, координаты переносятся относительно текущих bounds, а для tree строка дополнительно находится по тексту без tview-тегов. Новые клики с control_id не изменяются. Добавлен TestReplayReportRebindsLegacyTreeClickByRowText, проверяющий перенос y=8 → y=10 и сохранение control_id в новом report. Исходный проблемный RPT-01MARZFARTJ6B5ECRBFWWPB279 после исправления полностью replayed: RPT-01MAYCCF17AQ08C75SYFHXXF1E, 31 шаг, goal_achieved=true, ошибка шага 6 устранена. Обновлена docs/keyboard-controls.md. Пройдены gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; покрытие 84.7%, internal/ux 81.1%. Коммит 3b17911 (fix(ux): rebind legacy replay clicks).'
created_at: 2026-12-28T12:41:14.574963184Z
updated_at: 2026-12-28T13:19:19.015231103Z
completed_at: 2026-12-28T13:19:19.015231103Z
reopened_at: null
deleted_at: null
---

При обновлении UX baseline после появления Completed at/Result в Details вызван `tasking_ux_replay` для исходного отчёта `RPT-01MARZFARTJ6B5ECRBFWWPB279` (baseline `complete-reopen-hierarchy`). Replay остановился с ошибкой: `replay step 6: tui_failure: UXS-01MAYANYCAYD89H12S9H7RA9B0: TUI driver failure: unknown UX control "entity-form.result"`. Ожидалось воспроизведение сохранённых действий с открытием формы редактирования и доступным контролом `entity-form.result`. Фактически fresh finished run для обновления baseline не создан; заблокирована проверка и актуализация сценария `complete-reopen-hierarchy`. Нужно определить, почему записанный шаг больше не разрешает контрол (раскладка/привязка click/focus или регрессия формы), исправить воспроизведение и проверить replay всего сценария.
