---
schema: 1
id: BUG-01MA0K80JJ8Y57A12YDT5Y1AA6
kind: bug
title: Config.Int молча возвращает 0 для нечисловых значений
priority: 30
parent: TSK-01MA0K200KPPDY92Q1FYS0KNKX
created_at: 2026-12-16T23:33:19.0582468Z
updated_at: 2026-12-17T10:04:15.374030378Z
completed_at: 2026-12-17T10:04:15.374030378Z
deleted_at: null
---

config.go:168-169 case string: result, _ := strconv.Atoi(number); return result — «banana» или «20.5» дают 0; tui/forms.go:169 подставит приоритет 0 (наивысший) в форму создания. Негативные значения форма отклоняет при сохранении, но тихий 0 не виден пользователю.
