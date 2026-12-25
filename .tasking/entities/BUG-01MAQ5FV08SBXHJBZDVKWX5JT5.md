---
schema: 1
id: BUG-01MAQ5FV08SBXHJBZDVKWX5JT5
kind: bug
title: 'UX replay недетерминирован: порядок опций dropdown родителя зависит от случайных ULID fixture'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в internal/tui/forms.go updateParents: опции dropdown родителя сортируются по (kind, title, priority, ID) вместо сортировки по ULID — порядок стабилен для одного и того же набора сущностей фикстуры, клавиатурная навигация по replay выбирает ту же опцию. Тест TestParentDropdownOrderDeterministicByContent проверяет контентную упорядоченность. Проверки: пакет internal/tui, go vet, go build . зелёные. Старая сортировка по ID также использовалась как дефолтный порядок — теперь дефолтный порядок контентный, что меняет нумерацию опций в существующих отчётах; baseline move-entity обновить повторным прогоном scenario (отдельно, см. также BUG-01MAQ7X3BYNF1BG6XM62GHVXFD о локали).'
created_at: 2026-12-25T17:55:27.368869063Z
updated_at: 2026-12-25T18:44:43.064090364Z
completed_at: 2026-12-25T18:44:43.064090364Z
reopened_at: null
deleted_at: null
---

## Что происходило

При обновлении baseline сценария move-entity (BUG-01MAPR2R8AVWT2MT774VDGVWMK) прогнал tasking_ux_replay несколько раз и на двух разных сборках кода (старый бинарник MCP-сервера 18:18 и текущий код с фиксом).

## Точное наблюдение

Список опций dropdown родителя в entity-form строится в updateParents (internal/tui/forms.go) и сортируется по ID сущностей (sort.Slice по domain.ID). При UX-реплее fixture-entities создаются заново и получают случайные ULID, поэтому порядок опций в списке каждый прогон новый. Записанный в отчёте сценарий навигация по dropdown клавиатурой (Down/Enter) привязывается к позициям опций: при другом порядке те же нажатия выбирают другую опцию.

Эмпирика за сегодня (2026-12-25), сценарий move-entity, replay отчёта RPT-01MAPQ0V58RCARF74BXQH7PGY7:
- старый бинарник: не достигнуты 5 критериев (bug_id_preserved, subtask_id_preserved, move_bug_form, move_subtask_form, target_task_option);
- новый код, прогон 1: не достигнуты 3 критерия (move_bug_form, move_subtask_form, target_task_option);
- новый код, прогон 2: все критерии совпали с baseline.

Набор «падающих» критериев меняется от прогона к прогону при неизменном коде.

## Влияние

tasking_ux_compare по move-entity даёт ложные диффы: невозможно отличить реальную регрессию от случайного порядка ULID. Актуализация baseline превращается в лотерею — зависит от того, какой порядок ID выпал в конкретном прогоне.

## Предложение

Сделать порядок опций dropdown детерминированным относительно содержимого фикстуры (например, сортировка по kind/title/priority, стабильная для одного и того же набора сущностей) либо записывать в action-log выбор опции по значению, а не по навигации.
