---
schema: 1
id: SUB-01MB40HVQSJ4AGHQ57850NHQT2
kind: subtask
title: Сопоставление expected в UX-критериях должно игнорировать tview-стилевые теги
priority: 20
parent: TSK-01MB12XTQVZ7E9VKVX0SX0C1JN
result: |-
    Исправлено сопоставление текста в UX success criteria: `expected` теперь сравнивается с текстом снимка/контрола без tview-стилевых тегов, поэтому inline-подсветка цветов (`[#008080]t[-]...`) и markdown-стили (`[#000000:]...`, `[-:-:-]`) больше не разрывают фразы при проверке `expected`. Коммит `150407f` (`fix(ux): strip inline style tags in criterion text matching`).

    Причина: `EvaluateCriterionAt` (`internal/ux/report.go`) вызывает `containsCompact(observed, expected)` → `CompactText`, который удалял только пробельные символы. В `search.preview` `Value` берётся из `search.Preview.GetText(false)` и содержит сырые style-теги tview; при fuzzy-запросе `task` слово «task» в описании оборачивается по буквам (`[#008080]t[-][#008080]a[-]...`), а при рендере Markdown между словами вставлены `[#000000:]`/`[-:-:-]` — поэтому `The task used by the fuzzy-search scenario.` не находилось подстрокой (`preview_follows_result` падал во всех baseline/исходных отчётах, несмотря на то, что на экране описание корректно).

    Изменения:
    - `internal/ux/report.go`: `CompactText` теперь сначала проходит через новую приватную `stripStyleTags`, затем удаляет пробельные символы (как прежде). `internal/ux` НЕ получил новых зависимостей на tview (сохранена слоистость пакета).
      - Сканер `stripStyleTags` вырезает только распознанные стилевые теги (`isStyleTagBody`): тело без пробелов/переводов строк и вложенных `[`, и при этом равно `-` (`[-]`), либо содержит `:` (`[::b]`, `[::-]`, `[-:-:-]`, `[#000000:]` и т.п.), либо начинается с `#` (`[#008080]`, hex/цветовые теги).
      - Литеральные скобки НЕ удаляются: `[square]`, markdown-ссылка `[label](https://example.test)` и незакрытая `[` сохраняются как есть (тег без `#`/`:` и не `[-]` не считается стилевым). Это безопаснее наивного `\\[[^\\]]*\\]` regex.
      - Возвращаемое критерием поле `actual` остаётся исходным наблюдаемым значением контрола (совместимость отчётов и поля `actual` не меняется; `CompareReplayCriteria` сравнивает флаги `Achieved` как и прежде).
    - Новые unit-тесты `internal/ux/criteria_tags_test.go`:
      - `TestEvaluateCriterionAtIgnoresInlineStyleTagsInPreview`: берёт ДВЕ точные сырые строки `Value` контрола `search.preview` из реального исходного отчёта `RPT-01MAPFJKJ9RV0FJV37M56WPQHG` (шаг 2 с побуквенными `[#008080]` тегами и шаг 13 с markdown-тегами `[#000000:]`/`[-:-:-]`/`[#000000::-]`) — `EvaluateCriterionAt` возвращает `achieved=true` и `CompactText(actual)` содержит компактированное ожидание; отдельно проверено, что чужой нерелевантный `expected` НЕ совпадает (`achieved=false`).
      - `TestCompactTextPreservesLiteralBracketsAndStripsStyleTags`: стилевые `[::b]`/`[#800080]`/`[-]`/`[::-]` снимаются, литеральные `[red not a style tag]` (с пробелами — не стилевой тег) и `[square]`/`[label](url)` сохраняются.

    Проверки:
    - `gofmt` чисто; `go test ./internal/ux/ -race -count=1` — зелёный; полный `go test ./...` — все пакеты ok; `go vet ./...` и `go build .` — без ошибок (`./tasking` удалён).
    - Покрытие `scripts/check-coverage.sh` — **86.1%** (порог 60%), `coverage.out` удалён.
    - MCP-сервер пересобран (`GOBIN=/home/alexript/go/bin go install .`) и перезапущен; `tasking_server_info` → `server_stale=false`, `server_commit == project_git_head` (`150407f`), чтобы следующие подзадачи прогонов UX/replay сразу использовали новый `CompactText`.
    - Baselines и YAML сценариев в этой подзадаче НЕ менялись (это следующие подзадачи 1 и 2 с зависимостью от этой). Git-дерево чистое. Подзадача не имеет дочерних сущностей и закрывается с непустым результатом.
created_at: 2026-12-30T17:39:18.393980316Z
updated_at: 2026-12-30T17:46:00.491539905Z
completed_at: 2026-12-30T17:46:00.491539905Z
reopened_at: null
deleted_at: null
---

Корневая причина провала критерия `preview_follows_result` сценария `find-and-edit-task` (проверена на root-отчёте `RPT-01MAPFJKJ9RV0FJV37M56WPQHG`, шаги 2/5/13): `EvaluateCriterionAt` (`internal/ux/report.go`) сравнивает `expected` с `control.Value`/`control.Text` через `containsCompact` → `CompactText`, который удаляет только пробельные символы, но НЕ tview-стилевые теги. В preview Markdown-описания и fuzzy-подсветка разрывают слова тегами вида `The [#008080]t[-][#008080]a[-][#008080]s[-][#008080]k[-] used by...` и `[#000000:]...` — простая фраза `The task used by the fuzzy-search scenario.` не находится. Проверено в Python: после снятия `[...]`-тегов и пробелов ожидаемая фраза находится на всех этих шагах. Исправить в `internal/ux` сопоставление текста критериев (чтобы `containsCompact`/`CompactText` игнорировал tview inline-теги цветов/стилей — например через общий с `comparableControlText` механизм, не забывая про `[-]`/`[::-]`/`[#hex:]` формы; оценить безопасность для литеральных скобок в заголовках или сделать снятие тегов в `EvaluateCriterionAt` для `Value`/`Text`/снимка), добавить unit-тесты `EvaluateCriterionAt`/`containsCompact` с `Value` preview с разрывающими слова тегами (и отсутствием регрессии для обычного текста). Стандартные `gofmt`, `go test ./...` (и затронутые пакеты под `-race`), `go vet`, `go build .` проходят, код и тесты закоммичены.

<!-- tasking-decompose:fingerprint=b85a0f6d7fb17236268c24306574782be63c86a0818fc34634078291ef205517:index=0 -->
