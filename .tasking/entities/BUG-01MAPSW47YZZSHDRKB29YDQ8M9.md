---
schema: 1
id: BUG-01MAPSW47YZZSHDRKB29YDQ8M9
kind: bug
title: tasking_set_dependencies отклоняет expected_version, объявленный в схеме
priority: 10
parent: TSK-01MAP2A39PQQEM65FMX63YVWPZ
result: 'Коммит f87fcff. SetDependenciesInput получил optional поле expected_version (storage.Version), проводка через Service.SetDependenciesWithVersion — теперь схема discovery и серверная валидация согласованы, агент может оптимистичный CAS при установке зависимостей. Description инструмента дополнен семантикой version_conflict. Тест TestSetDependenciesExpectedVersion: поле объявлено в discovery-схеме и остаётся optional (required только id+dependencies); stale digest отклоняется с version_conflict; актуальная версия принимается, зависимости устанавливаются. Проверки: gofmt, go vet ./..., go build ., go test ./... (полный прогон зелёный). Примечание: в текущем исходнике расхождение уже не воспроизводилось (поля не было ни в схеме, ни в сервере) — исправление добавляет заявленную в баге функциональность вместо удаления поля из схемы.'
created_at: 2026-12-25T14:32:27.134909654Z
updated_at: 2026-12-25T18:19:24.46302697Z
completed_at: 2026-12-25T18:19:24.46302697Z
reopened_at: null
deleted_at: null
---

## Что происходило
При создании stories под эпиком EPI-01MAPSEN2VFCSPNHXGYFFZCSZR попытался установить зависимости между stories через tasking_set_dependencies, передав optional поле expected_version (digest из ответа tasking_create). Все четыре вызова отклонены.

## Точная ошибка
validating "arguments": validating root: unexpected additional properties ["expected_version"]

## Ожидаемое поведение
Заявленная схема инструмента tasking_set_dependencies объявляет expected_version (объект {digest, exists}, optional) среди свойств ввода, но серверная валидация аргументов отклоняет его как unexpected property — расхождение между опубликованной jsonschema и реальной серверной схемой. Либо поле должно приниматься и проверяться, либо его не должно быть в схеме discovery.

## Влияние
Агент не может выполнить оптимистичный CAS при установке зависимостей; приходится повторять вызов без поля, теряя время и получая вводящие в заблуждение данные о схеме. Примечание: отказ «story не может иметь зависимости» (invalid_dependency) — известное доменное правило, уже учтённое в таблице этой задачи; здесь регистрируется только расхождение схемы и сервера по expected_version.
