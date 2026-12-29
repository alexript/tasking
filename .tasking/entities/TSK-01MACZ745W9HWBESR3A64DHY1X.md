---
schema: 1
id: TSK-01MACZ745W9HWBESR3A64DHY1X
kind: task
title: Упростить диалог настройки ACP-клиентов по индустриальным образцам
priority: 10
parent: STO-01MAC8ZM7Q2WY1S7EC3V37NZ1K
result: 'Raw YAML в Settings заменён селектором Agents с name-sorted записями (имя, команда, Config.Source agents.<name>) и Add agent. Структурированный AgentEditorScreen содержит name, command, args (по строкам), cwd, env (KEY=VALUE), allow_read/write/terminal и Save/Duplicate/Delete/Cancel. Редактор изменяет backing YAML только до общего Apply session/Save; существующие конфигурации открываются без перезаписи. Валидация до сохранения переводит фокус на конкретное поле: пустые name/command, duplicate names, формат и дубликаты env; project scope использует config.ValidateProjectValues, принимает $NAME и отклоняет secret literals. Исправлены перенос allow_* и map[string]any для env. Тесты SimulationScreen и service проверяют добавление, сохранение, AgentsFromConfig, round-trip, ошибки, секреты, duplicate/delete и отсутствие открытия редактора при программном refresh. Добавлены mode.agent-editor и 16 строк через localetl во все 9 локалей, ru-RU переведён; validate: 377 ключей везде. README и руководство демо обновлены, demo.tape содержит путь к Add agent, demo.gif перезаписан и проверен по кадрам. UX control settings.agents теперь указывает на видимый selector. Пройдены gofmt, go test ./..., go vet ./..., go build ., UX-прогоны и coverage 82.9% при минимуме 60%. go test -race недоступен на windows/arm64.'
created_at: 2026-12-21T18:53:26.0761328Z
updated_at: 2026-12-29T07:25:12.218048217Z
completed_at: 2026-12-29T07:25:12.218048217Z
reopened_at: 2026-12-28T15:18:21.937649005Z
deleted_at: null
---

## Текущее поведение
Единственный способ настроить ACP-клиентов в TUI — свободное редактирование YAML в TextArea «Agents» диалога настроек (internal/tui/settings.go:133-135: `yaml.Marshal` текущего значения ключа `agents` обратно в текстовое поле). Структура агента — name, command, args, cwd, env, allow_read/allow_write/allow_terminal (internal/acpclient/config.go:10-19) — выразительная, но скрыта за сырым YAML: легко ошибиться в отступах, не видно состава полей, валидация только при Save, про права (allow_*) и env надо помнить.

## Что сделать
Заменить редактирование сырого YAML структурированным интерфейсом выбора и настройки ACP-клиента по образцу устоявшихся в индустрии диалогов конфигурации ACP/MCP-клиентов (Zed agent servers, VS Code MCP, Claude Code connectors):
- список сконфигурированных агентов с состоянием (имя, команда, источник слоя конфигурации), выбор агента для редактирования;
- форма агента с полями name, command, args (список), cwd, env (пары ключ-значение) и переключателями allow_read/allow_write/allow_terminal;
- действия добавить/удалить/дублировать агента и явная проверка перед Save.

## Требования
- Хранение не менять: тот же ключ `agents` в той же модели слоёв конфигурации (user/project через существующий Scope-дропдаун, internal/tui/settings.go:110); YAML остаётся совместимым со старыми конфигурациями и CLI/MCP.
- Валидация до Save с ошибкой у конкретного поля (по образу валидации форм ресурсов): непустые name/command, уникальные имена, корректный формат env, отсутствие дубликатов; запрет сохранения секретов в project scope — по правилу AGENTS.md о credentials в проектной конфигурации (предупреждение в user scope допустимо).
- Интерфейс согласован с выбором агента при запуске (`chooseAgent`, internal/tui/agent.go:72-95): одинаковое отображение имён и порядка (name-sorted).
- Локализация всех новых строк через localetl во все 9 локалей (localetl validate после изменений).
- Тесты: tcell.SimulationScreen — открыть настройки, добавить агента, заполнить поля, сохранить, убедиться что `AgentsFromConfig` видит агента; валидация отклоняет пустой command и дубликаты; round-trip с существующей YAML-конфигурацией без потерь.
- README: раздел о настройке ACP-агентов дополнить описанием диалога; UX-сценарии со Settings проверить, при изменении success criteria повысить версии, baselines не править; по правилу «Interface demo GIF» перезаписать `docs/demo.gif`, если вид настроек изменился.

## Критерий готовности
ACP-клиент настраивается через структурированный диалог без редактирования YAML, старые конфигурации читаются без потерь, валидация ловит ошибки у полей, секреты не попадают в project scope, тесты tcell.SimulationScreen и UX-прогоны проходят, стандартные проверки (gofmt, test, race, vet, build, coverage) зелёные, README и demo.gif обновлены.
