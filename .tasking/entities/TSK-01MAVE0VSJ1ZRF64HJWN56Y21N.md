---
schema: 1
id: TSK-01MAVE0VSJ1ZRF64HJWN56Y21N
kind: task
title: Подсветка и редактирование с dirty state
priority: 20
parent: STO-01MAPSTYRKVSRMXAZDF8VX5GG0
depends_on:
    - TSK-01MAVE0VDNVZ6F961Q8NNYK5S2
result: Редактор Lisp получил подсветку на общей с просмотрщиком Chroma-основе (коммит 7661c0d). logicEditorField поверх штатной отрисовки tview.TextArea перекрашивает grapheme clusters по токенам CommonLisp в semantic colors активной темы; uniseg учитывает Unicode и прокрутку, меняется только foreground, поэтому курсор, выделение, ввод и undo сохраняют поведение TextArea. Горизонтальная прокрутка используется без переноса строк. Существующие dirty state, маркер *, подтверждение потери правок, Cancel/Esc без записи и сохранение версии проверены повторно. Новый SimulationScreen-тест TestLogicEditorHighlightsLispWithTheme проверяет цвета пунктуации, ключевых слов, строк, чисел и комментариев, а также сохранение фона выделения. Документация docs/business-logic.md и план проекта обновлены. Проверки go test ./..., go test -race ./..., go vet ./..., go build . прошли.
created_at: 2026-12-27T09:41:31.570925641Z
updated_at: 2026-12-27T18:16:12.174414426Z
completed_at: 2026-12-27T18:16:12.174414426Z
reopened_at: null
deleted_at: null
---

Редактирование с подсветкой на той же базе, что и просмотр (femto/chroma), согласованной с темой. Dirty state, подтверждение потери изменений, Cancel/Esc без записи. Часть истории STO-01MAPSTYRKVSRMXAZDF8VX5GG0.
