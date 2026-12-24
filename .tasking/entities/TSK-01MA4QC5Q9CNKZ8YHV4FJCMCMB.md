---
schema: 1
id: TSK-01MA4QC5Q9CNKZ8YHV4FJCMCMB
kind: task
title: Сценарий разрешений файлов и терминала
priority: 700
parent: STO-01MA4Q5N7Z7AXSJDA16RV0H83M
result: 'Добавлен `.tasking/ux/scenarios/agent-permissions.yaml` (version 1): отдельные permission-read/write/terminal с явными Allow/Deny, allow_* capabilities, permission-escape и symlink path validation, wait + Ctrl-X, Esc и запрет добавления секретов в config. 8 criteria проверяют modal, read/terminal allowed, write denied, outside-root rejection, cancellation, close и entity/config preservation. Fake использует production SecureHandler и реальный modal. Integration test покрывает Allow read/terminal, Deny write и escape; существующие acpclient security tests сохраняют symlink/terminal coverage. Пройдены gofmt, go test ./..., go vet ./..., go build, tasking_validate. Race недоступен на windows/arm64. Код: commit 1bb152e Add permission-aware ACP UX fixture.'
created_at: 2026-12-18T14:02:27.433824635Z
updated_at: 2026-12-24T22:27:48.9195033Z
completed_at: 2026-12-24T22:27:48.9195033Z
reopened_at: null
deleted_at: null
---

Добавить `agent-permissions`: тестовый агент запрашивает read/write/terminal по отдельности; Allow и Deny дают наблюдаемый результат только после явного решения. Проверить allow_* capabilities, отказ выхода за project root и symlink escape, отмену prompt с завершением операции и отсутствие сохранения секретов в project config.
