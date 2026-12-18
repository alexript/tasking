---
schema: 1
id: TSK-01MA4RBTDKPKT206YPPRWYSFD4
kind: task
title: Совместимость редакторов с активными UX-сеансами
priority: 400
parent: STO-01MA4R6GCCTT58YTKC3GW52T1G
created_at: 2026-12-18T14:19:44.435612728Z
updated_at: 2026-12-18T15:21:43.46026385Z
completed_at: null
deleted_at: null
---

Зафиксировать semantics версий: активный start/replay использует исходные persona/scenario/skill/baseline, новые сеансы получают сохранённую версию. Редакторы не вызывают действия в чужом активном сеансе; single-session conflict, timeout, finish и остановка сервера не оставляют блокировки и не повреждают открытые несохранённые формы.
