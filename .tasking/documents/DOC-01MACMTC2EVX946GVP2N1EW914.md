---
schema: 1
id: DOC-01MACMTC2EVX946GVP2N1EW914
title: Запись демо-GIF интерфейса с помощью vhs
entity_id: EPI-01MACG7766XYHZZRWSDTA7T9CH
created_at: 2026-12-21T15:51:42.414706922Z
updated_at: 2026-12-21T15:51:42.414706922Z
deleted_at: null
---

# Запись демо-GIF интерфейса с помощью vhs

README.md содержит анимированную демонстрацию интерфейса (`docs/demo.gif`), сгенерированную сценарием `docs/demo.tape` инструментом vhs. Документ описывает процесс записи, инструменты и проблемы, обнаруженные при первой записи 2026-12-21.

## Инструменты

- `vhs` v0.12.2 (`~/go/bin/vhs`) — запись терминала по tape-сценарию.
- `ttyd` v1.7.7 (`~/bin/ttyd`, статический бинарник с GitHub releases tsl0922/ttyd, нужен `chmod +x`) — vhs 0.x записывает терминал через ttyd; без него запись завершается «ttyd is not installed». VHS v2 (используется vhs-action@v3) имеет встроенный эмулятор и ttyd не требует.
- `ffmpeg`/`ffprobe` — извлечение кадров и длительность.
- ImageMagick (`convert`) — гистограмма цветов кадров.
- Сборка бинарника перед записью: `go build -o ~/bin/tasking .`

## Структура demo.tape

- `Output "docs/demo.gif"` — путь обязательно в кавычках.
- Настройки: `Set Shell bash`, `FontSize 20`, `Width 1400`, `Height 940`, `LineHeight 1.2`, `Padding 24`, `TypingSpeed 30ms`, `Set CursorBlink false`.
- Блок `Hide` … `Show`: подготовка пустого проекта (удаление и `tasking init --root /tmp/tasking-demo`, запись `.tasking/config.yaml` с `theme: catppuccin-macchiato`) не попадает в GIF.
- Запуск: `Type "tasking --root /tmp/tasking-demo --locale en-US" Enter`, затем `Sleep 3s`.
- Спец-клавиши — отдельные команды, по одной на строку: `Insert`, `Tab`, `Down`, `Escape`, `Enter`, символы кнопок через `Type "r"`, `Type "?"`, `Type "q"`.
- После каждого действия `Sleep` (500–2000 мс); одиночные нажатия клавиш в vhs не требуют явной паузы, но без Sleep между фазами анимация сливается.

## Создание сущностей через форму

Порядок фокуса в форме создания: Kind → Title → Description → Priority → Parent → Save → Cancel.

- Kind: фокус в форме сразу на нём. Выбор story/task: `Down` (каждое нажатие открывает список и двигает выделение; двойное — task), затем `Tab` (закрывает список и сохраняет выбор).
- Title: `Tab` от Kind, затем `Type "…заголовок…"`.
- Save: ровно 4 × `Tab` от Title (Description, Priority, Parent, Save), затем `Enter`.
- Внимание: 5 × `Tab` от Title попадает на Cancel, и `Enter` молча закрывает форму без ошибки и без создания сущности. Это основная причина «пустых» записей; сверяйте количество Tab с порядком фокуса.

## Проверка результата

1. Файлы сущностей: `ls /tmp/tasking-demo/.tasking/entities/` — по одному файлу `EPI-/STO-/TSK-…md` на каждую созданную сущность; `grep -h "title:"` перечисляет заголовки.
2. Цвета кадров: `ffmpeg -i docs/demo.gif -vf fps=1 /tmp/f_%02d.png`, затем доминирующий цвет (`convert /tmp/f_NN.png -colors 4 -depth 8 -format %c histogram:info:- | sort -rn | head`). Фон Macchiato Base `#24273A` (в GIF квантуется до `#202334`–`#212436`); дефолтный shell-фон `#171717` допустим только в первых кадрах до запуска TUI.
3. Длительность: `ffprobe -v error -show_entries format=duration -of csv=p=0 docs/demo.gif`.
4. vhs сжимает простои: суммарные `Sleep` ≈24 с дают GIF ≈10 с — длительность меньше суммы пауз, это нормально.
5. Нельзя проверять «взглядом» на кадры: модели в этом окружении не читают PNG (view на изображение недоступен, включая субагентов с другими моделями). Валидация — только по файлам сущностей, гистограммам цветов и ffprobe.

## Проблемы и решения

| Проблема | Решение |
| --- | --- |
| `Output /tmp/x.gif` не парсится («Expected file path after output») | Путь в кавычках: `Output "/tmp/x.gif"` |
| `$` и `\` внутри `Type "…"` ломают парсер tape | Shell-команды выносить в скрипт-файл и запускать `Type "bash /tmp/script.sh" Enter` |
| Команды `Press` в vhs 0.12 нет | Спец-клавиши отдельными командами: `Insert`, `Tab`, `Escape`, `Down`, `Enter` |
| ttyd не установлен | Статический бинарник v1.7.7 в `~/bin/ttyd` + `chmod +x` |
| Tab×5 → Cancel, форма закрывается молча без создания сущности | Tab×4 от Title до Save; проверка по файлам сущностей после записи |
| DropDown (Kind) ведёт себя неочевидно | `Down` открывает список и двигает выделение; `Tab` закрывает с сохранением выбора |
| Иконки Nerd Font в GIF | Дефолт `nerdfont: auto` включает символы только при `NERDFONT=1` в окружении; в vhs-pty переменной нет, символы отключены, tofu не возникает |
| Доставка клавиш под сомнением | Проверка сниффером: скрипт с `read -rsn6` в pty; `Insert` приходит как `ESC[2~`, `TERM=xterm-256color` |

## Обязанность поддерживать актуальность

При изменении пользовательского интерфейса (компоновка, клавиши, подписи, формы, темы) актуализировать `docs/demo.tape`, перезаписать `vhs docs/demo.tape`, пройти раздел «Проверка результата» и сохранить ссылку на GIF в README.md. Правило продублировано в AGENTS.md, раздел «Interface demo GIF».
