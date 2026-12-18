---
schema: 1
id: TSK-01MA4T9Y39Y33XY22DMP95ARTG
kind: task
title: Документация и стандартные проверки Git-интеграции
priority: 0
parent: STO-01MA4T5DD5ZAPN7D1TF2X29DHP
created_at: 2026-12-18T14:53:39.817452358Z
updated_at: 2026-12-18T15:18:29.337032044Z
completed_at: null
deleted_at: null
---

Обновить PLAN.md ChangeSet, index-safe алгоритмом, pending journal и lock ordering; README.md — `git.auto_commit`, defaults и пользовательскими шаблонами с примерами YAML/сообщений, author config, исключениями и отсутствием push. Выполнить gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверку с приоритетом service/storage/config/Git adapter.
