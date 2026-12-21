---
schema: 1
id: TSK-01MA4R8RD91BAWW4XMB72XBEWV
kind: task
title: Связанные файлы UX-skill
priority: 200
parent: STO-01MA4R6G48V93BJT7CBS2VRNBM
result: 'Реализовано (коммит f5b9c46): связанные файлы UX-skill защищены и классифицированы. 1) Чтение/запись только внутри project root: новый storage.ResolveManagedResourcePath переиспользует lstat-проверку traversal/symlink-escape для ReadUXResource, ArchiveUXResource и RestoreUXResource (запись проверялась и раньше). 2) ListUXResources пропускает symlink-записи и возвращает Type text/binary для каждого ресурса. 3) UXResourceInput.Binary — явное обозначение бинарных: writeUXResources отклоняет бинарное содержимое без флага (ux.ResourceFileType: NUL-байт или невалидный UTF-8). 4) Предупреждения о секретах: ux.DetectSecrets (AWS, приватные ключи, GitHub/Slack/GitLab токены, JWT, API-ключи, credential-присваивания) выдаются как ResourceIssue с Severity warning — не блокируют сохранение; ResourceIssue.Blocking() отличает блокирующие проблемы. Пустой SKILL.md и бинарное содержимое блокируют. 5) TUI-редактор сохраняет при одних предупреждениях и показывает их в панели Issues со статусом «Saved with warnings» (новый ключ локали tui.resource_saved_warnings во всех 9 локалях, добавлен через localetl). 6) План-документ дополнен абзацем о поведении. Тесты: ux (файлы/диагностика), service (binary-флаг, symlink-escape чтение/листинг), tui (предупреждения не блокируют save). Проверки: gofmt/test/race/vet/build, покрытие 82.3%.'
created_at: 2026-12-18T14:18:04.073264173Z
updated_at: 2026-12-21T13:56:57.123470576Z
completed_at: 2026-12-21T13:56:57.123470576Z
reopened_at: null
deleted_at: null
---

Показывать и редактировать допустимые файлы внутри каталога skill с ограничением project root и запретом path traversal/symlink escape. Поддержать текстовые ресурсы и явное обозначение бинарных, предупреждать о секретах и не разрешать чтение/запись вне skill; добавление и архивирование файлов выполняется атомарно.
