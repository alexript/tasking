---
schema: 1
id: SUB-01MAWGC4R2B955CAECNE02VM3G
kind: subtask
title: Копирование файлов между слоями через application service
priority: 20
parent: TSK-01MAVE73Y54DN9S6J7X09032B0
result: 'Добавлен Service.CopyLogicSource(source, target, name) для base→personal, base→project и personal→project. Метод проверяет направления и имена, читает исходный слой, атомарно создаёт целевой файл без перезаписи и обновляет диагностику. Существующий CopyLogicSourceToPersonal переведён на общий помощник с сохранением project→personal совместимости. Тесты покрывают три направления, точное содержимое, конфликты повторного копирования, недопустимые пары слоёв, отсутствующий источник и небезопасное имя. Коммит 64aa9cd (`feat(service): copy logic files between layers`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T19:41:52.770704818Z
updated_at: 2026-12-27T20:20:55.707919485Z
completed_at: 2026-12-27T20:20:55.707919485Z
reopened_at: null
deleted_at: null
---

Реализовать копирование файла base→personal, base→project и personal→project через общий application service, с проверками допустимых направлений, конфликтов и атомарной записью. Добавить сервисные тесты.

<!-- tasking-decompose:fingerprint=a4a50e86ea28bd04c79eedb7eb5ba1b7c406a8ec3c3a62b3ac71336eb2e1da55:index=0 -->
