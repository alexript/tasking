---
schema: 1
id: TSK-01MA25WZYJZFF1JMYM3MPM1VC0
kind: task
title: Реализовать первый набор детерминированных UX-правил
priority: 33
parent: STO-01MA25S2XRPBVY2PYFSM1GZZ4K
created_at: 2026-12-17T14:18:35.346565029Z
updated_at: 2026-12-17T19:58:56.424124232Z
completed_at: 2026-12-17T19:58:56.424124232Z
deleted_at: null
---

Добавить версионируемый rule engine в internal/ux и правила input_without_label, selector_without_affordance, focus_without_visual_change, interactive_control_unreachable для Tab-обхода, help_unavailable_at_narrow_width и destructive_action_without_clear_confirmation.

Каждое срабатывание должно содержать rule_id, rules_version, screen, control_id и ссылки на доказательства. Эвристические замечания агента хранить отдельно от детерминированных находок.

## Критерии готовности
- Dropdown без индикатора и отсутствие видимого фокуса обнаруживаются тестами.
- Смена темы не создаёт ложных срабатываний фокуса.
- Порядок находок и их fingerprints детерминированы.
- Каждое правило имеет положительные и отрицательные тесты.
