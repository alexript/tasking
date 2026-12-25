---
schema: 1
id: SUB-01MANJ45HVCSPGTS84DMWCTM2K
kind: subtask
title: Проверить product plan декомпозиции
priority: 900
parent: TSK-01MA4SS7HHM5164ZEYZCYRHEFB
result: 'Product plan актуализирован для task и childless subtask: sibling drafts, warnings, точный NUL-delimited SHA-256 fingerprint по source и drafts, одинаковый refinement, expected_version родителя/source и source_result. Атомарный apply дополнен отклонением batch до первой записи и завершением source/родителя в одной транзакции. Эвристики complexity уже полностью описаны в разделе прикладного сервиса. git diff --check прошёл. Коммит cb63155.'
created_at: 2026-12-25T02:57:47.5793952Z
updated_at: 2026-12-25T02:59:02.6058747Z
completed_at: 2026-12-25T02:59:02.6058747Z
reopened_at: null
deleted_at: null
---

Дополнить plan недостающими ограничениями planner, форматом fingerprint и атомарным apply с dedup/rollback.

<!-- tasking-decompose:fingerprint=1abba4e5039178cdc0750d22aef2570d51f8257df665a586eeb52a4ca394ac51:index=0 -->
