---
schema: 1
id: SUB-01MAXZYD96Q9YG7542HX02F647
kind: subtask
title: Начало текста и scrollbar в описании сущности
priority: 20
parent: TSK-01MAPR05HCX0CKBRJKKQJGDSSQ
result: 'Добавлен reusable `scrollableTextArea` на tview.TextArea: сохраняет FormItem API, вычисляет viewport с учётом label/field size, использует tview.WordWrap для полной высоты, GetOffset для позиции, рисует `┃` только при переполнении и при `scrollbars=true`. Wrap и word wrap оставлены включёнными — это зафиксированная горизонтальная политика, отдельный horizontal scrollbar не нужен. EntityForm.description использует обёртку; ShowEdit вызывает SetText(..., false), поэтому курсор и скролл открываются в начале. focusedForm band styling и formItemUXControl поддерживают новый тип, control_id/value сохранены. SimulationScreen тесты на 120×40/80×24 проверяют начальный FIRST LINE, отсутствие LAST LINE, нулевые cursor/offset, видимый thumb, движение после 10 реальных PgDn, scrollbars=false, отсутствие scrollbar для короткого текста; отдельный UX test проверяет ID и значение. Коммит 3121989 (`fix(tui): open entity descriptions at the top with scrollbars`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.7%. Новых строк локализации нет.'
created_at: 2026-12-28T09:33:14.406518912Z
updated_at: 2026-12-28T09:56:55.412086014Z
completed_at: 2026-12-28T09:56:55.412086014Z
reopened_at: null
deleted_at: null
---

Исправить открытие entity description с курсором/скроллом в начале; добавить reusable обёртку TextArea с вертикальным scrollbar при переполнении и учётом настройки scrollbars. Зафиксировать wrap как горизонтальную политику; тесты SimulationScreen 120×40/80×24 для начала текста, движения scrollbar, scrollbars=false и короткого текста.

<!-- tasking-decompose:fingerprint=07e6dfdf93e2faf6c379d8ffe0e241287910c762d91f419ce78bb3e18feb7df9:index=0 -->
