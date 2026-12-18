---
schema: 1
id: TSK-01MA4T9Y39Y33XY22DMP95ARTG
kind: task
title: Документация и стандартные проверки Git-интеграции
priority: 0
parent: STO-01MA4T5DD5ZAPN7D1TF2X29DHP
result: 'PLAN.md дополнен точным ChangeSet/Git-алгоритмом: построение дерева от HEAD без использования index/worktree, переиспользование subtree, verifyChanges для путей/mode/canonical bytes, no-op при совпавшем tree, repository flock, повторный HEAD check и CAS без force-update. Журнал описан со статусами pending/conflict/committed, dedup по resource digest + message, актуальным HEAD при retry и отсутствием повторной resource mutation. README.md получил раздел Automatic Git commits: defaults, YAML author/committer/templates, приоритет подписей и fallback, built-in/custom subjects, список операций и typed fields, полный rendered message со structured body, ограничения 72 символов, исключения XDG/CLI/session/UX, no-op, nested/ignored paths и явное отсутствие push. Пройдены gofmt, git diff --check, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверка: total 83.9%; service 85.2%, storage 78.9%, config 86.0%, gitcommit 75.1%.'
created_at: 2026-12-18T14:53:39.817452358Z
updated_at: 2026-12-18T20:03:07.682138903Z
completed_at: 2026-12-18T20:03:07.682138903Z
deleted_at: null
---

Обновить PLAN.md ChangeSet, index-safe алгоритмом, pending journal и lock ordering; README.md — `git.auto_commit`, defaults и пользовательскими шаблонами с примерами YAML/сообщений, author config, исключениями и отсутствием push. Выполнить gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверку с приоритетом service/storage/config/Git adapter.
