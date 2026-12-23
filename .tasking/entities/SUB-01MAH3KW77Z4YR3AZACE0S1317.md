---
schema: 1
id: SUB-01MAH3KW77Z4YR3AZACE0S1317
kind: subtask
title: TUI compare из baseline browser
priority: 500
parent: TSK-01MA4RB3PK4ZWZ2V0WGBJP88H0
depends_on:
    - SUB-01MAH3JNQWFZG3CBFMTBHPW183
result: 'В baseline viewer добавлена клавиша c и read-only compare browser: фильтр current XDG reports по report/persona/scenario, навигация filter/list, live preview через ux.CompareReports с history store.Load. Показываются fixed/new/regressed/unchanged по fingerprint (включая regressed из replay history), goal transition, дельты steps/returns/deadlocks/rule findings и явные incompatibilities; агрегированный score отсутствует. Никаких операций записи baseline нет, Esc возвращает к baseline. Общий фильтр отчётов переиспользован с baseline save; добавлены 6 ключей и обновлён footer во всех 9 локалях через localetl, README обновлён. Тест SimulationScreen покрывает фильтр, все группы, метрики, scenario incompatibility, отсутствие score, неизменность baseline digest/content и возврат. Пройдены localetl validate, go test ./..., go vet ./..., go build ., git diff --check, coverage 83.4% (min 60%). Race на хосте недоступен: windows/arm64 не поддерживает -race.'
created_at: 2026-12-23T09:27:15.943908967Z
updated_at: 2026-12-23T21:15:21.5739175Z
completed_at: 2026-12-23T21:15:21.5739175Z
reopened_at: null
deleted_at: null
---

Клавиша c в TUI-просмотре baseline открывает выбор current report из XDG runs с фильтром; live-превью сравнения: fixed/new/regressed/unchanged по fingerprint, дельты goal/steps/returns/deadlocks/rules и явные несовместимости версий без агрегированного score; результаты сравнения не перезаписывают baseline; Esc возвращает к baseline.
