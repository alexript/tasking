---
schema: 1
id: TSK-01MA25V5PN6HR6WJ6ZYFRSF88K
kind: task
title: Определить модели UX-снимков, шагов, находок и отчётов
priority: 11
parent: STO-01MA25S2PN1CT4S1T3ND4A9132
created_at: 2026-12-17T14:17:35.701407436Z
updated_at: 2026-12-17T15:37:46.545490263Z
completed_at: 2026-12-17T15:37:46.545490263Z
deleted_at: null
---

Создать internal/ux/types.go с моделями Persona, Scenario, Fixture, SuccessCriteria, ControlSnapshot, UXSnapshot, Step, Finding и Report. Предусмотреть версии сценария, правил и отчёта, стабильные control_id, ожидание агента перед действием, доказательства и служебные события.

Пакет internal/ux не должен импортировать tview или tcell. Сериализация и порядок коллекций должны быть детерминированы.

## Критерии готовности
- Модели покрывают интерактивный цикл start/action/observe/finish.
- JSON round-trip сохраняет все поля и доказательства.
- Unit-тесты проверяют обязательные поля и детерминированную сериализацию.
