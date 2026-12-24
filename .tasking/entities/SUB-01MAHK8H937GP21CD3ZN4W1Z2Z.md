---
schema: 1
id: SUB-01MAHK8H937GP21CD3ZN4W1Z2Z
kind: subtask
title: Прокрутка и resize regression экранов
priority: 510
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
result: |-
    Реализованы горизонтальная и вертикальная прокрутка таблиц и превью regression-экранов (браузер, viewer, run) и устойчивость раскладки к 120×40 и 80×24. Коммит 91e849a.

    1) Таблицы браузера и run-экрана: SetSelectable(true, true) — Left/Right двигают выделение по колонкам, tview clamp-to-selection делает выбранную колонку полностью видимой, поэтому колонки, скрытые за широкими Unicode-заголовками (cases/outcome/updated), становятся доступны; вертикальная прокрутка через выборку и колесо. Ячейки заголовков ограничены SetMaxWidth(regressionTitleMaxWidth=30) — узкие панели сохраняют колонки, длинные имена обрезаются с «…» (полное имя остаётся в превью/просмотрщике).

    2) Попутно исправлен реальный дефект раскладки: в OpenPlan Flex-тело создавалось без SetDirection(FlexRow), из-за чего подсказка viewer'а рендерилась вертикальной колонкой у правого края на всех размерах. Теперь панель на всю ширину + строка-подсказка снизу.

    3) Tab-циклы фокуса: браузер Table↔Preview (Tab/Backtab), run-экран Cases → заметка → детали → Cases; клавиши статусов p/f/b/s/n действуют только при фокусе на таблице, чтобы стрелки прокрутки деталей не меняли статусы. Обновлены подсказки футеров в 9 локалях через localetl (Tab preview; Tab note → details) + validate.

    4) Тесты SimulationScreen (internal/tui/regressions_scroll_test.go): браузер — 4 колонки на 120×40 при длинном Unicode-заголовке, End/Home-прокрутка, при 80×24 последняя колонка появляется после Right и исчезает после Left, Tab-фокус на превью, PgDn/Right прокрутка превью с сохранением позиции при resize; viewer — горизонтальная подсказка, прокрутка по обеим осям с сохранением при 120↔80; run — цикл фокуса, скролл деталей, guard статусов, шапка колонки, подсказка футера.

    Проверки: gofmt, go test ./... (18 ok), go test -race ./internal/..., go vet, go build, покрытие 83.6% (мин. 60).
created_at: 2026-12-23T14:00:41.507827724Z
updated_at: 2026-12-24T08:27:27.018173797Z
completed_at: 2026-12-24T08:27:27.018173797Z
reopened_at: null
deleted_at: null
---

Таблица и preview regression браузера/viewer/run поддерживают горизонтальную и вертикальную прокрутку; layout устойчив к resize 120×40 и 80×24 (панели сужаются, длинные Unicode-имена и заголовки не ломают рендер). Тесты SimulationScreen на оба размера.

<!-- tasking-decompose:fingerprint=9e29d4e9cab0daeb7d3c4ebbe3e428a576e20778a9e2a85e372cb65f5b887982:index=4 -->
