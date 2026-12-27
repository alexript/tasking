---
schema: 1
id: SUB-01MAVN8QMDYKJ5G8ANJPPSRN7G
kind: subtask
title: Сервисные операции записи личного слоя логики
priority: 10
parent: TSK-01MAVE0VDNVZ6F961Q8NNYK5S2
result: 'Write-API личного слоя реализован (коммит 87f9925). Код (internal/service/logic.go поверх storage.WriteFileAtomic — temp+rename+fsync по образцу internal/storage/atomic.go): SaveLogicSource(name, content, expected) — атомарная запись файла личного слоя (XDG tasking/logic, каталог создаётся), опциональный optimistic lock через expected *storage.Version (несовпадение → *storage.ResourceConflict / errors.Is ErrVersionConflict), возврат новой версии для следующего сохранения. CopyLogicSourceToPersonal(layer, name) — копия исходника из built-in (через embed BuiltinSources) или project (чтение из <root>/.tasking/logic) в личный слой как create-only (ожидается отсутствие файла: повторная копия → version conflict с объяснением, без затирания); источник personal отклонён с объяснением; встроенный слой доступен только на чтение — записи в него API не предоставляет, project-слой на этом этапе тоже только чтение. Валидация имён: только простые *.lisp имена (без разделителей путей, base-имя совпадает) — иначе файл не подхватился бы загрузчиком слоёв или вырвался бы из каталога слоя. Перечитывание слоёв: движок в сервисе пока не живёт, экраны TUI перечитывают список через Service.LogicSources/Refresh — подключение перезагрузки движка отдельными задачами. Тесты logic_test.go: создание/перезапись/лок версий, отклонение имён (пустое, ../escape, nested/, не .lisp), копия built-in и project с побайтовой сверкой содержимого, конфликт повторной копии, отказ копии из personal и отсутствующего источника. Проверки: gofmt, go vet, go test ./internal/service ./internal/logic, go build . — пройдены. Разблокирована SUB-01MAVN992DBS3FR7N2MWB03RN4 (TUI-редактор личного слоя).'
created_at: 2026-12-27T11:48:09.485197197Z
updated_at: 2026-12-27T11:51:41.085976046Z
completed_at: 2026-12-27T11:51:41.085976046Z
reopened_at: null
deleted_at: null
---

Write-API общего application service для личного слоя логики: сохранение содержимого файла личного слоя (XDG config dir tasking/logic, атомарная запись temp+rename+fsync по образцу internal/storage/atomic.go), копирование файла из base/project слоя в личный слой как стартовая точка (отказ при конфликте имён с объяснением), явный отказ операций записи для base-слоя (только чтение). Проектный слой на этом этапе только чтение. После записи слои перечитываются (для будущей перезагрузки движка). Тесты: save/create/overwrite, конфликт копирования, отказ base, детерминированное содержимое файла. Часть задачи TSK-01MAVE0VDNVZ6F961Q8NNYK5S2.
