---
schema: 1
id: TSK-01MAHB0FWQHNYFAGRD5HSK3BYS
kind: task
title: Точность описаний при Markdown round-trip
priority: 50
parent: STO-01MA4V97EERJZDBM5C9K2D9069
result: 'Выполнено через дочерний баг BUG-01MAHB0WNZJJ4DJ0RM7K8WGTPG (коммит 35d44b6). Выбрана каноническая нормализация: обрезка завершающих \n при чтении + канонизация при записи (файл заканчивается ровно одним \n), плюс канонизация входов на уровне сервиса, чтобы no-op обновления с исходным значением (с \n и без) детектировались корректно. Сервисные тесты: internal/service/description_roundtrip_test.go (entity и regression plan: round-trip identity, no-op update с исходным и с хвостовым \n), storage round-trip: internal/storage/body_text_test.go. Полный набор проверок (test/-race/vet/build/coverage 83.5%) пройден.'
created_at: 2026-12-23T11:36:29.335694346Z
updated_at: 2026-12-23T12:23:51.420727356Z
completed_at: 2026-12-23T12:23:45.467795213Z
reopened_at: null
deleted_at: null
---

Нормализовать завершающий перевод строки описаний при Markdown round-trip: сегодня сервис возвращает description с добавленным "\n" (сущности и регрессионные планы), из-за чего no-op обновление с исходным значением детектируется как изменение (reflect.DeepEqual в Update/UpdateRegressionPlan), меняет digest и UpdatedAt и порождает лишние автокоммиты. Определить каноническую нормализацию (обрезать завершающий \n на чтении либо сравнивать нормализовано) и покрыть тестами сервисного слоя для entity и regression plan.
