---
schema: 1
id: SUB-01MAX6M8DYRYAG4QPDATV8A33K
kind: subtask
title: Документировать безопасность и ошибки лимитов Lisp
priority: 30
parent: TSK-01MAVE2S3Z1NGZYBM762908MWM
depends_on:
    - SUB-01MAX6M8DYRYAG4QPDAQRGV4Q6
result: В docs/business-logic.md добавлены границы возможностей песочницы, запрет внешних/недетерминированных примитивов и include, пояснение gensym, таблица Kind и точных сообщений LimitError, поведение tainted engine и перезагрузка. План DOC-01MAC8TJ9VF5KXW9BJE899823Z обновлён через реальный tasking_document_update; его ChangeSet зафиксирован автокоммитом 25c56d0. Пользовательская глава проверена и зафиксирована коммитом 81d3ab0; git diff --check и git status чистые.
created_at: 2026-12-28T02:10:47.358268633Z
updated_at: 2026-12-28T02:26:16.580571423Z
completed_at: 2026-12-28T02:26:16.580571423Z
reopened_at: null
deleted_at: null
---

Обновить пользовательскую документацию и план проекта через Tasking по фактическому API хоста, доступным примитивам, ограничениям и контракту ошибок лимитов.

<!-- tasking-decompose:fingerprint=368eea0e5c99f5dc837ebd7cfedce341ec3a5d60c3dbb2b1e19ff9473c8e9c6a:index=1 -->
