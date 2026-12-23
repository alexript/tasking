---
schema: 1
id: BUG-01MAJ1TWQYNRWDKSMZDQWX7XWM
kind: bug
title: 'Windows: demo.tape завершается с ReadDirectoryChanges на /tmp'
priority: 20
parent: TSK-01MAHP5J6ZQZT1V2TA7EPGXQ3V
created_at: 2026-12-23T18:15:23.1349998Z
updated_at: 2026-12-23T18:30:41.4251272Z
completed_at: null
reopened_at: null
deleted_at: null
---

При перезаписи `docs/demo.gif` через `vhs docs/demo.tape` на native windows/arm64 (vhs 0.12.2, ttyd) первые две записи были негодными, хотя vhs завершался успешно.

Фактическая причина: VHS/ttyd запускает `bash` в WSL Debian (aarch64), но команда `tasking` разрешалась в Windows ARM64 executable из общего `C:\Users\alexr\bin`. В исходном сценарии с `/tmp/tasking-demo` Windows binary завершался с `tasking: ReadDirectoryChanges: Incorrect function.` Эксперимент с относительным `.tasking-demo` подтвердил смешение сред: Windows binary получил UNC `\\wsl.localhost\Debian\.tasking-demo` и сообщил, что путь не найден. Изменение путей в tape не требуется и было откачено.

Влияние: создавался формально валидный GIF, содержащий только shell и ошибки вместо TUI; исходный GIF дважды восстанавливался из HEAD перед следующей попыткой.

Решение: перед записью на этом Windows/WSL окружении выполнить `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o ~/bin/tasking .`, записать неизменённый `docs/demo.tape`, затем восстановить Windows binary командой `go build -o ~/bin/tasking .`. Linux ARM64 binary и WSL shell используют один `/tmp/tasking-demo`. Успешная запись: 22.76s, 2088553 bytes; кадры показывают основной TUI без корневой строки проекта, Search и Settings.
