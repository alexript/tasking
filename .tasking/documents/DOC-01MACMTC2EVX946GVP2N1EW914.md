---
schema: 1
id: DOC-01MACMTC2EVX946GVP2N1EW914
title: Запись демо-GIF интерфейса с помощью vhs
entity_id: EPI-01MACG7766XYHZZRWSDTA7T9CH
created_at: 2026-12-21T15:51:42.414706922Z
updated_at: 2026-12-24T14:43:07.237659000Z
deleted_at: null
---

# Запись демо-GIF интерфейса с помощью vhs

README.md содержит анимированную демонстрацию интерфейса (`docs/images/demo.gif`), сгенерированную сценарием `docs/images/demo.tape` инструментом vhs. Документ описывает процесс записи, инструменты и проблемы, обнаруженные при записи (vhs 0.12 на Windows/arm64, vhs 2.0 на Linux x86_64).

## Инструменты

- `vhs` v2.0.1+ — установка `go install charm.land/vhs/v2@latest`. VHS v2 не использует ttyd и headless Chrome: терминал эмулируется встроенно (CVT), кадры рисуются самой программой. Старый модуль `github.com/charmbracelet/vhs` заморожен на 0.12.2 и остаётся на стеке ttyd+Chromium. Tape-синтаксис v2 совместим с 0.x: `Type`, `Sleep`, `Hide`/`Show`, `Ctrl+X`, `Shift+Tab`, `Insert`, `Delete`, `Escape`, `Set Width/Height/FontSize/Padding/LineHeight/TypingSpeed/CursorBlink` — всё принято без правок; добавлены `Set Columns/Rows`, `Set PlaybackSpeed`, `Wait`.
- `ffmpeg` — кодирование результата; запускается только на финальной фазе «Creating …», во время записи не занят. Требуется и для вывода MP4/WebM.
- ImageMagick (`convert` или `magick`) — гистограмма цветов кадров, если установлен.
- Сборка бинарника перед записью: `go build -o ~/bin/tasking .`.

## Структура demo.tape

- `Output "docs/images/demo.gif"` — путь обязателен в кавычках.
- Настройки: `Set Shell bash`, `FontSize 20`, `Width 1400`, `Height 940`, `LineHeight 1.2`, `Padding 24`, `TypingSpeed 30ms`, `Set CursorBlink false`, `Set PlaybackSpeed 2`. PlaybackSpeed ускоряет только воспроизведение результата; исходные паузы между сменами фокуса и вводом сохраняются при записи.
- Блок `Hide` … `Show`: подготовка проекта (удаление и `tasking init --root /tmp/tasking-demo`, запись `.tasking/config.yaml` с `theme: catppuccin-macchiato`, три Markdown-сущности фикстуры) не попадает в GIF. Команда `clear` перед `Show` убирает длинные команды подготовки с текущего экрана терминала.
- Запуск: `Type "tasking --root /tmp/tasking-demo --locale en-US" Enter`, затем `Sleep 3s`.
- Спец-клавиши — отдельные команды, по одной на строке: `Insert`, `Tab`, `Down`, `Escape`, `Enter`, символы кнопок через `Type "r"`, `Type "?"`, `Type "q"`.
- После каждого действия `Sleep` (500–2000 мс); без пауз между фазами анимация сливается.

## Подготовка сущностей

Демонстрация использует три заранее подготовленные Markdown-сущности: epic «Tasking», story «Projects» и task «Record the demo with a three-column entity tree». В блоке `Hide` команды `printf` создают файлы с неизменными ID и минимальным front matter непосредственно в `/tmp/tasking-demo/.tasking/entities`. Так GIF не зависит от потери клавиш в форме при записи. Видимая часть показывает трёхколоночное дерево, переходы `n`/`u`, сворачивание и разворот через `Ctrl+Left`/`Ctrl+Right`, горизонтальные Details/Dependencies, Ready, Search, браузер UX-ресурсов `U`, форму персоны, Settings, ACP-агента и Help. Заключительный блок открывает regression browser через `g`, создаёт план, добавляет и дублирует cases, меняет порядок, открывает Markdown preview, сохраняет план, затем запускает регрессию и записывает итоговый summary через Ctrl+S. При записи интерактивных форм добавляйте паузы между всеми сменами фокуса и проверяйте созданные файлы или кадры после записи.

## Ресурсоёмкость записи

- vhs 0.12 (ttyd + headless Chromium + ffmpeg) поднимал ~1–1.5 ГБ и дважды прерывался OOM-killer'ом на машине с 3.8 ГБ RAM при перезаписи demo.gif (контекст TSK-01MAKQGE4N1EHJZRRH74VC00AV).
- vhs 2.0 не порождает браузерных процессов: сам vhs держит ~40 МБ RSS, `ffmpeg` появляется только на этапе кодирования (~150 МБ на несколько секунд). Полная запись demo.tape прошла на той же машине без вытеснения памяти.
- Энкодинг на слабой машине занимает минуты (запись demo.tape v2.0.1: ~9 мин суммарно на фоне параллельной работы); не запускать параллельные go-тесты и сборки во время записи.
- v2 сам не сжимает простои: без дополнительной настройки длительность GIF соответствует таймингу tape (99.36 с на актуальной версии). В tape принят `Set PlaybackSpeed 2`: запись 2026-12-25 сократила результат до 49.64 с и 1 819 463 байт, а проверка кадров подтвердила читаемость group forms, смены фокуса, regression editor, Markdown preview, run history и detail.

## Запись на Windows/arm64 через WSL

У v2 нет официальной сборки windows/arm64, но `go install charm.land/vhs/v2@latest` собирает v2 на нативном windows/arm64 из исходников. 2026-12-25 актуальный native windows/arm64 бинарник был перепроверен с vhs 2.0.1 на минимальном tape: проект инициализировался, TUI открылся и отрисовал дерево, а `q` вернул управление shell. Ошибка `ReadDirectoryChanges: Incorrect function` не воспроизвелась (BUG-01MAJDCJXPSEQ8QEWSBQDS6KGY). Рецепт WSL ниже сохранён как fallback для старого стека или специфических окружений; для v2 сначала используйте native Windows. Репозиторный `docs/images/demo.tape` остаётся переносимым:

1. Выполните `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o ~/bin/tasking-linux .`.
2. Скопируйте tape во временный каталог. В первый `Hide` до подготовки проекта добавьте вход в WSL: `MSYS_NO_PATHCONV=1 wsl.exe -d Debian -- bash --noprofile --norc`.
3. Внутри WSL создайте `/tmp/tasking-demo-bin/tasking` как symlink на `/mnt/c/Users/<user>/bin/tasking-linux` и добавьте `/tmp/tasking-demo-bin` в `PATH` без `$HOME`/`$PATH` (символ `$` ломает парсер tape).
4. Запустите `vhs <временный>/demo.tape` из корня репозитория. Все команды `/tmp` и запуски `tasking` затем выполняются в WSL; ttyd устанавливать не нужно ни на хосте, ни в WSL.
5. Проверьте кадры последнего блока: список содержит два cases, summary виден, после Ctrl+S выполняется возврат к viewer и выход. Удалите временную копию tape, кадры и Linux-бинарник.

## Проверка результата

1. Файлы сущностей: `ls /tmp/tasking-demo/.tasking/entities/` — по одному файлу `EPI-/STO-/TSK-…md`; regression-план и run находятся под `.tasking/regressions/`. При записи через WSL эти пути проверяются внутри WSL.
2. Кадры: `ffmpeg -i docs/images/demo.gif -vf fps=1 /tmp/f_%02d.png`. Если доступен просмотр изображений, проверьте начальный, regression summary и финальный кадры; текст и состояние экрана должны соответствовать сценарию.
3. Цвета кадров при наличии ImageMagick: `convert /tmp/f_NN.png -colors 4 -depth 8 -format %c histogram:info:- | sort -rn | head`. Фон Macchiato Base `#24273A`: в v2-рендере GIF квантуется до `#222435` (в 0.12 давал `#202334`–`#212436`); дефолтный shell-фон `#171717` допустим в начальных и финальных кадрах вне TUI.
4. Длительность: `ffprobe -v error -show_entries format=duration -of csv=p=0 docs/images/demo.gif`. Эталон записи v2.0.1 от 2026-12-25 с `PlaybackSpeed 2`: 49.64 с, 1241 кадр, 1 819 463 байта.

## Проблемы и решения

| Проблема | Решение |
| --- | --- |
| `Output /tmp/x.gif` не парсится | Путь в кавычках: `Output "/tmp/x.gif"` |
| `$` и `\` внутри `Type "…"` ломают парсер tape | Shell-команды выносить в скрипт-файл или не использовать переменные |
| Команды `Press` нет (0.12 и v2) | Спец-клавиши отдельными командами: `Insert`, `Tab`, `Escape`, `Down`, `Enter` |
| `ReadDirectoryChanges: Incorrect function` на Windows/arm64 | Под v2.0.1 native запуск 2026-12-25 успешен; обновите VHS и используйте native Windows, а WSL оставьте как fallback для старого стека или специфических окружений (BUG-01MAJDCJXPSEQ8QEWSBQDS6KGY) |
| Запись демо смешала Windows binary и WSL shell | Временно собирать Linux-бинарник в `~/bin` и восстанавливать после записи (BUG-01MAJ1TWQYNRWDKSMZDQWX7XWM) |
| VHS теряет клавиши при интерактивном создании | Подготавливать Markdown-фикстуру в `Hide`; добавлять паузы между сменами фокуса |
| DropDown ведёт себя неочевидно | `Down` открывает список и двигает выделение; `Tab` закрывает с сохранением выбора |
| Git Bash преобразует `/mnt/c/...` в путь Git | `MSYS_NO_PATHCONV=1` перед `wsl.exe` |
| Иконки Nerd Font в GIF | v2 рисует символы из установленного Symbols Nerd Font автоматически; в v0.12 нужно было `nerdfont: auto` плюс переменная `NERDFONT=1` в pty |
| `tview.NewFlex()` без `SetDirection` даёт горизонтальную раскладку | Для вертикального стека (панель + строка-подсказка) обязательно `SetDirection(tview.FlexRow)` |

## Обязанность поддерживать актуальность

При изменении пользовательского интерфейса (компоновка, клавиши, подписи, формы, темы) актуализировать `docs/images/demo.tape`, перезаписать `vhs docs/images/demo.tape` (v2, `go install charm.land/vhs/v2@latest`), пройти раздел «Проверка результата» и сохранить ссылку на GIF в README.md. Правило продублировано в AGENTS.md, раздел «Interface demo GIF».
