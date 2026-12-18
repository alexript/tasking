---
schema: 1
id: TSK-01MA4Q94XQ1RY9NM4A70F2XHP0
kind: task
title: Сценарий blocked → ready → done
priority: 620
parent: STO-01MA4Q5MSAED2VSSC8QDD33X6T
created_at: 2026-12-18T14:00:48.311632685Z
updated_at: 2026-12-18T15:22:38.569902317Z
completed_at: null
deleted_at: null
---

Добавить `dependency-readiness`: задача зависит от двух работ разных kind; пока они активны видны blocked и отказ завершения `entity_blocked`. После частичного завершения блокировка остаётся, после полного появляется ready, затем зависимая задача завершается и корректно переоткрывается.
