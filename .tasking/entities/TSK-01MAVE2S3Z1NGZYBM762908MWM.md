---
schema: 1
id: TSK-01MAVE2S3Z1NGZYBM762908MWM
kind: task
title: Границы возможностей lisp и документирование контракта
priority: 40
parent: STO-01MARJ6FFNYNDGMANQS2RSTRZK
depends_on:
    - TSK-01MAVE2RPHPFJ8AQRBTFQGSBG5
created_at: 2026-12-27T09:42:34.367696079Z
updated_at: 2026-12-28T02:26:16.580607624Z
completed_at: 2026-12-28T02:26:16.580607624Z
reopened_at: null
deleted_at: null
---

Границы возможностей: lisp-код обращается только к зарегистрированным доменным примитивам хоста; произвольного доступа к файловой системе, сети и процессам нет; недетерминированные примитивы (время, случайность) не предоставляются или явно помечены. Контракт ошибок лимитов документирован вместе с API хоста (план проекта и docs). Часть истории STO-01MARJ6FFNYNDGMANQS2RSTRZK.
