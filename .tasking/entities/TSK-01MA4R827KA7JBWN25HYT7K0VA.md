---
schema: 1
id: TSK-01MA4R827KA7JBWN25HYT7K0VA
kind: task
title: Атомарное сохранение и внешние конфликты
priority: 100
parent: STO-01MA4R6G2EVGV3K9Y2826JFBZ3
result: |-
    Реализовано атомарное сохранение UX-ресурсов и безопасная обработка внешних конфликтов (коммит c256e84).

    Сохранение: WriteUXResources проходит через project lock, reloadForWrite и предпроверку версий всего батча; запись атомарная (temp+rename), порядок детерминированный. Батч, где изменился хотя бы один файл, включает все записанные файлы в ChangeSet — это сохраняет восстановление после неудачного Git-коммита (TestUXBaselineRetryCommitsPreviouslyWrittenArtifact); минимальность diff обеспечивает детерминированная сериализация, no-op батч не создаёт коммита.

    Конфликты: storage.ErrVersionConflict дополнен типом storage.ResourceConflict (Path, Expected, External, Content) и агрегатом storage.ResourceConflicts со всеми конфликтами батча; errors.Is/As сохранены для MCP-маппинга version_conflict. Конфликт содержит внешнее содержимое — источник для diff «локальный ввод vs файл на диске». Service нормализует Path конфликтов обратно в slash-пути ресурсов.

    Действия редактора: service.ReadUXResource возвращает версионированный снапшот (повторное чтение), service.ForceWriteUXResources выполняет осознанную перезапись после явного принятия конфликта (без expected_version), no-op force-запись не коммитится.

    Watcher: storage.WatchProjectOptions с ResourceDirs — рекурсивное наблюдение .tasking/ux/personas, .tasking/ux/scenarios, .tasking/ux/baselines и .agents/skills/ux-researcher; события storage.WatchEvent.Resource (slash-путь, Version, Removed) с debouncing и созданием подкаталогов. Service.ApplyExternal игнорирует ресурсные события; TUI маршрутизирует их в handleExternalResource — сущности, индекс и несохранённый ввод форм не затрагиваются (браузер ресурсов подключит задача TSK-01MA4R8201NT1B33C7R6RW6ZCZ, консьюмер — storage.IsResourceWatchEvent).

    Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., покрытие 83.0% (порог 60%), tasking_validate — без ошибок. Новые тесты: агрегированные конфликты батча, конфликт с внешним содержимым, ReadUXResource, ForceWriteUXResources, ресурсные события watcher (создание/обновление/удаление/вложенные каталоги), устойчивость TUI к ресурсным событиям.
created_at: 2026-12-18T14:17:41.363551736Z
updated_at: 2026-12-21T12:04:12.280759525Z
completed_at: 2026-12-21T12:04:12.280759525Z
reopened_at: null
deleted_at: null
---

Сохранять ресурсы детерминированно и атомарно с минимальными diff и защитой project lock. При внешнем изменении показывать конфликт версий, локальный и внешний diff и действия повторного чтения/осознанного сохранения без молчаливой перезаписи; watcher обновляет browser, но не уничтожает несохранённый ввод.
