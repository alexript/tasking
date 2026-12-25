---
schema: 1
id: SUB-01MANBMA94BWW69G4TK0BGXMFV
kind: subtask
title: Проверить TUI browser и editor регрессий
priority: 790
parent: TSK-01MA4VD09JY3QTTWR6CNEJQZRN
depends_on:
    - SUB-01MANBMA94VJHHB83973SYYG0H
result: Добавлен SimulationScreen-тест mouse click по второй строке browser, обновления preview и открытия выбранного плана клавишей Enter. Создание и редактирование плана теперь дополнительно проходят через реальный mouse click по Save; существующие keyboard/case editor/conflict/resize проверки сохранены. Полный go test ./..., go vet ./... и go build . прошли. Коммит 27cc200.
created_at: 2026-12-25T01:04:16.6768983Z
updated_at: 2026-12-25T01:24:39.7852807Z
completed_at: 2026-12-25T01:24:39.7852807Z
reopened_at: null
deleted_at: null
---

Через tcell.SimulationScreen покрыть навигацию, создание и редактирование планов с клавиатуры и мышью.

<!-- tasking-decompose:fingerprint=72885527b08b4c2704918dd04c40a66cd2e732f59c6b7c9093b1cad9c4fe1fa1:index=1 -->
