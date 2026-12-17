---
schema: 1
id: TSK-01MA25V5XBZC118JWPCS3394KG
kind: task
title: Передавать клавиши, текст, мышь и resize через SimulationScreen
priority: 22
parent: STO-01MA25S2TSQPY22YGY1P4GG525
created_at: 2026-12-17T14:17:35.915972245Z
updated_at: 2026-12-17T17:10:45.246682295Z
completed_at: 2026-12-17T17:10:45.246682295Z
deleted_at: null
---

Реализовать internal/tui/ux_driver.go и ux_input.go. Запускать полноценный Application.Run с SimulationScreen и поддерживать key, Unicode text, click по координатам/control_id и resize.

Все исследовательские действия должны проходить через InjectKey/InjectMouse и обычный input pipeline. После действия дожидаться обработки и отрисовки через синхронизацию UI-цикла, без фиксированных Sleep. Прямые SetText, save и SetFocus запрещены как шаги сценария.

## Критерии готовности
- Сценарий Insert → Tab → ввод → Save создаёт сущность только событиями.
- Мышь и resize работают через тот же драйвер.
- Тесты содержат реальную клавиатурную навигацию и не вызывают внутренние обработчики сохранения.
