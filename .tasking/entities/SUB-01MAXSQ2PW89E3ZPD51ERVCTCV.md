---
schema: 1
id: SUB-01MAXSQ2PW89E3ZPD51ERVCTCV
kind: subtask
title: Удаление файлов через application service
priority: 30
parent: TSK-01MAVE74AK0TZ1QD5043FKRC7G
result: 'Добавлены Service.DeleteLogicSource и storage.RemoveFileAtomic. Удаление разрешено только для personal/project, валидирует имя, возвращает понятную ошибку для отсутствующего источника, синхронизирует родительский каталог и обновляет diagnostics. Общий syncParentDirectory переиспользуется rename/remove. Тесты покрывают personal и project, фактическое удаление и недоступность через ReadLogicSource, invalid names, missing source, запрет base с сохранением встроенного файла и удаление записи о сломанном файле из диагностики. Коммит dbd4371 (`feat(service): delete logic sources from writable layers`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-28T07:44:22.748139524Z
updated_at: 2026-12-28T08:13:59.962698973Z
completed_at: 2026-12-28T08:13:59.962698973Z
reopened_at: null
deleted_at: null
---

Реализовать удаление только файлов personal/project через общий application service: запрет base, обработка отсутствующего файла, обновление диагностики и сервисные тесты.

<!-- tasking-decompose:fingerprint=77db13759717be7d8d4fa343e74c35a56b7bf5ce82bd9270c161a0f43abb3544:index=1 -->
