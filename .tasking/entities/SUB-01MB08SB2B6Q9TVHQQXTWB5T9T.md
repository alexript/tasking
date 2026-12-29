---
schema: 1
id: SUB-01MB08SB2B6Q9TVHQQXTWB5T9T
kind: subtask
title: Кэш Markdown-рендера, дерева и подсказок TUI
priority: 30
parent: TSK-01MAZZMPXN3XWVZF9K950MYBQT
depends_on:
    - SUB-01MB08SB2B6Q9TVHQQXNND59CN
created_at: 2026-12-29T06:46:14.347439301Z
updated_at: 2026-12-29T09:15:36.447566368Z
completed_at: null
reopened_at: null
deleted_at: null
---

Кэш renderMarkdown по ключу (содержимое+версия сущности, ширина панели, тема/профиль светлоты) с иннвалидацией при изменении сущности, resize, смене темы и переиспользованием glamour-рендерера/стилей вместо создания на каждый вызов. Кэш дерева/групп и ActionRegistry.Hints(): перестраивать только при изменении набора, порядка узлов или доступности действий.

<!-- tasking-decompose:fingerprint=2726cf403095c1166332bbb9c9a7d1cfd0c8c731ec6d3f116741a94fc5d79152:index=3 -->
