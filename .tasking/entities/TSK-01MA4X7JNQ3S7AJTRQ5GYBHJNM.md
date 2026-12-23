---
schema: 1
id: TSK-01MA4X7JNQ3S7AJTRQ5GYBHJNM
kind: task
title: Диалоги создания, переименования и удаления групп
priority: 500
parent: STO-01MA4X5B1Z3KR4X86A61ZRWC2R
result: 'Выполнено через три подзадачи. 620cdd8: G/R Create/Rename формы с keyboard/mouse, validation, Cancel и сохранением ввода. 474b991: Delete confirmation с числом эпиков, перемещение в Ungrouped, отдельный T deleted/Restore список и сохранение контекста ошибок. c1855e0: demo.tape и проверенный demo.gif со всеми диалогами. Help и README обновлены, строки добавлены в 9 локалей через localetl (635 ключей). Полный go test ./..., go vet ./..., go build . и git diff --check зелёные; race не поддерживается windows/arm64.'
created_at: 2026-12-18T15:44:48.311118018Z
updated_at: 2026-12-23T19:23:09.6973974Z
completed_at: 2026-12-23T19:22:42.5317916Z
reopened_at: null
deleted_at: null
---

Добавить доступные клавиатурой/мышью формы Create/Rename с проверкой пустого и дублирующего имени, Delete confirmation с числом затронутых эпиков и отдельный список deleted/Restore. После Delete эпики сразу видны в «Без группы»; Cancel не меняет state, ошибки сохраняют ввод, Help показывает новые bindings.
