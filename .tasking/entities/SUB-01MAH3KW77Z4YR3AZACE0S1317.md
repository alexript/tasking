---
schema: 1
id: SUB-01MAH3KW77Z4YR3AZACE0S1317
kind: subtask
title: TUI compare из baseline browser
priority: 500
parent: TSK-01MA4RB3PK4ZWZ2V0WGBJP88H0
depends_on:
    - SUB-01MAH3JNQWFZG3CBFMTBHPW183
created_at: 2026-12-23T09:27:15.943908967Z
updated_at: 2026-12-23T09:27:59.384752002Z
completed_at: null
reopened_at: null
deleted_at: null
---

Клавиша c в TUI-просмотре baseline открывает выбор current report из XDG runs с фильтром; live-превью сравнения: fixed/new/regressed/unchanged по fingerprint, дельты goal/steps/returns/deadlocks/rules и явные несовместимости версий без агрегированного score; результаты сравнения не перезаписывают baseline; Esc возвращает к baseline.
