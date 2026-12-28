---
schema: 1
id: SUB-01MAXSQ2PW89E3ZPD51EK58A69
kind: subtask
title: Переименование файлов через application service
priority: 20
parent: TSK-01MAVE74AK0TZ1QD5043FKRC7G
result: 'Добавлен Service.RenameLogicSource для personal/project: валидирует оба имени, отклоняет base, одинаковые имена и отсутствующий источник, возвращает версию нового файла и обновляет diagnostics. Добавлена storage.RenameFileAtomic с атомарным no-replace rename: Linux renameat2(RENAME_NOREPLACE), macOS renameatx_np(RENAME_EXCL), Windows MoveFile без замены; существующая цель возвращает ErrVersionConflict, каталог синхронизируется. Сервисные тесты покрывают оба слоя, сохранение содержимого, чтение старого/нового имени, конфликт без перезаписи, invalid names/base/missing/same-name и смену имени файла в диагностике. Storage-тесты дополнительно покрывают конкурентную гонку 8 писателей в одну цель: успешен ровно один, проигравшие источники сохраняются. Коммит 3e8da22 (`feat(service): rename logic sources atomically`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%. Кросс-сборки darwin/amd64 и windows/amd64 также прошли.'
created_at: 2026-12-28T07:44:22.748139524Z
updated_at: 2026-12-28T08:03:23.646633329Z
completed_at: 2026-12-28T08:03:23.646633329Z
reopened_at: null
deleted_at: null
---

Реализовать переименование файлов personal/project через общий application service: валидация имени, запрет base, отсутствие перезаписи цели, атомарность, обновление диагностики и сервисные тесты.

<!-- tasking-decompose:fingerprint=77db13759717be7d8d4fa343e74c35a56b7bf5ce82bd9270c161a0f43abb3544:index=0 -->
