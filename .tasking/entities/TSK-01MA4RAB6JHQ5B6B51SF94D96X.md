---
schema: 1
id: TSK-01MA4RAB6JHQ5B6B51SF94D96X
kind: task
title: Редактор success criteria
priority: 500
parent: STO-01MA4R6G8CF3NTA1KFR6D51WTA
result: 'Реализовано (коммит 9779938). Модель SuccessCriteria расширена необязательными наблюдаемыми ожиданиями к снимкам экрана: page (имя страницы), focus (фокусный control), cursor_visible, состояние приложения (state_selected, state_dirty, state_busy, state_min_entities) и строка статуса (status_level info|error, status_contains) — рядом с существующими control_id/expected (поиск подстроки в значении/метке control или в тексте страницы). EvaluateCriterionAt проверяет все заданные условия критерия (AND) на одном снимке; EvaluateCriteria применяет ту же проверку к финальному и, для не достигнутых критериев, к каждому transient-снимку шагов — понятные критерии для пустых и ошибочных состояний выражаются через text/state/status-условия. Validate отвергает пустые (тавтологичные) критерии: требуется хотя бы одно наблюдаемое ожидание («expectation is required: declare control_id, expected, page, focus, cursor_visible, state_* or status_*»), пробельные значения условий, неизвестный status_level и отрицательный state_min_entities; сравнение совместимости (CompareScenarios/CompareCriteria) учитывает все новые поля. TUI: Ctrl+K из формы сценария открывает структурированный упорядоченный редактор критериев (список со сводкой условий, формы id/description/control_id/expected/page/focus, три-стейт дропдауны cursor/dirty/busy/status, min_entities, selected/status_contains), добавление, правка, дублирование (стабильные уникальные ID), удаление и переупорядочивание с клавиатуры и мыши; подсказка повторяет валидацию, помечает правки, требующие повышения версии, и обновляется при вводе версии. UpdateScenarioFields заменяет блок success_criteria только при изменении (остальные блоки байт-в-байт), сценарий-шаблон содержит валидный критерий-пример. 31 l10n-ключ criteria_* во всех 9 локалях через localetl (validate/missing чисты). Тесты: ux (матчеры, transient-снимки, наблюдаемость, отклонение тавтологий, глубокое копирование, сравнение, хирургическая замена блока, шаблон), tui (открытие, загрузка матчеров, add/update/save, сохранение без изменений, отклонение невалидных, delete/duplicate/reorder, создание из шаблона, рендер на 120×40 и 80×24). Проверки: gofmt, go test ./..., go test -race ./..., go vet, go build, покрытие 83.5%. PLAN-документ и README дополнены.'
created_at: 2026-12-18T14:18:56.082376574Z
updated_at: 2026-12-23T07:59:17.602412658Z
completed_at: 2026-12-23T07:59:17.602412658Z
reopened_at: null
deleted_at: null
---

Добавить упорядоченный редактор criteria с уникальным ID, description, optional control_id и expected. Поддержать проверки финального и transient snapshots, page/focus/cursor/state/controls/text, понятные критерии для пустых и ошибочных состояний; запретить критерии, которые всегда истинны или не имеют наблюдаемого expected.
