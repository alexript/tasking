---
schema: 1
id: BUG-01MB4HZQJW3BDE1HMGJPF0D2DC
kind: bug
title: 'Гонка данных на App.Session: чтение под sessionMu в flushSession против незащищённых записей полей'
priority: 80
parent: TSK-01MB0V3HX253NQXB0NM7VRA72F
created_at: 2026-12-30T22:43:58.68462454Z
updated_at: 2026-12-30T22:43:58.68462454Z
completed_at: null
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
