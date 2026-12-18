---
schema: 1
id: TSK-01MA4VB78QA4GRQKQ98ADTDDQ3
kind: task
title: MCP tasking_regression_run_record
priority: 400
parent: STO-01MA4V976QJJR6WB2RQRY8VDEZ
created_at: 2026-12-18T15:11:50.551072798Z
updated_at: 2026-12-18T15:20:30.984047194Z
completed_at: null
deleted_at: null
---

Добавить typed append-only tool с plan_id/expected_version, started/finished timestamps, per-case outcomes/notes и Markdown summary. Output содержит RRN-ID, plan digest, полные результаты и вычисленные counts/overall status; unknown/duplicate/missing cases и stale version дают структурированную ошибку без частичного run, stdout остаётся JSON-RPC.
