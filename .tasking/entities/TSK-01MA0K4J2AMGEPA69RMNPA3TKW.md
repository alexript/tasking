---
schema: 1
id: TSK-01MA0K4J2AMGEPA69RMNPA3TKW
kind: task
title: Добавить usage и корректный --help
priority: 15
parent: STO-01MA0JS53GWEX2ZHKZ7FCWYAJM
created_at: 2026-12-16T23:31:25.8988462Z
updated_at: 2026-12-17T07:45:50.341202208Z
completed_at: 2026-12-17T07:45:50.341202208Z
deleted_at: null
---

tasking --help выводит «tasking: flag: help requested» с кодом 1: flag-набор пишется в io.Discard (main.go:37-42). Добавить usage: список команд, --root и конфигурационные флаги, код 0 на --help; обновить README.
