---
schema: 1
id: BUG-01MB4HZQJW3BDE1HMGJPF0D2DC
kind: bug
title: 'Гонка данных на App.Session: чтение под sessionMu в flushSession против незащищённых записей полей'
priority: 80
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
result: |-
    Исправлено в коммите 567f407 (инвариант синхронизации зафиксирован в плане DOC-01MAC8TJ9VF5KXW9BJE899823Z).

    Ревизия доступа к `App.Session` и синхронизация:
    - Выявлено, что большинство продакшен-записей (`navigation.go` пропорции, `tree_cache.go` сброс `Selected`, `session.go` `rememberSelection`/`setBranchExpandedID`/`expandAncestors`, `logic_session.go` сохранение буферов, `ux_app.go` `restartUXSession`) уже держат `sessionMu`. Незащищёнными оставались чтения и прямые тестовые записи, которые гонялись с копированием `session := a.Session` в `flushSession` на горутине таймера (при `!app.running` `app.queueUpdate` в `app.go:282` исполняет колбэк сразу на горутине таймера, без перехода в event loop — именно поэтому гонка ловилась тестом).
    - Исправления:
      1. `internal/tui/session.go`: `isExpandedID` теперь берёт `sessionMu` (проверены все вызовы `isExpanded`/`isExpandedID` — вложенных локов нет). Добавлены общие методы `updateSession(func(*state.Session))` и `sessionSnapshot() state.Session` под `sessionMu`.
      2. `internal/tui/logic_session.go` (`restoreSession`): чтение `ActiveLogicBuffer` и `LogicBuffers` переведено на локальный снимок через `sessionSnapshot()` вместо чтения полей без лока.
      3. Прямые тестовые записи полей `App.Session` обёрнуты в `sessionMu`/`updateSession`: `app_test.go` (`Selected`), `markdown_test.go:165` (`DependencyProportion`), `presentation_test.go` (`DependencyProportion`, `TreeProportion`+`DetailProportion`, а чтение для `state.Save` переведено на `sessionSnapshot()`), `tree_test.go` (`Expanded`/`Collapsed`).
    - Новый регрессионный тест `internal/tui/session_race_test.go` (`TestAppSessionConcurrentAccessHasNoDataRace`): 6 горутин × 200 итераций конкурентно выполняют `updateSession` пропорций, `rememberSelection` (таймер с колбэком `flushSession`), `flushSession` напрямую, `isExpandedID`, `setBranchExpandedID` и `sessionSnapshot` — проверяет отсутствие гонок и валидность итогового снимка.

    Проверки:
    - Целевой набор `go test -race ./internal/tui/ -run 'TestAppSessionConcurrentAccessHasNoDataRace|TestMarkdownDetailsResizeRerendersAndPreservesScroll|TestSession|TestTree|TestPresentation|TestGroup|TestLogic' -count=2` — OK (rc=0, 0 DATA RACE).
    - `go vet ./...`, полный `go test ./... -count=1`, `go build .` — прошли; coverage 86.2% (порог 60%) и `tasking_validate` valid=true.
    - Полный `go test -race -p 1 -timeout 20m ./... -count=1`: ни одного `DATA RACE` в логе (mcpserver 436s, service 46s, logic 19s — зелёные). В этом прогоне из-за фоновой загрузки хоста упали 3 известных временневых/клинап флейка без гонок детектора: `TestProjectLockAcrossProcesses` (таймаут handshake подпроцесса), `TestCompleteSubtaskAfterEditingResultRealEventLoop` (дедлайн ожидания фокуса Save), `TestNonTransientPageHintsContract/logic-editor` (TempDir RemoveAll против фонового писателя). Все три отдельно перепроверены изолированно под `-race` с повторами (`-count=3` для каждого) — все прошли (0 падений, 0 DATA RACE).

    Изменения не затрагивают пользовательский TUI-поток, раскладку или baselines. Бинарник MCP не пересобирался (изменение касается синхронизации внутренних полей; при следующем UX-задании бинарник будет пересобран). Дерево git чистое.
created_at: 2026-12-30T22:43:58.68462454Z
updated_at: 2026-12-31T00:37:07.210571045Z
completed_at: 2026-12-31T00:37:07.210571045Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение

При прогоне `go test -race -p 2 ./...` под высокой нагрузкой CPU (родительский процесс параллельно занимал ~1 ядро) пакет `internal/tui` упал с `WARNING: DATA RACE` в тесте `TestMarkdownDetailsResizeRerendersAndPreservesScroll`:

- Read: `(*App).flushSession` (`internal/tui/session.go:118`, копирование `session := a.Session`) из колбэка таймера (`rememberSelectionLocked.func1`, `session.go:104` → `newAppBase.func1`, `app.go:284`).
- Previous write: `TestMarkdownDetailsResizeRerendersAndPreservesScroll` (`internal/tui/markdown_test.go:165`: `app.Session.DependencyProportion = 2`).

В изолированном запуске `go test -race ./internal/tui -run TestMarkdownDetailsResizeRerendersAndPreservesScroll -count=10` гонка не воспроизводится — проявляется, когда таймер сохранения (`sessionSaveDelay = 350ms`, `time.AfterFunc`) срабатывает в разрыве между незащищённой записью и синхронизацией event loop.

## Причина (проверено по коду)

Доступ к полям `App.Session` синхронизируется непоследовательно:
- Читатель `flushSession` копирует `session := a.Session` под `a.sessionMu` (`session.go:112-118`).
- Записи тех же полей выполняются БЕЗ `sessionMu` (и вне event loop в случае таймера):
  - `internal/tui/navigation.go:121`: `a.Session.TreeProportion = proportion` (и соседние пропорции);
  - `internal/tui/tree_cache.go:125`: `a.Session.Selected = ""`;
  - тесты пишут напрямую `app.Session.*` (`markdown_test.go:165`, `presentation_test.go:212,246,247`, `app_test.go:53`).
Структура `state.Session` копируется целиком при чтении, поэтому гоняется с любым конкурентным писателем поля.

## Что сделать

- Ввести методы-мутаторы настроек/сессии `App` (например `updateSession(func(*state.Session))` и потокобезопасный сеттер пропорций) под `sessionMu` + `rememberSelectionLocked()`, и использовать их во всех точках записи `a.Session` (UI и тесты — не обращаться к полю напрямую вне защиты).
- Проверить также `App.Session` чтения (`app.go` и т.д.) на чтение без лока.
- Регрессионная проверка: `go test -race` для теста с намеренной конкурентной записью пропорций и `Select` (вызывающего `rememberSelection`/`flushSession`) — без `DATA RACE` даже при загруженном CPU.

## Влияние

Потенциальная потеря обновлений session state (перепутанные `Selected`/пропорции между параллельными записью и флешем) и нестабильные падения `go test -race` под нагрузкой. Не связано с изоляцией групп/конфига UX-сессий (выявлено при валидации BUG-01MB0C599W5YERD9AZQXWB85X9).
