---
schema: 1
id: TSK-01MAVE2TJ3JVA6FK6SG7S50S17
kind: task
title: Переход из диагностики к месту в исходнике
priority: 30
parent: STO-01MARJ6FX78J0433WQNB3PEFAW
depends_on:
    - TSK-01MAVE2T6FWB72XRP9WB8BHPRQ
result: 'Enter в диагностике открывает выбранную запись: строки сопоставлены с diagnostics после фильтра, layer разрешается, __main:N преобразуется в номер строки. Personal открывается в редакторе, builtin/project в read-only viewer через openLogicLocationMode; записи без файла игнорируются. Добавлены TUI-тесты двух слоёв, обновлены footer во всех 9 локалях, docs и logic.tape. Коммит 78cf912 (`feat(tui): open sources from logic diagnostics`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T09:42:35.843391406Z
updated_at: 2026-12-28T00:27:16.595524504Z
completed_at: 2026-12-28T00:27:16.595524504Z
reopened_at: null
deleted_at: null
---

Навигация из записи диагностики: переход к файлу и строке в просмотрщике исходников, для личного слоя — в редактор. Часть истории STO-01MARJ6FX78J0433WQNB3PEFAW.
