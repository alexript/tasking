---
schema: 1
id: TSK-01MA4QC5Q9CNKZ8YHV4FJCMCMB
kind: task
title: Сценарий разрешений файлов и терминала
priority: 700
parent: STO-01MA4Q5N7Z7AXSJDA16RV0H83M
created_at: 2026-12-18T14:02:27.433824635Z
updated_at: 2026-12-18T15:23:09.869797793Z
completed_at: null
deleted_at: null
---

Добавить `agent-permissions`: тестовый агент запрашивает read/write/terminal по отдельности; Allow и Deny дают наблюдаемый результат только после явного решения. Проверить allow_* capabilities, отказ выхода за project root и symlink escape, отмену prompt с завершением операции и отсутствие сохранения секретов в project config.
