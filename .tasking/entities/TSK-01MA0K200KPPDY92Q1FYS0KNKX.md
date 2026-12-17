---
schema: 1
id: TSK-01MA0K200KPPDY92Q1FYS0KNKX
kind: task
title: Строго разбирать default_priority из конфигурации
priority: 30
parent: STO-01MA0JRNJHZABAPDS3A8K3K0Z2
created_at: 2026-12-16T23:30:01.8756756Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

Config.Int (config.go:168-169) молча возвращает 0 при ошибке strconv.Atoi: некорректное default_priority.* в config.yaml превращается в приоритет 0 (наивысший) в форме создания (tui/forms.go:169). Пользователь не видит ошибку конфигурации. Строго парсить (ошибка → issue/лог + fallback 20), поддержать float корректно; тест на некорректные значения. Полное доказательство в дочернем баге.
