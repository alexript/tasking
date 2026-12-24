---
schema: 1
id: BUG-01MAJSFGKKVGQSVMHK3E5820JT
kind: bug
title: Заголовок regression run показывает плейсхолдер %s
priority: 510
parent: TSK-01MA4VC5HDY620P37AFHQEPF4Y
result: Исправлено в коммите 09cf7fa. RegressionRunScreen.refreshHeader форматирует tui.regression_run_overall со статусом через l10n.Tr и выводит одним %s с bold-стилем; литеральный плейсхолдер больше не попадает на экран. TestRegressionRunScreenWalkAndDraft проверяет корректный overall и отсутствие %s. Финальный docs/demo.gif визуально подтверждает заголовок "overall skipped"; go test ./... и go vet ./... проходят.
created_at: 2026-12-24T01:08:36.0836152Z
updated_at: 2026-12-24T02:31:08.7514145Z
completed_at: 2026-12-24T02:31:08.7514145Z
reopened_at: null
deleted_at: null
---

При проверке docs/demo.gif после записи regression run заголовок экрана содержит "overall %sskipped" вместо "overall skipped". Причина в RegressionRunScreen.refreshHeader: l10n.Tr("tui.regression_run_overall") возвращает строку с %s, после чего fmt.Sprintf вставляет её как литерал, а статус подставляет вторым аргументом. Нужно форматировать overall через l10n.Tr со статусом и выводить одним %s, добавив regression test на отсутствие плейсхолдера.
