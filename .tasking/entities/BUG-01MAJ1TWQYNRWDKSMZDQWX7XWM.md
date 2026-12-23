---
schema: 1
id: BUG-01MAJ1TWQYNRWDKSMZDQWX7XWM
kind: bug
title: 'Windows: demo.tape завершается с ReadDirectoryChanges на /tmp'
priority: 20
parent: TSK-01MAHP5J6ZQZT1V2TA7EPGXQ3V
created_at: 2026-12-23T18:15:23.1349998Z
updated_at: 2026-12-23T18:15:23.1349998Z
completed_at: null
reopened_at: null
deleted_at: null
---

При перезаписи `docs/demo.gif` через `vhs docs/demo.tape` на native windows/arm64 (vhs 0.12.2, Git Bash/ttyd) TUI не открывается: кадры содержат `tasking: ReadDirectoryChanges: Incorrect function.` и дальнейшие команды вводятся в shell. Проверка также показала, что ожидаемая фикстура `/tmp/tasking-demo/.tasking/entities` недоступна из основного Git Bash процесса: VHS/ttyd и Windows binary используют иной контекст разрешения `/tmp`.

Влияние: vhs возвращает успешный код и создаёт формально валидный GIF длительностью 20.88s, но он содержит только сообщение об ошибке вместо интерфейса; исходный GIF пришлось восстановить из HEAD.

Воспроизведение: собрать `go build -o ~/bin/tasking .`, выполнить `vhs docs/demo.tape`, извлечь кадр `ffmpeg -i docs/demo.gif -vf fps=1 ...`.

Исправление сценария: использовать относительный корень `.tasking-demo` во всех командах подготовки и запуска, чтобы shell и Windows binary разрешали один путь из рабочего каталога VHS. После записи обязательно проверить кадры, наличие трёх entity Markdown и отсутствие текста ошибки.
