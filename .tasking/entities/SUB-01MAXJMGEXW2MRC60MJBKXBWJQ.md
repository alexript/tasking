---
schema: 1
id: SUB-01MAXJMGEXW2MRC60MJBKXBWJQ
kind: subtask
title: Ограничить размер загружаемого Lisp-файла
priority: 30
parent: TSK-01MAVE67ZTFPP6HK6GZYV6P18V
depends_on:
    - SUB-01MAXJMGEXW2MRC60MJA4BYR07
result: Введён logic.MaxSourceBytes = 1 MiB. readSourceFile использует LimitReader(max+1), поэтому превышение надёжно отклоняется даже при росте файла; readLayerDirectory возвращает LoadIssue с layer/file/limit и пропускает только oversized файл, остальные источники загружаются. ValidateSourceSize применяется в SaveLogicSource, copyLogicSource и CopyLogicDefinition перед записью. Тесты покрывают exact 1 MiB, max+1, продолжение Eval/List после oversized и неизменность файла при отказе сохранения. docs/business-logic.md обновлён. go test/race/vet/build прошли, покрытие 84,6%. Коммит bb38376.
created_at: 2026-12-28T05:40:38.493474238Z
updated_at: 2026-12-28T06:07:06.414414332Z
completed_at: 2026-12-28T06:07:06.414414332Z
reopened_at: null
deleted_at: null
---

Задать разумный лимит размера файла, согласованный с лимитами исполнения lisp; применять при загрузке/чтении источников с понятной диагностикой и unit/интеграционными тестами границы и превышения.

<!-- tasking-decompose:fingerprint=84d6d232d8ea3994254910f05e9600c18f2e9aea13063371e4d5cf166f667790:index=1 -->
