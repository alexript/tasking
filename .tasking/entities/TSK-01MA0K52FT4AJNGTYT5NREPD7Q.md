---
schema: 1
id: TSK-01MA0K52FT4AJNGTYT5NREPD7Q
kind: task
title: Поддержать shasum в release.sh для macOS
priority: 10
parent: STO-01MA0JS53GWEX2ZHKZ7FCWYAJM
created_at: 2026-12-16T23:31:42.714099Z
updated_at: 2026-12-17T07:22:42.458906221Z
completed_at: 2026-12-17T07:22:42.458906221Z
deleted_at: null
---

AGENTS Release builds: scripts/release.sh требует sha256sum (release.sh:21-24), отсутствующего в macOS по умолчанию (там shasum -a 256) — релиз на mac-хосте упрётся в блокирующую ошибку. Добавить fallback на shasum -a 256 или использовать go run для подсчёта контрольных сумм; тест скрипта (shellcheck достаточно).
