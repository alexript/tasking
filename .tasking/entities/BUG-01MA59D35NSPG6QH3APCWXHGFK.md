---
schema: 1
id: BUG-01MA59D35NSPG6QH3APCWXHGFK
kind: bug
title: 'Windows: DiscoverWorktree не открывает проект через junction'
priority: 70
parent: TSK-01MA6Q19TVAFTS586HA7JHK151
result: 'Исправлено в коммите 4d7d281: evalSymlinks на Windows уточняет существующий путь через GetFinalPathNameByHandle даже при успешном filepath.EvalSymlinks, который не разрешал junction. На native windows/arm64 успешно выполнен обязательный тест go test ./internal/gitcommit -run ''^TestDiscoverWorktreeWindowsJunction$'' -v (PASS, 0.42s). Полный go test ./..., go vet ./... и go build . также прошли.'
created_at: 2026-12-18T19:17:31.9576076Z
updated_at: 2026-12-21T18:11:15.67001Z
completed_at: 2026-12-21T18:11:15.67001Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение
Проект был доступен как `C:\Workspace\tasking`, а `git rev-parse --show-toplevel` возвращал канонический путь `D:\Workspace\tasking`. Текущий `tasking.exe --root . doctor` сообщал `valid: true`, но запуск MCP с автоматическими Git-коммитами завершался на `initialize` с EOF. В stderr было: `tasking: discover Git worktree: The system cannot find the path specified.` Запуск того же MCP с `--git-auto-commit=false` работал и позволял выполнять операции.

## Ожидаемое поведение
`DiscoverWorktree` должен прозрачно работать, когда переданный project root является Windows junction или symlink и отличается от канонического Git worktree root. Автоматические коммиты и MCP должны запускаться без ручного выбора между исходным и resolved-путём.

## Область исследования и исправление
Причина: Windows `filepath.EvalSymlinks` возвращает `ERROR_PATH_NOT_FOUND` при junction (Go issue #82447). Проверены `cleanProjectRoot`, `canonicalDirectory`, `openRepository`, `worktree.Filesystem.Root()`, `resolveResource` и `pathWithin`. Добавлен Windows fallback через `CreateFile` + `GetFinalPathNameByHandle` для существующих путей; ошибки этапов содержат операцию и фактический путь. Есть общий alias regression и native Windows `mklink /J` тест: discovery, `ResolveResourcePath` для отсутствующего/существующего ресурса и реальный коммит через исходный путь.

## Knowhow: Windows-тесты из Linux через Wine без root
1. Распаковать runtime без системной установки:
   ```bash
   mkdir -p /tmp/tasking-wine/packages /tmp/tasking-wine/root
   cd /tmp/tasking-wine/packages
   apt-get download wine64 libwine wine wine64-preloader libz-mingw-w64
   for package in ./*.deb; do dpkg-deb -x "$package" /tmp/tasking-wine/root; done
   ```
2. В `/tmp/tasking-wine/root/usr/lib/wine/wineserver` заменить hardcoded `/usr/lib/wine/wineserver32` и `/usr/lib/wine/wineserver64` на пути внутри `/tmp/tasking-wine/root`.
3. Debian помещает `zlib1.dll` отдельно. Нужен symlink в DLL-каталог Wine:
   ```bash
   ln -sf /tmp/tasking-wine/root/usr/x86_64-w64-mingw32ucrt/lib/zlib1.dll \
     /tmp/tasking-wine/root/usr/lib/x86_64-linux-gnu/wine/x86_64-windows/zlib1.dll
   ```
   После первой инициализации prefix добавить тот же DLL в `system32`, иначе `cmd.exe` завершится `0xc0000135`:
   ```bash
   ln -sf /tmp/tasking-wine/root/usr/x86_64-w64-mingw32ucrt/lib/zlib1.dll \
     /tmp/tasking-wine/prefix/drive_c/windows/system32/zlib1.dll
   ```
4. Собрать test binary:
   ```bash
   GOOS=windows GOARCH=amd64 go test -c -o /tmp/tasking-wine/gitcommit.test.exe ./internal/gitcommit
   ```
5. Запуск через `bubblewrap` с overlay временного root поверх `/usr`:
   ```bash
   bwrap --dev-bind / / \
     --overlay-src /usr --overlay-src /tmp/tasking-wine/root/usr --ro-overlay /usr \
     --setenv PATH /usr/lib/wine:/usr/local/bin:/usr/bin:/bin \
     --setenv LD_LIBRARY_PATH /tmp/tasking-wine/root/usr/lib/x86_64-linux-gnu \
     --setenv WINEPREFIX /tmp/tasking-wine/prefix \
     --setenv WINEARCH win64 \
     --setenv WINEDLLPATH /usr/lib/x86_64-linux-gnu/wine \
     --setenv WINEDEBUG -all \
     /usr/bin/wine-stable /tmp/tasking-wine/gitcommit.test.exe -test.v
   ```
   Дополнительно ограничить тесты можно флагами `-test.run` и `-test.skip`. Если overlay недоступен, локально распакованные `proot` + `libtalloc2` позволяют переназначить те же пути.

## Фактически проверено и оставшаяся граница
Wine запускает Windows test binary и `cmd.exe`. Под Wine прошли `TestFinalPathExistingDirectory`, ordinary/no-git/bare, `.git`-файл, linked worktree и ignore policy. Linux alias test, полный Linux test/race/vet/build и Windows cross-compile/vet также проходят.

`mklink /J` в этом Wine завершается `Failed to open <link>`, а `os.Symlink` создаёт dangling link. Поэтому настоящий junction под Wine не создан и native Windows end-to-end не считается проверенным. Для закрытия бага обязателен успешный запуск `go test ./internal/gitcommit -run '^TestDiscoverWorktreeWindowsJunction$' -v` на native Windows.
