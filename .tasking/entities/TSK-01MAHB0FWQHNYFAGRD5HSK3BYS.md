---
schema: 1
id: TSK-01MAHB0FWQHNYFAGRD5HSK3BYS
kind: task
title: Точность описаний при Markdown round-trip
priority: 50
parent: STO-01MA4V97EERJZDBM5C9K2D9069
created_at: 2026-12-23T11:36:29.335694346Z
updated_at: 2026-12-23T12:23:45.467795213Z
completed_at: 2026-12-23T12:23:45.467795213Z
reopened_at: null
deleted_at: null
---

Нормализовать завершающий перевод строки описаний при Markdown round-trip: сегодня сервис возвращает description с добавленным "\n" (сущности и регрессионные планы), из-за чего no-op обновление с исходным значением детектируется как изменение (reflect.DeepEqual в Update/UpdateRegressionPlan), меняет digest и UpdatedAt и порождает лишние автокоммиты. Определить каноническую нормализацию (обрезать завершающий \n на чтении либо сравнивать нормализовано) и покрыть тестами сервисного слоя для entity и regression plan.
