---
schema: 1
id: TSK-01MA4R9CN2PKWF6FQX444DPZFN
kind: task
title: Валидация и smoke-запуск persona
priority: 500
parent: STO-01MA4R6G6V2RQD16TE73B8CH06
created_at: 2026-12-18T14:18:24.80274742Z
updated_at: 2026-12-18T15:21:17.478729675Z
completed_at: null
deleted_at: null
---

Проверять уникальность ID, положительную version, обязательные name/description/experience и хотя бы одну содержательную goal. Из TUI запускать изолированный `tasking_ux_start` с выбранной персоной и совместимым сценарием на 120×40/80×24, показывать ошибку загрузчика и завершать smoke через finish без изменения исходного проекта.
