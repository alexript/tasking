---
schema: 1
id: BUG-01MAYAPN2EE97N6E0KGN105J3G
kind: bug
title: Replay complete-reopen-hierarchy теряет entity-form.result
priority: 20
parent: TSK-01MAXZ2NKWJ1DPRYGEW38YM69A
created_at: 2026-12-28T12:41:14.574963184Z
updated_at: 2026-12-28T12:41:14.574963184Z
completed_at: null
reopened_at: null
deleted_at: null
---

При обновлении UX baseline после появления Completed at/Result в Details вызван `tasking_ux_replay` для исходного отчёта `RPT-01MARZFARTJ6B5ECRBFWWPB279` (baseline `complete-reopen-hierarchy`). Replay остановился с ошибкой: `replay step 6: tui_failure: UXS-01MAYANYCAYD89H12S9H7RA9B0: TUI driver failure: unknown UX control "entity-form.result"`. Ожидалось воспроизведение сохранённых действий с открытием формы редактирования и доступным контролом `entity-form.result`. Фактически fresh finished run для обновления baseline не создан; заблокирована проверка и актуализация сценария `complete-reopen-hierarchy`. Нужно определить, почему записанный шаг больше не разрешает контрол (раскладка/привязка click/focus или регрессия формы), исправить воспроизведение и проверить replay всего сценария.
