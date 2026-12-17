---
schema: 1
id: BUG-01MA0K80BN8WWFJGN09TYG7YFA
kind: bug
title: schema_version проектного конфига не гарантируется и не проверяется
priority: 30
parent: TSK-01MA0K1MZJB9JQR1V8G5PCG5NX
created_at: 2026-12-16T23:33:18.8370467Z
updated_at: 2026-12-17T09:56:19.681210703Z
completed_at: 2026-12-17T09:56:19.681210703Z
deleted_at: null
---

config.go:98-113 Save(ScopeProject) при отсутствии .tasking/config.yaml пишет merged-патч без schema_version; config.go:184-199 applyFileChecked не проверяет версию — конфиг с schema_version: 999 (или без неё) принимается молча. Контраст: init пишет версию (storage/init.go:28).
