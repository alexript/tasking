---
schema: 1
id: SUB-01MAWNRDQSZW363W4KJZZXBMAG
kind: subtask
title: Переход из справочника к активному определению
priority: 20
parent: TSK-01MAVE66B772DE6GE95QTDYWGK
result: 'Добавлен Service.LogicDefinitionByName для активного winning origin и общий LogicSourcesScreen.openLogicLocation. Enter в справочнике hook-точки открывает реальный активный layer/file/line в viewer/editor с видимым слоем; Enter на host-примитиве открывает первое детерминированное использование в исходниках. Обработаны отсутствующие определения/использования. Добавлены сервисный и TUI-тесты project override, primitive usage и существующего search flow; docs обновлена. Коммит 1bd55fe (`feat(tui): navigate from reference to logic sources`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T21:15:58.073348856Z
updated_at: 2026-12-27T21:25:31.186610187Z
completed_at: 2026-12-27T21:25:31.186610187Z
reopened_at: null
deleted_at: null
---

Добавить общее разрешение активного origin по имени с учётом слоёв и переход Enter из справочника примитивов/hook-точек к реальному источнику с видимым layer/file/line и тестами.

<!-- tasking-decompose:fingerprint=f3a91e0d8c6958e53475012296d2c1339eb6080d021dfac416a27832a413f0c7:index=0 -->
