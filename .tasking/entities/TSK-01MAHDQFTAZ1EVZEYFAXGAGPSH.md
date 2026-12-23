---
schema: 1
id: TSK-01MAHDQFTAZ1EVZEYFAXGAGPSH
kind: task
title: Стабилизировать бюджет таймаута теста UX-драйвера с resize
priority: 60
parent: STO-01MAHAYXKZZD7373F3C4KNXCDR
result: 'Исправлено в коммите cd10e50 «tui: batch UX text injection and raise race-mode test budget». Двумя мерами: (1) injectText (internal/tui/ux_input.go) теперь батчит ввод — все символы инжектируются InjectKey без промежуточных sync-раундтрипов, один финальный syncWith; 280-символьный текст вместо ~280 синков делает один. Дополнительный эффект: Perform с отменённым контекстом больше не оставляет частичный ввод (введённая часть отменённых Text-действий ранее сохранялась в полях, фиксBUG-01MAHB3MS6SBTRTWY6XQ4BC7X). (2) uxScenarioTimeout() в internal/tui/ux_driver_test.go: 120s для race-сборки, 30s для обычной; определение race-сборки через константу uxRaceBuild с build-тегами (ux_race_test.go/ux_norace_test.go), т.к. runtime/race в Go 1.25 не имеет публичного API. Замеры после фикса: изолированный resize-тест под -race 9.8s (было 21.3s), пакет internal/tui под -race 41.6s PASS (было 60–90s с флаком). Стабилизация подтверждена двумя полными прогонами go test -race ./... подряд — оба чистые; полный non-race набор чист; go vet ./... и go build ./... чисты; покрытие 83.4% (порог 60%). Все 12 TestUXDriver* тестов зелёные без race (резюме: 0.02–0.84s каждый).'
created_at: 2026-12-23T12:24:00.074606352Z
updated_at: 2026-12-23T13:42:31.349078411Z
completed_at: 2026-12-23T13:42:31.349078411Z
reopened_at: 2026-12-23T13:42:23.921138545Z
deleted_at: null
---

Воспроизведено 2026-12-23 при полном go test -race ./...: TestUXDriverDescriptionResizeKeepsControlsUsable (internal/tui/ux_driver_test.go) упал по таймауту (длительность теста 30.15s — исчерпан context.WithTimeout(30s), общий бюджет на ~10 performUXAction-шагов). При изолированном запуске с -race тест проходит (21s), при повторном полном прогоне пакета internal/tui с -race тоже (60s) — сбой только под параллельной нагрузкой всего набора. Причина: фиксированный 30-секундный бюджет гонки на весь сценарий не учитывает замедление -race под загрузкой (пакет tui замедляется в ~6 раз: 10s → 60-90s). Требуется: увеличить или адаптировать бюджет (например, per-action deadline или более щедрый общий таймаут для race-сборки) либо детерминировать шаги; зафиксировать стабилизацию повторным полным go test -race ./....

## Наблюдения повторного воспроизведения 2026-12-23, вторая сессия (~16:05)

- Второе независимое воспроизведение за тот же день при полном `go test -race ./...`: `--- FAIL: TestUXDriverDescriptionResizeKeepsControlsUsable (30.14s) ux_driver_test.go:155: Perform(ux.Action{Text:...}): context deadline exceeded`. Флак повторяется стабильно, не единичный случай.
- Бюджет исчерпан на 5-м шаге сценария: во втором Text-действии — ввод длинного многострочного описания `strings.Repeat("Markdown line\n", 20)` в `entity-form.description` сразу после Click по нему (ux_driver_test.go:153–155). Первые четыре шага (Down, Insert, Tab, ввод «Resizable description») успели в бюджет.
- Замеры этой сессии: internal/tui в полном наборе без race — 10.669s ok; в полном race-наборе — 67.503s (FAIL); изолированный `go test ./internal/tui -race -run TestUXDriverDescriptionResizeKeepsControlsUsable -count=1` — ok за 21.321s. Запас изолированного прохода до бюджета всего ~9s.
- Гонка шла первым этапом последовательного фонового прогона (non-race прогон уже завершился, coverage начинался после): деградация обусловлена самим -race и параллелизмом пакетов go test, а не параллельным coverage-прогоном.
- Соотношение совпадает с диагнозом: замедление ~6.3× (10.7s → 67.5s), при том что тест требует ~21s даже изолированно под -race, поэтому любой дополнительной просадки хватает для исчерпания 30s.
