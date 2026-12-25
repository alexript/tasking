---
schema: 1
id: TSK-01MA4SA1S3YTDQSCWA1W1EFTAT
kind: task
title: Документация и проверки анализа приоритетов
priority: 900
parent: STO-01MA4S6KEBWFRBE8WNSBZB1SXX
created_at: 2026-12-18T14:36:15.011414354Z
updated_at: 2026-12-25T02:57:12.6629946Z
completed_at: 2026-12-25T02:57:12.6629946Z
reopened_at: null
deleted_at: null
---

Обновить PLAN.md алгоритмом, границами эвристик и транзакционным контрактом; README.md — двумя tools, JSON-примерами, defaults, dry run, score/reasons и правилом меньшего числового приоритета. Выполнить gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверку с приоритетом query/service/storage/protocol.
