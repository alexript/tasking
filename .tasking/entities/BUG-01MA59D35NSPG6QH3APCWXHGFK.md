---
schema: 1
id: BUG-01MA59D35NSPG6QH3APCWXHGFK
kind: bug
title: 'Windows: DiscoverWorktree не открывает проект через junction'
priority: 0
parent: TSK-01MA4T9XZ1HH4H0XJY62V9B4KE
created_at: 2026-12-18T19:17:31.9576076Z
updated_at: 2026-12-18T20:20:37.303261065Z
completed_at: null
deleted_at: null
---

## Наблюдаемое поведение
Проект был доступен как `C:\Workspace\tasking`, а `git rev-parse --show-toplevel` возвращал канонический путь `D:\Workspace\tasking`. Текущий `tasking.exe --root . doctor` сообщал `valid: true`, но запуск MCP с автоматическими Git-коммитами завершался на `initialize` с EOF. В stderr было: `tasking: discover Git worktree: The system cannot find the path specified.` Запуск того же MCP с `--git-auto-commit=false` работал и позволял выполнять операции.

## Ожидаемое поведение
`DiscoverWorktree` должен прозрачно работать, когда переданный project root является Windows junction или symlink и отличается от канонического Git worktree root. Автоматические коммиты и MCP должны запускаться без ручного выбора между исходным и resolved-путём.

## Область исследования и исправление
Воспроизвести ошибку на уровне `internal/gitcommit.DiscoverWorktree` и определить конкретный вызов, возвращающий `ERROR_PATH_NOT_FOUND`. Проверить согласованность `cleanProjectRoot`, `canonicalDirectory`, `openRepository`, `worktree.Filesystem.Root()` и `pathWithin` при преобразовании junction-пути. Ошибки этапов должны содержать операцию и фактический путь.

Добавить Windows regression-тест с junction к временному репозиторию: discovery, `ResolveResourcePath` и реальный автоматический коммит через исходный путь. Проверить отсутствие регрессий для обычных каталогов, `.git`-файла и linked worktree.

## Knowhow: запуск Windows-тестов из Linux через Wine без root
1. Распаковать пакеты во временный root, не устанавливая их в систему:
   ```bash
   mkdir -p /tmp/tasking-wine/packages /tmp/tasking-wine/root
   cd /tmp/tasking-wine/packages
   apt-get download wine64 libwine wine wine64-preloader libz-mingw-w64
   for package in ./*.deb; do dpkg-deb -x "$package" /tmp/tasking-wine/root; done
   ```
2. В извлечённом `/tmp/tasking-wine/root/usr/lib/wine/wineserver` заменить hardcoded `/usr/lib/wine/wineserver32` и `/usr/lib/wine/wineserver64` на пути внутри `/tmp/tasking-wine/root`.
3. Debian помещает `zlib1.dll` отдельно; для инициализации Wine добавить symlink:
   ```bash
   ln -sf /tmp/tasking-wine/root/usr/x86_64-w64-mingw32ucrt/lib/zlib1.dll \
     /tmp/tasking-wine/root/usr/lib/x86_64-linux-gnu/wine/x86_64-windows/zlib1.dll
   ```
4. Собрать Windows test binary:
   ```bash
   GOOS=windows GOARCH=amd64 go test -c -o /tmp/tasking-wine/gitcommit.test.exe ./internal/gitcommit
   ```
5. Запускать через `bubblewrap`, накладывая временный root поверх `/usr`, чтобы Wine нашёл скомпилированные пути `/usr/share/wine`, `/usr/lib/wine` и DLL:
   ```bash
   bwrap --dev-bind / / \
     --overlay-src /usr --overlay-src /tmp/tasking-wine/root/usr --ro-overlay /usr \
     --setenv PATH /usr/lib/wine:/usr/local/bin:/usr/bin:/bin \
     --setenv LD_LIBRARY_PATH /tmp/tasking-wine/root/usr/lib/x86_64-linux-gnu \
     --setenv WINEPREFIX /tmp/tasking-wine/prefix \
     --setenv WINEARCH win64 \
     --setenv WINEDLLPATH /usr/lib/x86_64-linux-gnu/wine \
     --setenv WINEDEBUG -all \
     /usr/bin/wine-stable /tmp/tasking-wine/gitcommit.test.exe \
       -test.run '^TestDiscoverWorktreeWindowsJunction$' -test.v
   ```
   Если overlay `/usr` запрещён окружением, те же пути можно переназначить через `proot`; он также распаковывается локально вместе с `libtalloc2`.

Так Wine успешно дошёл до выполнения `TestDiscoverWorktreeWindowsJunction`. Текущее ограничение проверки: `cmd /c mklink /J` завершается `0xc0000135` из-за неполного Wine runtime/syswow64, поэтому настоящий junction в Wine ещё не создан. Это не считать успешным Windows end-to-end результатом до отдельного прохода теста.
