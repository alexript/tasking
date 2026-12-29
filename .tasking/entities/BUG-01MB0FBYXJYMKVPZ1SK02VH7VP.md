---
schema: 1
id: BUG-01MB0FBYXJYMKVPZ1SK02VH7VP
kind: bug
title: tasking_complete молча перезаписывает result, установленный ранее (потеря детального итога)
priority: 30
parent: TSK-01MA287TPKV6EGYMJTA8WYN69T
created_at: 2026-12-29T08:41:15.95438066Z
updated_at: 2026-12-29T08:41:15.95438066Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (агент, 2026-12-29)

Агент установил детальный result сущности-багу (несколько абзацев: реализация, зафиксированные решения, тесты, Learned) через tasking_update, затем вызвал tasking_complete с кратким result — краткий текст молча заменил детальный. Детальный текст был потерян и восстановлен только повторным tasking_update вручную.

## Причина (проверено по коду, 2026-12-29)

Service.CompleteWithResult (internal/service/service.go:437-456): при result != nil и *result != entity.Result поле Result перезаписывается безусловно. При этом MCP-инструмент tasking_complete требует непустой result для subtask/bug («Completing a subtask or bug requires a non-empty result»), поэтому агент ОБЯЗАН передать какой-то текст, и ранее установленный result затирается всегда. Типовой сценарий агента — писать подробный итог в tasking_update, а закрывать сущность tasking_complete — систематически уничтожает детальный итог.

## Требуемое поведение (направление, решить при выполнении)

- Если у сущности уже есть непустой result, а вызывающий передаёт новый — не терять прежний текст молча. Варианты: (а) при непустом существующем result не менять его (result в complete — только обязательное подтверждение для subtask/bug); (б) возвращать прежний текст в typed output (previous_result), чтобы агент мог решить; (в) явный флаг overwrite. Минимум — детальный текст не должен исчезать безвозвратно.
- Описания инструментов tasking_complete и tasking_update задокументировать взаимодействие result.
- README (MCP-раздел) обновить.

## Проверки

- Service: complete с result при уже установленном непустом result сохраняет прежний текст (или возвращает previous_result по выбранному варианту); complete с result пустой сущности устанавливает его; повторный complete не меняет.
- MCP protocol: реальный stdio-клиент — сценарий update+complete не теряет текст.
- TUI-путь не регрессирует (механизм тот же application service).
- Стандартные gofmt/go test/-race/vet/build/coverage.

## Влияние

Среднее-высокое для автоматизации: детальные итоги работ агентов систематически стираются из .tasking (в Git-историю не попадают), снижается ценность result как записи «что и почему сделано».

## Файлинг

Конвенция TSK-01MAGV5GR7WYW0V4PZQQHBPV4Q/TSK-01MAHF6512RE1XQGN73HR5HXWX: MCP-контейнер «Надёжность и документация» (STO-01MA4RJVAM2KD4FRC6PYYXWC3D) не имеет открытых задач, поэтому баг создан под открытой задачей TSK-01MA287TPKV6EGYMJTA8WYN69T, под которой возникло затруднение; при появлении отдельного контейнера по эргономике MCP-инструментов — перенести.
