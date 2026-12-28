---
schema: 1
id: SUB-01MAY3YF5RA288PT5CTSTW8AGQ
kind: subtask
title: Документация и UX резолюции закрытия
priority: 30
parent: TSK-01MAXZ2NKWJ1DPRYGEW38YM69A
depends_on:
    - SUB-01MAY3YF5RA288PT5CTS7AFYAH
result: 'Обновлена docs/data-model.md: Details показывает completed_at и рендерит непустой result как Markdown после описания, включая reopen. Ссылка README на главу проверена. Tape/GIF не менялись: существующие записи не завершают сущности и поэтому не показывают новые поля. Обновлены только затронутые UX baselines из fresh finished runs: find-and-edit-task (RPT-01MAYANPTS5QAFAYRNKFFQ51S5, commit 11dc395), dependency-readiness (RPT-01MAYAQF18S2HD29CM18NYHNZM, commit 0c925fa), complete-reopen-hierarchy (новый полный run RPT-01MAYAWQVR9HQ358S5EPYS2R6V, 13/13 criteria, commit 6298a31). Compare не выявил regressed/new findings; повторный replay нового complete-reopen baseline RPT-01MAYB9J7BE6SK8VDTS1YHQ7RK прошёл 34 шага, goal_achieved=true. Зарегистрированы обнаруженные проблемы Tasking: BUG-01MAYAPN2EE97N6E0KGN105J3G (старый complete-reopen replay теряет entity-form.result) и BUG-01MAYARQ7M7E1HXYTXS08E42VT (versioned baseline требует отсутствующий XDG report). Пройдены go test ./..., go test -race ./..., go vet ./..., go build .; покрытие 84.7% при минимуме 60%. Коммит документации: 3dd53fe.'
created_at: 2026-12-28T10:43:10.648593996Z
updated_at: 2026-12-28T13:01:25.35330313Z
completed_at: 2026-12-28T13:01:25.35330313Z
reopened_at: null
deleted_at: null
---

Обновить описание Details при необходимости, затронутые tape/GIF (entity-lifecycle/find-and-edit-task и другие реально показывающие Details) и UX baselines из fresh finished runs; проверить ссылки и replay.

<!-- tasking-decompose:fingerprint=777537ff36c82f7b6b351c0426e3b23f723a1605f37274c93a1fd42fb88bf6ff:index=1 -->
