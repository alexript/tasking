---
schema: 1
id: TSK-01MA4SS7F4VC4XV54JC2Q18C9V
kind: task
title: Сквозные тесты декомпозиции
priority: 800
parent: STO-01MA4RJVAM2KD4FRC6PYYXWC3D
created_at: 2026-12-18T14:44:32.35688942Z
updated_at: 2026-12-25T01:16:52.6045435Z
completed_at: 2026-12-25T01:16:52.6045435Z
reopened_at: 2026-12-25T01:10:50.8498125Z
deleted_at: null
---

Покрыть короткие/длинные Unicode-описания, списки и смешанные компоненты, отсутствие осмысленного плана, существующих детей, duplicate titles, dependency cycles, done/deleted/wrong kind и stale version. Через реальный stdio client выполнить find_complex → plan → dry run → редактирование плана → apply → verify tree/dependencies/ready/pick_work → повторный no-op и rollback; stdout остаётся только JSON-RPC.
