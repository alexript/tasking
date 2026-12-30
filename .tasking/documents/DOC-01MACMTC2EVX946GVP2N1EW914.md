---
schema: 1
id: DOC-01MACMTC2EVX946GVP2N1EW914
title: Запись демо-GIF интерфейса с помощью vhs
entity_id: EPI-01MACG7766XYHZZRWSDTA7T9CH
created_at: 2026-12-21T15:51:42.414706922Z
updated_at: 2026-12-30T13:10:14.432283148Z
deleted_at: null
---

# Запись демо-GIF интерфейса с помощью vhs

README.md содержит анимированную демонстрацию интерфейса (`docs/images/demo.gif`), сгенерированную сценарием `docs/images/demo.tape`. Фокусные сценарии живут в тематических записях: каждая `docs/images/<name>.tape` порождает `docs/images/<name>.gif` и встраивается в соответствующую главу `docs`. Документ описывает структуру записей, инструменты, пошаговый процесс и проблемы, обнаруженные при записи (vhs 0.12 на Windows/arm64, vhs 2.0 на Linux x86_64).

## Структура записей

`demo.gif` — минимальное первое впечатление (запуск, навигация по дереву, создание задачи через форму, ready work, выход). Тематические записи показывают отдельные экраны и потоки:

| Tape → GIF | Размещение |
| --- | --- |
| `demo` | README.md |
| `navigation` | docs/keyboard-controls.md |
| `settings` | docs/configuration.md |
| `entity-lifecycle`, `regression-plans`, `ux-resources` | docs/features.md |
| `logic` | docs/business-logic.md |

При изменении интерфейса (компоновка, клавиши, подписи, формы, темы) обновляются затронутые записи — demo плюс каждая тематическая tape, показывающая изменённые экраны, — GIF перезаписываются через `vhs`, проходится проверка результата, и ссылки в README.md и главах `docs` сверяются с существующими файлами.

## Инструменты

- `vhs` v2.0.1+ — установка `go install charm.land/vhs/v2@latest`. VHS v2 не использует ttyd и headless Chrome: терминал эмулируется встроенно (CVT), кадры рисуются самой программой. Старый модуль `github.com/charmbracelet/vhs` заморожен на 0.12.2 и остаётся на стеке ttyd+Chromium. Tape-синтаксис v2 совместим с 0.x: `Type`, `Sleep`, `Hide`/`Show`, `Ctrl+X`, `Shift+Tab`, `Insert`, `Delete`, `Escape`, `Set Width/Height/FontSize/Padding/LineHeight/TypingSpeed/CursorBlink` — всё принято без правок; добавлены `Set Columns/Rows`, `Set PlaybackSpeed`, `Wait`.
- `ffmpeg` — кодирование результата; запускается только на финальной фазе «Creating …», во время записи не занят. Требуется и для вывода MP4/WebM, а также для извлечения кадров при проверке.
- Python 3 с Pillow (`PIL`) — объективный подсчёт насыщенных пикселей кадров; ImageMagick (`convert` или `magick`) — дополнительная гистограмма цветов.
- Сборка бинарника перед записью: `mkdir -p ~/bin && go build -o ~/bin/tasking .` (~/bin входит в PATH раньше go/bin, так что tape вызовет свежую сборку). Все tape запускают `tasking` из PATH — не `./tasking` из корня репозитория, чтобы сценарий работал на чистом checkout.

## Пошаговая запись тематической tape

1. Скопируйте ближайшую существующую tape (например `docs/images/ux-resources.tape`) как шаблон: настройки терминала, Hide-блок подготовки и паузы уже выверены.
2. В Hide-блоке первой строкой снимите `NO_COLOR` (`Type "unset NO_COLOR" Enter` сразу после `export XDG_...`): vhs пробрасывает своё окружение в записываемый shell, и `NO_COLOR=1` из среды запуска глушит цвета tcell. Далее подготовьте изолированный проект в `/tmp` (`tasking init --root /tmp/tasking-<name>`), запишите `.tasking/config.yaml` с `theme: catppuccin-macchiato` и зафиксируйте фикстуры: Markdown-сущности — командами `printf` с неизменными ID, файлы ресурсов (персоны, сценарии) — `cp` из репозитория относительными путями (vhs запускает tape из корня репозитория, как и `Output`). Завершите блок `clear` перед `Show`, чтобы длинные команды не попали в GIF.
3. Видимый блок: запуск `tasking --root /tmp/tasking-<name> --locale en-US`, `Sleep` на старт (12–14 с), затем действия с паузами 1–3 с после каждого. Спец-клавиши — отдельными командами по одной на строку (`Insert`, `Tab`, `Down`, `Escape`, `Enter`, `Ctrl+P`, `Backspace`), символы кнопок — через `Type "r"`, `Type "U"`.
4. Детерминизм: подготавливайте состояние в Hide, а не интерактивными формами (vhs теряет клавиши); фильтры и поиск подбирайте с единственным ожидаемым совпадением; проверяйте, куда возвращается фокус после закрытия форм (например, формы persona/scenario возвращают фокус в фильтр браузера ресурсов — фильтр счищается известным числом `Backspace`).
5. Запись: `vhs docs/images/<name>.tape` из корня репозитория. Во время записи не запускайте параллельные go-тесты и сборки. Для пакетной перезаписи всех 7 записей запускайте tape последовательно одним циклом в фоне с логом на каждую (`vhs docs/images/<name>.tape > /tmp/vhs-<name>.log 2>&1`).
6. Проверьте результат по разделу ниже, встройте GIF в соответствующую главу `docs` (или README.md для demo) подписью с описанием потока и сверьте все ссылки на gif.

## Ресурсоёмкость записи

- vhs 0.12 (ttyd + headless Chromium + ffmpeg) поднимал ~1–1.5 ГБ и дважды прерывался OOM-killer'ом на машине с 3.8 ГБ RAM при перезаписи demo.gif (контекст TSK-01MAKQGE4N1EHJZRRH74VC00AV).
- vhs 2.0 не порождает браузерных процессов: сам vhs держит ~40 МБ RSS, `ffmpeg` появляется только на этапе кодирования (~150 МБ на несколько секунд). Полная запись demo.tape прошла на той же машине без вытеснения памяти.
- Энкодинг на слабой машине занимает минуты (запись demo.tape v2.0.1: ~9 мин суммарно на фоне параллельной работы, ux-resources.tape ~4 мин); не запускать параллельные go-тесты и сборки во время записи.
- v2 сам не сжимает простои: без дополнительной настройки длительность GIF соответствует таймингу tape. В tape принят `Set PlaybackSpeed 2`: запись demo 2026-12-25 сократила результат до 49.64 с и 1 819 463 байта, ux-resources 2026-12-26 — 22.28 с и 708 434 байта; проверка кадров подтвердила читаемость обеих записей.

## Запись на Windows/arm64 через WSL

У v2 нет официальной сборки windows/arm64, но `go install charm.land/vhs/v2@latest` собирает v2 на нативном windows/arm64 из исходников. 2026-12-25 актуальный native windows/arm64 бинарник был перепроверен с vhs 2.0.1 на минимальном tape: проект инициализировался, TUI открылся и отрисовал дерево, а `q` вернул управление shell. Ошибка `ReadDirectoryChanges: Incorrect function` не воспроизвелась (BUG-01MAJDCJXPSEQ8QEWSBQDS6KGY). Рецепт WSL ниже сохранён как fallback для старого стека или специфических окружений; для v2 сначала используйте native Windows. Репозиторные tape остаются переносимыми:

1. Выполните `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o ~/bin/tasking-linux .`.
2. Скопируйте tape во временный каталог. В первый `Hide` до подготовки проекта добавьте вход в WSL: `MSYS_NO_PATHCONV=1 wsl.exe -d Debian -- bash --noprofile --norc`.
3. Внутри WSL создайте `/tmp/tasking-demo-bin/tasking` как symlink на `/mnt/c/Users/<user>/bin/tasking-linux` и добавьте `/tmp/tasking-demo-bin` в `PATH` без `$HOME`/`$PATH` (символ `$` ломает парсер tape).
4. Запустите `vhs <временный>/<name>.tape` из корня репозитория. Все команды `/tmp` и запуски `tasking` затем выполняются в WSL; ttyd устанавливать не нужно ни на хосте, ни в WSL.
5. Проверьте кадры последнего блока и итоговое состояние экрана. Удалите временную копию tape, кадры и Linux-бинарник.

## Проверка результата

1. Файлы проекта: `ls /tmp/tasking-<name>/.tasking/entities/` — фикстуры записались; regression-план и run находятся под `.tasking/regressions/`. При записи через WSL эти пути проверяются внутри WSL.
2. Кадры: `ffmpeg -i docs/images/<name>.gif -vf fps=1 /tmp/f_%02d.png`. Проверьте начальный кадр, кадры ключевых экранов сценария и финальный; текст и состояние экрана должны соответствовать tape.
3. Цвета кадров проверяются объективно, а не только на глаз: серый GIF может иметь идеальную вёрстку и текст и при этом потерять тему. Проверенный критерий — HSV-насыщенность пикселей (канал S шкалы 0..255): у серой записи из NO_COLOR доля пикселей с `S > 30` равна `0.0` даже на кадрах TUI (а фон Macchiato `#24273A` имеет S≈96, поэтому в цветной записи этот порог захватывает и фон, и текст). Скрипт ниже берёт 40 равномерных сэмплов по всему GIF и считает долю кадров, где `S > 30` у более чем половины пикселей; на серой записи `colored share = 0.0`, на цветной — около `0.9` (чёрный shell-кадр до старта и после выхода из TUI имеет насыщенность 0 и не искажает оценку). Проверка должна давать `colored share >= 0.7`:

```bash
python3 - docs/images/<name>.gif <<'EOF'
import sys
from PIL import Image
im = Image.open(sys.argv[1])
n = getattr(im, "n_frames", 1)
ratios = []
for i in range(0, n, max(1, n // 40)):
    im.seek(i)
    hsv = im.convert("RGB").convert("HSV")
    hist = hsv.getchannel("S").histogram()
    ratios.append(sum(hist[30:]) / (im.width * im.height))
share = sum(1 for r in ratios if r > 0.5) / len(ratios)
print(f"samples={len(ratios)} colored_share={share:.3f}")
assert share >= 0.7, "TUI frames are grayscale: check NO_COLOR handling in the tape"
EOF
```

   Дополнительно при наличии ImageMagick: `convert /tmp/f_NN.png -colors 4 -depth 8 -format %c histogram:info:- | sort -rn | head`. Фон Macchiato Base `#24273A`: в v2-рендере GIF квантуется до `#222435` (в 0.12 давал `#202334`–`#212436`); дефолтный shell-фон `#171717` допустим только в кадрах вне TUI (до запуска и после `q`).
4. Длительность: `ffprobe -v error -show_entries format=duration -of csv=p=0 docs/images/<name>.gif`.
5. Ссылки: каждая `*.gif`, упомянутая в README.md и главах `docs`, существует в `docs/images/`, и каждая tape имеет свой GIF; устаревшие ссылки отсутствуют.

## Проблемы и решения

| Проблема | Решение |
| --- | --- |
| `NO_COLOR=1` в окружении, где запущен `vhs`, проникает в записываемый shell (vhs v2 делает `slices.Concat(shell.Env, os.Environ(), ...)`) — tcell получает `Colors()==0` и не шлёт цветные SGR, GIF получается серым при полностью рабочей вёрстке | `Type "unset NO_COLOR" Enter` в `Hide` каждой tape (уже во всех `docs/images/*.tape`), либо запуск `env -u NO_COLOR vhs ...`; обязательно проверять `colored_share` по разделу «Проверка результата» (TSK-01MAXYQKF9SZD19RGG8MFC4V7S) |
| `logic.tape` запускает `./tasking`, которого нет на чистом checkout | Запускать `tasking` из PATH и перед записью собирать `go build -o ~/bin/tasking .` (`mkdir -p ~/bin`) |
| `Output /tmp/x.gif` не парсится | Путь в кавычках: `Output "/tmp/x.gif"` |
| `$` и `\` внутри `Type "…"` ломают парсер tape | Shell-команды выносить в скрипт-файл или не использовать переменные |
| Команды `Press` нет (0.12 и v2) | Спец-клавиши отдельными командами: `Insert`, `Tab`, `Escape`, `Down`, `Enter`, `Backspace` |
| Tape вызвала старый бинарник из go/bin | Собрать свежий в ~/bin (`mkdir -p ~/bin && go build -o ~/bin/tasking .`) — ~/bin стоит в PATH раньше; проверить `command -v tasking` |
| Относительные пути `cp` не находят файлы | Запускать `vhs` из корня репозитория — cwd tape совпадает с Output |
| `ReadDirectoryChanges: Incorrect function` на Windows/arm64 | Под v2.0.1 native запуск 2026-12-25 успешен; обновите VHS и используйте native Windows, а WSL оставьте как fallback для старого стека или специфических окружений (BUG-01MAJDCJXPSEQ8QEWSBQDS6KGY) |
| Запись демо смешала Windows binary и WSL shell | Временно собирать Linux-бинарник в `~/bin` и восстанавливать после записи (BUG-01MAJ1TWQYNRWDKSMZDQWX7XWM) |
| VHS теряет клавиши при интерактивном создании | Подготавливать Markdown-фикстуру в `Hide`; добавлять паузы между сменами фокуса |
| Фильтр в браузере ресурсов не даёт сфокусировать список | `Down` из фильтра переводит фокус в список; закрытие форм возвращает фокус в фильтр — счищать известным числом `Backspace` |
| DropDown ведёт себя неочевидно | `Down` открывает список и двигает выделение; `Tab` закрывает с сохранением выбора |
| Git Bash преобразует `/mnt/c/...` в путь Git | `MSYS_NO_PATHCONV=1` перед `wsl.exe` |
| Иконки Nerd Font в GIF | v2 рисует символы из установленного Symbols Nerd Font автоматически; в v0.12 нужно было `nerdfont: auto` плюс переменная `NERDFONT=1` в pty |
| `tview.NewFlex()` без `SetDirection` даёт горизонтальную раскладку | Для вертикального стека (панель + строка-подсказка) обязательно `SetDirection(tview.FlexRow)` |

## Обязанность поддерживать актуальность

При изменении пользовательского интерфейса (компоновка, клавиши, подписи, формы, темы) актуализировать затронутые `docs/images/*.tape` (demo и тематические записи), перезаписать их GIF через `vhs` (v2, `go install charm.land/vhs/v2@latest`), пройти раздел «Проверка результата» (включая объективный подсчёт насыщенных пикселей) и сохранить ссылки на GIF в README.md и затронутых главах `docs` в актуальном состоянии. Правило продублировано в AGENTS.md, раздел «Interface demo GIF».
