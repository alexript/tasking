---
schema: 1
id: TSK-01MA4RAB247MZF41NNNTPH0E4F
kind: task
title: Структурированный редактор fixture
priority: 500
parent: STO-01MA4R6G8CF3NTA1KFR6D51WTA
result: 'Добавлен структурированный редактор fixture в TUI (Ctrl+F из формы сценария): упорядоченный список сущностей всех kind с формами id/kind/title/parent/priority/state/description/depends_on, добавлением, правкой, дублированием, удалением и переупорядочиванием с клавиатуры и мыши. Иерархия, ссылки, циклы и duplicate ID проверяются тем же ux.Fixture.Validate, что и перед запуском, и показываются в подсказке редактора; правки, требующие повышения версии сценария, помечаются заранее. Сохранение идёт через service: UpdateScenarioFields точечно переписывает только блок fixture (критерии остаются байт-в-байт), неизменённый fixture сохраняется байт-в-байт. Добавлены ux-хелперы CopyFixture/FormatFixtureEntityLabel/CompareFixtures и 20 l10n-ключей во всех 9 локалях; README обновлён. gofmt/vet/build чистые, полный go test и -race проходят, покрытие 83.5%.'
created_at: 2026-12-18T14:18:55.940575403Z
updated_at: 2026-12-22T14:35:05.2390233Z
completed_at: 2026-12-22T14:35:05.2390233Z
reopened_at: null
deleted_at: null
---

Добавить формы сущностей всех kind с parent_id, priority, description/result, состояниями и зависимостями, а также связанных документов и поддерживаемых конфигураций/harness events. Проверять иерархию, ссылки, циклы и duplicate ID до запуска; fixture создаётся через service, без ручного YAML и без записи в исходный проект.
