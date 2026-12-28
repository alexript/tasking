---
schema: 1
id: SUB-01MAY3YF5RA288PT5CTS7AFYAH
kind: subtask
title: Резолюция и дата закрытия в Details
priority: 20
parent: TSK-01MAXZ2NKWJ1DPRYGEW38YM69A
result: 'В App.Select добавлены `Completed at` перед `Reopened at` и отдельный блок `Result:` после Description. Result показывается по непустому значению независимо от kind/state и рендерится тем же renderMarkdown; label использует Muted. Добавлен `tui.completed_at` через localetl во всех 9 локалях, validate OK. SimulationScreen тесты 120×40/80×24 последовательно проверяют open без полей, done без result (только дата), done+Markdown result (дата, Result и rendered текст без `**`), reopen (Reopened at и сохранённый result, без Completed at). Дерево, поиск, ready-work и groups не изменялись. Коммит 86e3693 (`feat(tui): show completion details and resolution`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.7%.'
created_at: 2026-12-28T10:43:10.648593996Z
updated_at: 2026-12-28T10:57:03.796609234Z
completed_at: 2026-12-28T10:57:03.796609234Z
reopened_at: null
deleted_at: null
---

Показывать CompletedAt и непустой Result в панели Details независимо от kind/state, Result рендерить как Markdown с semantic label; добавить `tui.completed_at` через localetl для 9 локалей. SimulationScreen тесты 120×40/80×24: done+result, open без result, done без result, reopen с сохранённым result. Не менять дерево/поиск/ready/groups.

<!-- tasking-decompose:fingerprint=777537ff36c82f7b6b351c0426e3b23f723a1605f37274c93a1fd42fb88bf6ff:index=0 -->
