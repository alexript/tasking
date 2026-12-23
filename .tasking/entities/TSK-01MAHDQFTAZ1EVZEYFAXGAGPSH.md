---
schema: 1
id: TSK-01MAHDQFTAZ1EVZEYFAXGAGPSH
kind: task
title: Стабилизировать бюджет таймаута теста UX-драйвера с resize
priority: 60
parent: STO-01MAHAYXKZZD7373F3C4KNXCDR
created_at: 2026-12-23T12:24:00.074606352Z
updated_at: 2026-12-23T13:25:47.569826192Z
completed_at: null
reopened_at: null
deleted_at: null
---

Воспроизведено 2026-12-23 при полном go test -race ./...: TestUXDriverDescriptionResizeKeepsControlsUsable (internal/tui/ux_driver_test.go) упал по таймауту (длительность теста 30.15s — исчерпан context.WithTimeout(30s), общий бюджет на ~10 performUXAction-шагов). При изолированном запуске с -race тест проходит (21s), при повторном полном прогоне пакета internal/tui с -race тоже (60s) — сбой только под параллельной нагрузкой всего набора. Причина: фиксированный 30-секундный бюджет гонки на весь сценарий не учитывает замедление -race под загрузкой (пакет tui замедляется в ~6 раз: 10s → 60-90s). Требуется: увеличить или адаптировать бюджет (например, per-action deadline или более щедрый общий таймаут для race-сборки) либо детерминировать шаги; зафиксировать стабилизацию повторным полным go test -race ./....

## Наблюдения повторного воспроизведения 2026-12-23, вторая сессия (~16:05)

- Второе независимое воспроизведение за тот же день при полном `go test -race ./...`: `--- FAIL: TestUXDriverDescriptionResizeKeepsControlsUsable (30.14s) ux_driver_test.go:155: Perform(ux.Action{Text:...}): context deadline exceeded`. Флак повторяется стабильно, не единичный случай.
- Бюджет исчерпан на 5-м шаге сценария: во втором Text-действии — ввод длинного многострочного описания `strings.Repeat("Markdown line\n", 20)` в `entity-form.description` сразу после Click по нему (ux_driver_test.go:153–155). Первые четыре шага (Down, Insert, Tab, ввод «Resizable description») успели в бюджет.
- Замеры этой сессии: internal/tui в полном наборе без race — 10.669s ok; в полном race-наборе — 67.503s (FAIL); изолированный `go test ./internal/tui -race -run TestUXDriverDescriptionResizeKeepsControlsUsable -count=1` — ok за 21.321s. Запас изолированного прохода до бюджета всего ~9s.
- Гонка шла первым этапом последовательного фонового прогона (non-race прогон уже завершился, coverage начинался после): деградация обусловлена самим -race и параллелизмом пакетов go test, а не параллельным coverage-прогоном.
- Соотношение совпадает с диагнозом: замедление ~6.3× (10.7s → 67.5s), при том что тест требует ~21s даже изолированно под -race, поэтому любой дополнительной просадки хватает для исчерпания 30s.
