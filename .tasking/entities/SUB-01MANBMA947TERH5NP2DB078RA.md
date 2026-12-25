---
schema: 1
id: SUB-01MANBMA947TERH5NP2DB078RA
kind: subtask
title: Проверить TUI runner и history регрессий
priority: 780
parent: TSK-01MA4VD09JY3QTTWR6CNEJQZRN
depends_on:
    - SUB-01MANBMA94BWW69G4TK0BGXMFV
result: Добавлен сквозной TUI→storage reload→stdio MCP→history тест. Runner записывает pass/blocked/skipped через клавиатуру; независимый MCP client подтверждает версию плана, digest, results и counts. History открывает run мышью, detail проверен на 120x40 и 80x24. Существующие runner/history/resize/append-only тесты дополняют сценарий. Полный go test ./..., go vet ./... и go build . прошли. Коммит 3ffe6f4.
created_at: 2026-12-25T01:04:16.6768983Z
updated_at: 2026-12-25T01:33:12.0269878Z
completed_at: 2026-12-25T01:33:12.0269878Z
reopened_at: null
deleted_at: null
---

Через tcell.SimulationScreen покрыть запуск, outcomes, историю, resize 120x40/80x24, reload и сравнение состояния с MCP.

<!-- tasking-decompose:fingerprint=72885527b08b4c2704918dd04c40a66cd2e732f59c6b7c9093b1cad9c4fe1fa1:index=2 -->
