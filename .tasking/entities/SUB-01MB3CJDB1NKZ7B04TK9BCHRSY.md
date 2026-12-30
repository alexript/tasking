---
schema: 1
id: SUB-01MB3CJDB1NKZ7B04TK9BCHRSY
kind: subtask
title: Диагностика контраста пользовательских тем при загрузке
priority: 50
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
depends_on:
    - SUB-01MB3CJDB1NKZ7B04TK4GC2E25
    - SUB-01MB3CJDB1NKZ7B04TK6C5EGEN
created_at: 2026-12-30T11:50:04.897945883Z
updated_at: 2026-12-30T11:50:04.897945883Z
completed_at: null
reopened_at: null
deleted_at: null
---

Реализовать решение из шага 1 для загрузки пользовательских тем в internal/theme/load.go: загрузка проверяет фактические текстовые пары по тому же порогу/правилам и выдаёт диагностику с именем пользовательской темы и конкретной проваленной парой цветов/контрастом. Покрыть unit-тестами валидную и проваленную пользовательские темы (все провалы имеют понятные имена/пары, валидная тема проходит без диагностики). Обновить решение в продуктовом плане (документ DOC-01MAC8TJ9VF5KXW9BJE899823Z через MCP document_update или раздел 11/конфигурацию — по структуре плана). Стандартные тесты/vet.

<!-- tasking-decompose:fingerprint=e7a9b6b2ddbf0df7645f00e6e70b90d638fb80284e52358d05468ea02c2588ca:index=3 -->
