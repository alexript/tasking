---
schema: 1
id: TSK-01MA4Q7GNFBF79FPRK8M0HMWWP
kind: task
title: Сценарий раскладки и прокрутки дерева
priority: 610
parent: STO-01MA4Q5MJ7KSK88DR509FQZV55
result: "Добавлен `.tasking/ux/scenarios/tree-layout-scrolling.yaml` (version 1): 6 вложенных entities с длинными English/Русскими Unicode-названиями и зависимостью. Цель покрывает 120x40/80x24, Left/Right и позицию нижнего scrollbar, `[`/`]` для пропорций и их сохранение в session state, доступность выбранной строки, читабельность Details/Depends on/Blocks и отсутствие потери текста после resize. 11 criteria проверяют уникальные фрагменты длинных названий, Unicode \U0001F680, обе стороны зависимости, focus, видимость Details и сохранение entity count. Smoke `UXS-01MAMRKP05A333S482NCDS1MBF` на 80x24 успешно показал wrapped Details, scrollbar и все criteria; корректный finish сохранил `RPT-01MAMRKP05A333S482NCDS1MBF` без действий. Тесты ресурсов на обоих размерах и tasking_validate проходят. Код: commit 2a14768 Add tree layout UX scenario."
created_at: 2026-12-18T13:59:54.799102389Z
updated_at: 2026-12-24T19:32:49.741308Z
completed_at: 2026-12-24T19:32:49.741308Z
reopened_at: null
deleted_at: null
---

Добавить `tree-layout-scrolling`: длинные вложенные названия, Left/Right с позицией нижнего scrollbar, `[`/`]` для ширины панели и сохранение пропорций в session state. Проверить читабельность Details/Dependencies и доступность выбранной строки на 120×40 и 80×24.
