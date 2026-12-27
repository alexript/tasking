---
schema: 1
id: SUB-01MAWGC4R2B955CAECNG8M1BRF
kind: subtask
title: Копирование отдельных определений между слоями
priority: 30
parent: TSK-01MAVE73Y54DN9S6J7X09032B0
depends_on:
    - SUB-01MAWGC4R2B955CAECNE02VM3G
result: 'Добавлен Service.CopyLogicDefinition для base→personal, base→project и personal→project. Метод выбирает активную форму по origin, извлекает её через DefinitionContent, отклоняет существующее имя в целевом слое и атомарно дописывает форму в одноимённый файл с сохранением остального содержимого и version check. Тесты покрывают все направления, точное содержимое, сохранение комментария, дубликат и invalid direction/missing definition. Коммит 7c2313a (`feat(service): copy definitions between layers`). Полные test/race/vet/build прошли; покрытие 84.5%. Отдельно зарегистрирован flaky UX timeout BUG-01MAWYEDRTN40X5QNE3R49HWGS, повторный полный прогон успешен.'
created_at: 2026-12-27T19:41:52.770704818Z
updated_at: 2026-12-27T23:49:25.884079688Z
completed_at: 2026-12-27T23:49:25.884079688Z
reopened_at: null
deleted_at: null
---

Реализовать копирование выбранного определения в верхний слой через общий application service, сохраняя остальное содержимое целевого файла и проверяя конфликты. Добавить тесты.

<!-- tasking-decompose:fingerprint=a4a50e86ea28bd04c79eedb7eb5ba1b7c406a8ec3c3a62b3ac71336eb2e1da55:index=1 -->
