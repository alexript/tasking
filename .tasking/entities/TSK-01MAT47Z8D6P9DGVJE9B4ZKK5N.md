---
schema: 1
id: TSK-01MAT47Z8D6P9DGVJE9B4ZKK5N
kind: task
title: Обновить сценарий ready-work-empty-refresh под субтаски в ReadyWork и перезаписать baseline
priority: 15
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
result: 'Выполнено. Сценарий .tasking/ux/scenarios/ready-work-empty-refresh.yaml переработан под новую семантику: goal и success criteria теперь проверяют, что ready-субтаск «Blocking subtask» изначально виден в списке, после внешнего завершения (storage_write с result) исчезает, а «Dependent task» становится ready; версия сценария поднята до 2, fixture оставлена на текущей версии 1. Baseline записан свежим прогоном свежесобранного бинарника (коммиты 4d52bfc «tasking: ux.save_baseline 2 resources»): 10 шагов, 0 проваленных критериев, goal achieved; временный драйвер удалён. Особенности прогона: материализованные fixture-ID генерируются (SUB-…), поэтому внешнее завершение выполнялось чтением файла сущности из изолированного хранилища и записью его через storage_write с заполненными completed_at/result; обновление открытого списка — через Esc и повторное ''r''. Проверки: go test ./... (включая TestProjectPersonasAndScenarios и UX-integrity), go vet ./..., go build . — зелёные. Коммиты сценария: 0c72208, fd8e606.'
created_at: 2026-12-26T21:31:24.301535628Z
updated_at: 2026-12-26T21:45:48.534266205Z
completed_at: 2026-12-26T21:45:48.534266205Z
reopened_at: null
deleted_at: null
---

## Контекст

BUG-01MAT2N6NBQYWF9FAPRCZS4786 изменил семантику ReadyWork: в список готовых работ теперь входят листовые subtask наряду с task/bug (query.ReadyWorkWithMode, kinds task+subtask+bug). Сценарий `.tasking/ux/scenarios/ready-work-empty-refresh.yaml` построен на старой семантике: его fixture содержит ready-субтаск «Blocking subtask», который раньше был неeligible, а цель сценария («ready subtask... all ineligible», критерий empty_initial) прямо проверяет старое исключение.

## Что сделать

1. Обновить текст goal сценария ready-work-empty-refresh под новую семантику (ready-субтаск теперь появляется в списке; начальное состояние не пустое) и при необходимости success criteria; поднять version сценария и fixture.
2. Убедиться, что MCP-сервер свежий (tasking_server_info не stale; при необходимости пересобрать и перезапустить).
3. Пройти сценарий свежим прогоном через tasking_ux_start/action/finish и перезаписать baseline через tasking_ux_save_baseline.

## Проверки

tasking_ux_replay нового baseline без ошибок несовместимости; tasking_ux_compare не даёт ложных расхождений.
