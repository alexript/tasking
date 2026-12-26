---
schema: 1
id: EPI-01MAP1MKHR9GXERY887QPB4CXX
kind: epic
title: 'Рефакторинг кодовой базы: читаемость, дедупликация, антипаттерны'
priority: 50
created_at: 2026-12-25T07:28:54.840487796Z
updated_at: 2026-12-26T22:43:49.038635291Z
completed_at: 2026-12-26T22:43:49.038635291Z
reopened_at: null
deleted_at: null
---

Повысить читаемость и сопровождаемость исходного кода Tasking: дедуплицировать повторяющийся код, устранить антипаттерны, разбить гигантские функции и файлы. Поведение продукта не меняется — только внутренняя структура кода; все стандартные проверки (gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage) должны проходить на каждом шаге.

## Найденные цели рефакторинга (анализ 2026-12-25)

1. Дублирование каркаса TUI-форм UX-ресурсов: persona_form.go (791 строк), fixture_form.go (589), criteria_form.go (543), regression_plan_form.go (480) повторяют общий каркас (Form/Layout, save/cancel-кнопки, readonlyInput, inputCapture, dirty-state, smoke-стейты персоны). Кандидат на общий базовый компонент формы.
2. internal/ux/types.go (1189 строк, 14 методов Validate) — повторяющийся боилерплейт валидации: проверки "is required", positive-чеки, map'ы дедупликации ID. Кандидат на внутренние хелперы валидации.
3. Дублирование атомарной записи файлов: internal/localetl/store.go (Store.Save) дублирует логику internal/storage/atomic.go (temp+rename+fsync+sync родительской директории, retry на Windows).
4. Длинные функции (80+ строк, 24 штуки): ShowSettings (167), decomposeTaskTool (158), stageSubtaskBatch (139), AnalyzePriorities (123), newAppWithDependencies (122), ShowRegressionRun (119), Report.Validate (115), materializeUXFixture (115), StartUXDriver (113), BuildReferences (111), ShowSearch (106) и др.
5. Дублирование в тестах: повторяющийся код вызова MCP tools и marshal/unmarshal StructuredContent (mcpserver, cli, tui), повторяющаяся сборка тестового бинаря, helpers чтения HEAD/коммита в git-тестах. Кандидат на внутренние testutil-пакеты.
6. Разбросанные литералы путей и имён (".tasking" — 126 вхождений, "config.yaml" — 66) — кандидат на константы в одном месте.

## Критерий готовности эпика

Все дочерние задачи выполнены: дублирование устранено, длинные функции декомпозированы, антипаттерны устранены, публичное поведение (TUI, MCP, ACP, CLI, форматы файлов) не изменилось, стандартные test/race/vet/build/coverage-проверки проходят.
