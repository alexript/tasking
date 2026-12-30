---
schema: 1
id: SUB-01MB3CJDB1NKZ7B04TK9BCHRSY
kind: subtask
title: Диагностика контраста пользовательских тем при загрузке
priority: 50
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
depends_on:
    - SUB-01MB3CJDB1NKZ7B04TK4GC2E25
    - SUB-01MB3CJDB1NKZ7B04TK6C5EGEN
result: |-
    Реализована диагностика контраста пользовательских тем при загрузке по согласованному решению шага 1 (отчёт `DOC-01MB3DCTYJCRZX8CSJFS0H71P2`, раздел 4). Контрастно проваленная пользовательская тема теперь отклоняется ошибкой в `loadFile`/`LoadCustom`/`Load` с именем темы и полным списком проваленных фактических пар, а приложение при старте продолжает работать на встроенных темах и показывает ошибку в статусе.

    Коммиты:
    - Код, тесты и фикстуры: `98d3dc4` (`feat(theme): reject low contrast custom themes at load time`, 8 файлов).
    - Обновление продуктового плана через MCP `tasking_document_update` (серверный коммит `faf0c64`).

    Что изменено в production-коде:
    1. `internal/theme/contrast.go`:
       - Добавлена константа общего порога `minTextContrastRatio = 4.5` (WCAG 2.1, та же функция `contrastRatio` и тот же список из 16 фактических пар `textContrastPairs(t Theme)`, который уже используется guard-тестом `TestBuiltinControlContrast` — дублирования списка или второй функции расчёта нет).
       - Добавлена `lowContrastFailures(t Theme) []string`: идёт по 16 парам в порядке списка, дедуплицирует по **неупорядоченной hex-паре** цветов (`Color.Hex()` с min/max — симметричные/одинаковые пары цветов в разных ролях выводятся один раз), вычисляет `contrastRatio` и для `ratio < 4.5` формирует строку `<pair>: fg=#rrggbb on bg=#rrggbb ratio=X.XX (need >=4.5)` (имя пары, hex fg, hex bg, ratio с двумя знаками после запятой).
    2. `internal/theme/load.go`:
       - Проверка вызывается в конце `loadFile` **после применения всех YAML-переопределений на унаследованную от `Default()` структуру `custom`** — так диагностируются и явно заданные цвета, и поля, оставшиеся по умолчанию на чужом фоне, и пара `InverseText on PrimaryText` для кастомного `primary-text`.
       - При наличии хотя бы одного провала возвращается `Theme{}, fmt.Errorf("theme %s (%s) low contrast text pairs: %s", custom.Name, path, strings.Join(failures, "; "))` — перечисляет имя темы, путь файла и **все** проваленные пары через `; ` за один запуск (не только первую).
       - Проверяются только 16 фактических пар: нерисуемые логические пары `selector`/`selector/options`, стилевые не-ratio инварианты `ButtonBackground != ContrastBg` / `ButtonText != ButtonDisabledText` и сторонние chroma-токены Markdown CodeBlock в ошибку пользовательской темы не превращаются.
       - Путь диагностики до пользователя уже существовал и подтверждён тестом: `NewWithOptions` при ошибке `theme.Load()` берёт `theme.Builtins()`, `resolveAppTheme` выбирает встроенный `Default()` и сохраняет `themeErr`, затем `app.setError(themeErr)` показывает его в строке статуса (без паники и без потери встроенных тем). В UX-харнессе ошибка `theme.LoadCustom` возвращается из `NewUXApp` с префиксом `load UX fixture themes: ...` (см. отчёт раздел 4).

    Приведённые к контрастным значениям фикстуры (точно по отчёту, с осмысленными assert'ами без ослабления смысла тестов):
    1. `internal/theme/theme_test.go`:
       - `TestLoadCustomThemesAndXDGPriority`: `accent '#010203'` → `'#80c0ff'`, `primary-text '#112233'` → `'#f5f5f5'` (вместо предложенного `#e0e0e0` — проверка показала, что `#e0e0e0` на унаследованном `MoreContrastBackgroundColor` Default `#008000` даёт только 3.89:1 < 4.5 на паре `dropdown/options`; `#f5f5f5` даёт 4.71:1 на `#008000` и остаётся заметно отличным от Default `#ffffff`, сохраняя проверку `!= Default().PrimaryTextColor`), `muted '#445566'` → `'#b0b0b0'`, assert `shared.Muted` обновлён на `#b0b0b0`.
       - `TestSystemThemePriorityFollowsXDGDirectoryOrder`: `accent` low `'#80c0ff'`, high `'#60b0ff'`, оба assert'а цвета `shared.Accent` обновлены на `#60b0ff` и `#80c0ff` (проверка XDG-приоритета сохранена).
    2. `internal/tui/settings_test.go` (`TestCustomThemeSelectionPersistsAcrossRuns`): `personal` тема `highlight: '#112233'` → `'#f0c060'`, assert `reopened.ColorTheme.Highlight` обновлён на `#f0c060` (`accent #a1b2c3` и `primitive #010203` сохранены и проверяются как раньше).
    3. `internal/tui/ux_app_test.go` (`TestUXAppLoadsCustomThemeFixture`): fixture `ocean` `accent: "#040506"` → `"#66c0d0"` (`primitive-background "#010203"` и проверки `Ocean`/выбора/применения сохранены).
    4. `.tasking/ux/scenarios/change-theme.yaml` (fixture theme `ocean`): дописаны 4 контрастных поля из отчёта (`muted: '#909090'`, `tertiary-text: '#909090'`, `more-contrast-background: '#283848'`, `error: '#ff6b6b'`) — сохраняют прежний характер Ocean (тёмно-синий фон, голубой primary/accent, жёлтый highlight). Содержимое YAML `ocean` побайтово совпадает с проверенной константой `validOcean` в unit-тесте. Версия сценария `version: 1` и `fixture.version: 1` не менялась (меняются только визуальные цвета кастомной темы); обновление baseline `change-theme` относится к следующей подзадаче index 4.

    Новые тесты:
    - `internal/theme/load_contrast_test.go`:
      - `TestLowContrastFailuresBuiltinsClean`: `lowContrastFailures` возвращает пустой список для всех 7 встроенных тем и `Default()` — критерий единый для встроенных и пользовательских тем.
      - `TestLoadCustomContrastValidation` (6 подтестов через `loadFile`, `LoadCustom` и `Load` по XDG): валидная полная тема загружается через оба пути без ошибки и видна в реестре; валидная частичная тема с контрастным переопределением проходит без диагностики; проваленная тема `muddy` отклоняется с ошибкой, содержащей имя `muddy`, путь файла, `low contrast`, имена проваленных пар (`text/plain`, `accent/data`), hex `fg=#202020` / `bg=#1e1e1e` и `ratio=` — с агрегацией нескольких пар (`>= 2` вхождений `ratio=` в одном сообщении); наследованный дефолтный `field/display` проваливается на кастомном белом `contrast-background` с `ratio=1.00` и чётким именем пары; дедупликация одинаковой hex-пары проверена ровно одним вхождением `fg=#303030 on bg=#303030 ratio=1.00` для трёх одинаковых hex пар в `textContrastPairs`; путь `Load()` через XDG-каталог отклоняет `badcontrast` с понятной диагностикой.
    - `internal/tui/custom_theme_fallback_test.go` (`TestLowContrastCustomThemeFallsBackToBuiltinsOnStartup`): пишет контрастно проваленную тему `broken-contrast` в user XDG themes, выбирает её в project-конфигурации, перезапускает приложение через `New(app.Service)` — приложение не падает, применяет встроенную тему `theme.Default()` (её имя и `Accent` совпадают с встроенными), а строка статуса содержит `broken-contrast` и `low contrast` (`NO_COLOR` в тесте снят, чтобы не перекрывать `themeErr` предупреждением цветов, исходный `tview.Styles` восстанавливается в cleanup).

    Проверки:
    - `gofmt` чисто (`test -z "$(gofmt -l internal/)"`).
    - `go test ./...` — все пакеты ok; `go test -race ./...` — полный прогон зелёный (все пакеты ok, exit 0); `go vet ./...` и `go build .` — без ошибок (`./tasking` удалён).
    - Покрытие `scripts/check-coverage.sh` — **86.1%** (порог 60%), `coverage.out` удалён.
    - `tasking_validate` через MCP → `{"valid": true, "issues": null}`.
    - Продуктовый план `DOC-01MAC8TJ9VF5KXW9BJE899823Z` обновлён в разделе **6.4 «Настройки»** сразу после списка возможностей настроек (по структуре плана; раздел 11 в плане — встроенная бизнес-логика lisp) абзацем с правилом валидации пользовательских тем: порог 4.5, 16 общих пар `textContrastPairs`, дедуп hex-пар, формат ошибки и агрегация всех провалов, исключения (нерисуемые selector, не-ratio инварианты, chroma CodeBlock), путь fallback на `Builtins()`/`Default()` + `themeErr` в статусе и ссылка на отчёт `DOC-01MB3DCTYJCRZX8CSJFS0H71P2`. Обновление выполнено через официальный MCP `tasking_document_get`/`tasking_document_update` без front matter в `content` (сервер перезаписал front matter сам, сделал серверный коммит `faf0c64` и запись перепроверена повторным `get`).

    Границы scope и UX/tape:
    - Работа строго в индексе 3 (`internal/theme` загрузка/валидация, unit-тесты, обновление фикстур и продуктового плана). `docs/configuration.md`, `*.tape`/GIF и baseline `change-theme` НЕ менялись: визуальное изменение цветов fixture `ocean` и перезапись GIF/baseline отнесены согласованным отчётом и описанием родителя к разблокированной теперь подзадаче index 4 `SUB-01MB3CJDB1NKZ7B04TKBD5GK3J`. Обновление кода (`internal/theme/load.go` отклоняет плохие темы) делает поведение загрузки пользовательских тем более строгим — для конечных пользователей правила описывает index 4 в `docs/configuration.md`.
    - MCP-сервер пересобран/перезапущен после коммита кода `98d3dc4` и проверен `tasking_server_info` до обновления документа: `server_stale=false`, `server_commit == project_git_head` (`98d3dc4`); серверный коммит обновления плана (`faf0c64`) трогает только `.tasking/`, поэтому сервер остаётся нестейлым. Git-рабочее дерево чистое (`git status --short` пусто). Подзадача не имеет активных дочерних сущностей и закрывается с непустым результатом.
created_at: 2026-12-30T11:50:04.897945883Z
updated_at: 2026-12-30T17:35:17.088067686Z
completed_at: 2026-12-30T17:35:17.088067686Z
reopened_at: null
deleted_at: null
---

Реализовать решение из шага 1 для загрузки пользовательских тем в internal/theme/load.go: загрузка проверяет фактические текстовые пары по тому же порогу/правилам и выдаёт диагностику с именем пользовательской темы и конкретной проваленной парой цветов/контрастом. Покрыть unit-тестами валидную и проваленную пользовательские темы (все провалы имеют понятные имена/пары, валидная тема проходит без диагностики). Обновить решение в продуктовом плане (документ DOC-01MAC8TJ9VF5KXW9BJE899823Z через MCP document_update или раздел 11/конфигурацию — по структуре плана). Стандартные тесты/vet.

<!-- tasking-decompose:fingerprint=e7a9b6b2ddbf0df7645f00e6e70b90d638fb80284e52358d05468ea02c2588ca:index=3 -->
