---
schema: 1
id: DOC-01MACMTC2EVX946GVP2N1EW914
title: Запись демо-GIF интерфейса с помощью vhs
entity_id: EPI-01MACG7766XYHZZRWSDTA7T9CH
created_at: 2026-12-21T15:51:42.414706922Z
updated_at: 2026-12-24T00:53:41.0698996Z
deleted_at: null
---

# Запись демо-GIF интерфейса с помощью vhs

README.md содержит анимированную демонстрацию интерфейса (`docs/demo.gif`), сгенерированную сценарием `docs/demo.tape` инструментом vhs. Документ описывает процесс записи, инструменты и проблемы, обнаруженные при записи на Windows/arm64.

## Инструменты

- `vhs` v0.12.2 (`~/go/bin/vhs`) — запись терминала по tape-сценарию.
- `ttyd` v1.7.7 (`~/bin/ttyd`, статический бинарник с GitHub releases tsl0922/ttyd, нужен `chmod +x`) — vhs 0.x записывает терминал через ttyd; без него запись завершается «ttyd is not installed». VHS v2 (используется vhs-action@v3) имеет встроенный эмулятор и ttyd не требует.
- `ffmpeg`/`ffprobe` — извлечение кадров и длительность.
- ImageMagick (`convert` или `magick`) — гистограмма цветов кадров, если установлен.
- Сборка бинарника перед записью: `go build -o ~/bin/tasking .`.

## Структура demo.tape

- `Output "docs/demo.gif"` — путь обязателен в кавычках.
- Настройки: `Set Shell bash`, `FontSize 20`, `Width 1400`, `Height 940`, `LineHeight 1.2`, `Padding 24`, `TypingSpeed 30ms`, `Set CursorBlink false`.
- Блок `Hide` … `Show`: подготовка проекта (удаление и `tasking init --root /tmp/tasking-demo`, запись `.tasking/config.yaml` с `theme: catppuccin-macchiato`, три Markdown-сущности фикстуры) не попадает в GIF. Команда `clear` перед `Show` убирает длинные команды подготовки с текущего экрана терминала.
- Запуск: `Type "tasking --root /tmp/tasking-demo --locale en-US" Enter`, затем `Sleep 3s`.
- Спец-клавиши — отдельные команды, по одной на строке: `Insert`, `Tab`, `Down`, `Escape`, `Enter`, символы кнопок через `Type "r"`, `Type "?"`, `Type "q"`.
- После каждого действия `Sleep` (500–2000 мс); одиночные нажатия клавиш в vhs не требуют явной паузы, но без Sleep между фазами анимация сливается.

## Подготовка сущностей

Демонстрация использует три заранее подготовленные Markdown-сущности: epic «Tasking», story «Projects» и task «Record the demo with a three-column entity tree». В блоке `Hide` команды `printf` создают файлы с неизменными ID и минимальным front matter непосредственно в `/tmp/tasking-demo/.tasking/entities`. Так GIF не зависит от потери клавиш в форме при записи через VHS.

Видимая часть показывает трёхколоночное дерево, переходы `n`/`u`, сворачивание и разворот через `Ctrl+Left`/`Ctrl+Right`, горизонтальные Details/Dependencies, Ready, Search, браузер UX-ресурсов `U`, форму персоны, Settings, ACP-агента и Help. Заключительный блок открывает regression browser через `g`, создаёт план, добавляет и дублирует cases, меняет порядок, открывает Markdown preview, сохраняет план, затем запускает регрессию и записывает итоговый summary через Ctrl+S. При записи интерактивных форм добавляйте паузы между всеми сменами фокуса и проверяйте созданные файлы или кадры после записи.

## Запись на Windows/arm64 через WSL

На Windows/arm64 штатный TUI в VHS/ttyd может завершаться с `ReadDirectoryChanges: Incorrect function` (BUG-01MAJDCJXPSEQ8QEWSBQDS6KGY). До исправления используйте временную копию tape и Linux/arm64-сборку в WSL; репозиторный `docs/demo.tape` остаётся переносимым:

1. Выполните `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o ~/bin/tasking-linux .`.
2. Скопируйте tape во временный каталог. В первый `Hide` до подготовки проекта добавьте вход в WSL: `MSYS_NO_PATHCONV=1 wsl.exe -d Debian -- bash --noprofile --norc`.
3. Внутри WSL создайте `/tmp/tasking-demo-bin/tasking` как symlink на `/mnt/c/Users/<user>/bin/tasking-linux` и добавьте `/tmp/tasking-demo-bin` в `PATH` без `$HOME`/`$PATH` (символ `$` ломает парсер старых vhs).
4. Запустите `vhs <временный>/demo.tape` из корня репозитория. Все команды `/tmp` и запуски `tasking` затем выполняются в WSL.
5. Проверьте кадры последнего блока: список содержит два cases, summary виден, после Ctrl+S выполняется возврат к viewer и выход. Удалите временную копию tape, кадры и Linux-бинарник.

## Проверка результата

1. Файлы сущностей: `ls /tmp/tasking-demo/.tasking/entities/` — по одному файлу `EPI-/STO-/TSK-…md`; regression-план и run находятся под `.tasking/regressions/`. При записи через WSL эти пути проверяются внутри WSL.
2. Кадры: `ffmpeg -i docs/demo.gif -vf fps=1 /tmp/f_%02d.png`. Если доступен просмотр изображений, проверьте начальный, regression summary и финальный кадры; текст и состояние экрана должны соответствовать сценарию.
3. Цвета кадров при наличии ImageMagick: `convert /tmp/f_NN.png -colors 4 -depth 8 -format %c histogram:info:- | sort -rn | head`. Фон Macchiato Base `#24273A` (в GIF квантуется до `#202334`–`#212436`); дефолтный shell-фон допустим в начальных и финальных кадрах вне TUI.
4. Длительность: `ffprobe -v error -show_entries format=duration -of csv=p=0 docs/demo.gif`.
5. vhs сжимает простои: суммарные `Sleep` дают более короткий GIF — это нормально.

## Проблемы и решения

| Проблема | Решение |
| --- | --- |
| `Output /tmp/x.gif` не парсится | Путь в кавычках: `Output "/tmp/x.gif"` |
| `$` и `\` внутри `Type "…"` ломают парсер tape | Shell-команды выносить в скрипт-файл или не использовать переменные |
| Команды `Press` в vhs 0.12 нет | Спец-клавиши отдельными командами: `Insert`, `Tab`, `Escape`, `Down`, `Enter` |
| ttyd не установлен | Статический бинарник v1.7.7 в `~/bin/ttyd` + `chmod +x` |
| `ReadDirectoryChanges: Incorrect function` на Windows/arm64 | Временная запись Linux/arm64-сборки через WSL по разделу выше; основной баг BUG-01MAJDCJXPSEQ8QEWSBQDS6KGY |
| VHS теряет клавиши при интерактивном создании | Подготавливать Markdown-фикстуру в `Hide`; добавлять паузы между сменами фокуса |
| DropDown ведёт себя неочевидно | `Down` открывает список и двигает выделение; `Tab` закрывает с сохранением выбора |
| Git Bash преобразует `/mnt/c/...` в путь Git | `MSYS_NO_PATHCONV=1` перед `wsl.exe` |
| Иконки Nerd Font в GIF | По умолчанию `nerdfont: auto` включает символы только при `NERDFONT=1`; в vhs-pty переменной нет, символы отключены |
| `tview.NewFlex()` без `SetDirection` даёт горизонтальную раскладку | Для вертикального стека (панель + строка-подсказка) обязательно `SetDirection(tview.FlexRow)`; иначе подсказка сжимается в колонку у правого края (как в просмотрщике regression-плана до исправления) |

## Обязанность поддерживать актуальность

При изменении пользовательского интерфейса (компоновка, клавиши, подписи, формы, темы) актуализировать `docs/demo.tape`, перезаписать `vhs docs/demo.tape`, пройти раздел «Проверка результата» и сохранить ссылку на GIF в README.md. Правило продублировано в AGENTS.md, раздел «Interface demo GIF».
