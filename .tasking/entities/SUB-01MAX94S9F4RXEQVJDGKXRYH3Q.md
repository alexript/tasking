---
schema: 1
id: SUB-01MAX94S9F4RXEQVJDGKXRYH3Q
kind: subtask
title: Проверить перезагрузку через общий сервис на SimulationScreen
priority: 30
parent: TSK-01MAVE2W9AJVTH4552HJST679V
depends_on:
    - SUB-01MAX94S9F4RXEQVJDGHHMM9GK
result: reloadAndWait теперь отправляет реальную клавишу r активному front page, поэтому существующие SimulationScreen-тесты списка, viewer, редактора, внешних изменений и диагностики проходят через клавиатурный маршрут. TestLogicReloadAppliesThroughTheUpdateQueue дополнительно проверяет readinessRule=before до внешней правки и after после r, а также обязательное применение отчёта через UI update queue и статус logic reloaded. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,5% при минимуме 60%. Коммит cc8174d.
created_at: 2026-12-28T02:54:46.063762164Z
updated_at: 2026-12-28T03:12:34.587738114Z
completed_at: 2026-12-28T03:12:34.587738114Z
reopened_at: null
deleted_at: null
---

Проверить и при необходимости укрепить TUI-интеграцию: клавиша r вызывает общий service, обновляет видимый результат и диагностику через UI event queue; выполнить стандартные проверки и покрытие.

<!-- tasking-decompose:fingerprint=94b0064ddf3ecf6e2e04863bcad448c08be8b768b2d30b50646f05bc274ea014:index=1 -->
