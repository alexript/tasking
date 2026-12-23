---
schema: 1
id: BUG-01MAHAZBTJWD3A9B7S7Q3K1M9W
kind: bug
title: Markdown-превью форм UX-ресурсов рисуется на ширине ~13 колонок
priority: 60
parent: TSK-01MAHAZ5W04C7W03285CBNNNTC
result: 'Markdown-превью форм UX-ресурсов (сценарий, персона, редактор ресурсов) рендерится на всю доступную ширину: превью обёрнуто в detailsPanel с onResize и перерендеривается при изменении ширины, как в regression_plan_form.go. Коммит aee0ba3. Тесты расширены проверками нарисованного экрана (SimulationScreen 120×40) на неразорванную строку («Finish the checkout flow», «No prior experience», «Start, act, observe, finish.»); проверено, что тест падает на старом коде. go test ./..., -race (tui/ux), vet, build, gofmt — чисто.'
created_at: 2026-12-23T11:35:52.402246068Z
updated_at: 2026-12-23T12:43:52.161394428Z
completed_at: 2026-12-23T12:43:52.161394428Z
reopened_at: null
deleted_at: null
---

## Что происходило
Воспроизведено при реализации RegressionPlanForm.showPreview: Markdown-превью, открытое через Ctrl+P в форме сценария (ScenarioForm.showPreview, internal/tui/scenario_form.go), строится через renderMarkdown(f.previewText(), textViewWidth(view), ...) до добавления страницы. Свежесозданный TextView имеет rect 15×10, поэтому textViewWidth даёт ~13 колонок, и renderMarkdown жёстко переносит текст на ширину 13. После отрисовки перерендерива�ния нет (обычный TextView без обёртки detailsPanel), поэтому превью остаётся свёрнутым в узкую колонку на весь экран 120×40. Экран плана регрессий (RegressionPlansScreen.OpenPlan) с той же конструкцией до фикса вёл себя так же: содержимое плана печаталось по 12–13 символов в строке.

## Что ожидалось
Превью занимает доступную ширину окна и перерендеривается при resize.

## Влияние
Пользователь не может читать превью сценария/персоны/критериев; в длинных текстах строки переносятся каждые ~13 символов, доказательство: SimulationScreen 120×40 показывает «Search\nregression\nSearch\nquality\n...» вместо «Search regression».

## Предлагаемое решение
Обёртка detailsPanel с onResize + повторным renderMarkdown (см. regression_plan_form.go showPreview), переиспользовать для scenario/persona/criteria превью.
