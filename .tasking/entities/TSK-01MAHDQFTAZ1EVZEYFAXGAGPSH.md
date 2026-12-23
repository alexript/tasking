---
schema: 1
id: TSK-01MAHDQFTAZ1EVZEYFAXGAGPSH
kind: task
title: Стабилизировать бюджет таймаута теста UX-драйвера с resize
priority: 60
parent: STO-01MAHAYXKZZD7373F3C4KNXCDR
created_at: 2026-12-23T12:24:00.074606352Z
updated_at: 2026-12-23T12:24:00.074606352Z
completed_at: null
reopened_at: null
deleted_at: null
---

Воспроизведено 2026-12-23 при полном go test -race ./...: TestUXDriverDescriptionResizeKeepsControlsUsable (internal/tui/ux_driver_test.go) упал по таймауту (длительность теста 30.15s — исчерпан context.WithTimeout(30s), общий бюджет на ~10 performUXAction-шагов). При изолированном запуске с -race тест проходит (21s), при повторном полном прогоне пакета internal/tui с -race тоже (60s) — сбой только под параллельной нагрузкой всего набора. Причина: фиксированный 30-секундный бюджет гонки на весь сценарий не учитывает замедление -race под загрузкой (пакет tui замедляется в ~6 раз: 10s → 60-90s). Требуется: увеличить или адаптировать бюджет (например, per-action deadline или более щедрый общий таймаут для race-сборки) либо детерминировать шаги; зафиксировать стабилизацию повторным полным go test -race ./....
