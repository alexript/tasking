---
schema: 1
id: SUB-01MAHK8H93KRY7P1GP4MW6W4GX
kind: subtask
title: Удаление и restore плана в TUI
priority: 530
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
depends_on:
    - SUB-01MAHK8H936RH17ZVBGZAGEQ6J
created_at: 2026-12-23T14:00:41.507827724Z
updated_at: 2026-12-23T14:00:41.507827724Z
completed_at: null
reopened_at: null
deleted_at: null
---

Клавиша Delete с подтверждением в браузере и viewer удаляет план (DeleteRegressionPlan с ExpectedVersion); удалённый план делает run-экран и viewer read-only с понятным сообщением (запуск/редактирование отклоняются); restore возвращает редактирование и план снова виден в списке; завершение родителя не блокирует запуск; состояние entity readiness/completion не изменяется. Тесты SimulationScreen.

<!-- tasking-decompose:fingerprint=9e29d4e9cab0daeb7d3c4ebbe3e428a576e20778a9e2a85e372cb65f5b887982:index=1 -->
