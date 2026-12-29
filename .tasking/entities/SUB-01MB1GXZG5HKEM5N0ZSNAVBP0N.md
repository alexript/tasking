---
schema: 1
id: SUB-01MB1GXZG5HKEM5N0ZSNAVBP0N
kind: subtask
title: Найти точку дивергенции regression-plan-newcomer
priority: 30
parent: TSK-01MAY10R78ZFBDFHZZJAK0TZSN
result: |-
    Точка дивергенции найдена бисектом: `776db74f81cd1be1cd2f0197a985a2a06071d9e4` (`tui: answer plan-form case shortcuts outside text fields`, 2026-12-26 18:33:26 +03:00). Родитель `c92a1a1` на идентичных входных действиях проходит все критерии, а `776db74` воспроизводит дефект.

    Механизм: `RegressionPlanForm.inputCapture` раньше обрабатывал `n` только при `focus == f.Cases`. Коммит добавил `caseKeysApply`, который разрешил case shortcuts на кнопках формы и других контролах вне текстового ввода. В старом маршруте `n` на шагах 11 и 18 было no-op, а теперь вызывает `addCase`; лишние `Untitled case · disabled` появляются уже к шагам 11 и 18. На шаге 20 в обоих вариантах создаётся предусмотренный сценарием невалидный кейс. Накопленные disabled-кейсы меняют выбор на run-экране: шаг 45 `b` попадает не в Login, далее маршрут не содержит ожидаемых `regression-run-confirm`, history и summary переходов.

    Доказательства bisect (изолированный XDG state, реальные stdio MCP-процессы из отдельного worktree):
    - `c92a1a1`: отчёт `RPT-01MB1J84TV9XEKGS1MTXTDEMSV`, 59 шагов, `goal_achieved=true`; маршрут содержит `regression-run-confirm` на 46, `regression-run-summary` на 50, `regression-run-history` на 54, `regression-run-detail` на 55 и возврат в regressions на 59.
    - `776db74`: отчёт `RPT-01MB1J6YCD0FVYYGA82G0RD54D`, 59 шагов, `goal_achieved=false`; лишние Untitled-кейсы с шагов 11/18, подтверждение run на 46 отсутствует, дальнейший маршрут дивергирует.

    Дополнительно выявлена более ранняя точка хрупкости текущего replay: baseline 2026-12-26 не содержит initial/before snapshots. На текущем HEAD исходный клик шага 1 `(30,7)` оставляет выбранным EPI вместо TSK (`RPT-01MB1GZV3C42A2KFNCAAP71SF9`), поэтому маршрут начинается в entity-form. Для парного бисекта c92a1a1/776db74 первая координата приведена к строке задачи `(30,5)` одинаково у обоих коммитов; остальные 58 действий неизменны. На текущем HEAD эквивалентная адаптация к `(30,6)` восстанавливает маршрут до regression-plan-form и исходные лишние кейсы (`RPT-01MB1J11732S74AX854BARY99B`). Следовательно, есть две независимые проблемы: потеря геометрии для перепривязки старого baseline и изменение семантики `n` в 776db74. Временные worktree, бинарники и диагностические скрипты удалены; рабочее дерево чистое.
created_at: 2026-12-29T18:27:49.3816227Z
updated_at: 2026-12-29T18:59:04.5924606Z
completed_at: 2026-12-29T18:59:04.5924606Z
reopened_at: null
deleted_at: null
---

Воспроизвести отказ на актуальном HEAD и выполнить бисект между baseline-прогоном 2026-12-26 и HEAD. Зафиксировать коммит и конкретный механизм появления пустых кейсов и выбора disabled-строки; приложить результаты replay и шаги первой дивергенции.

<!-- tasking-decompose:fingerprint=38c36ae6afd70b5edd65b8da12428444612eafe2656b389801c7675b562159c1:index=0 -->
