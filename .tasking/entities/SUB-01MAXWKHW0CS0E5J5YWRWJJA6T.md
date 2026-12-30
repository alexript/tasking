---
schema: 1
id: SUB-01MAXWKHW0CS0E5J5YWRWJJA6T
kind: subtask
title: План, документация и GIF подсветки zygomys
priority: 40
parent: TSK-01MAVE0TP8F5M7J5M370F9E9QF
depends_on:
    - SUB-01MAXWKHW0CS0E5J5YWPFW5KA8
result: |-
    Выполнено в коммите **`65ff2a7`** (`docs: document zygomys lexer and re-record logic GIF`); коммит результата — этот `tasking_complete` от сервера Tasking.

    1. **Раздел 11 product plan** (`DOC-01MAC8TJ9VF5KXW9BJE899823Z`, подраздел «Подсветка lisp-исходников»): зафиксирован выбор собственного регулярного Chroma-лексера `zygomysLexer` (`internal/tui/lisp_lexer.go`) вместо встроенного `CommonLisp` (старый текст плана утверждал, что CommonLisp покрыл прототип — устарел после `6d8b4b0`). Описаны правила токенов и соответствие цветов (`//` и `/* */` целиком Muted, строки с escapes с ограничением незакрытой строки концом строки и backtick-строки Highlight, числа SecondaryTextColor, keywords/constants и and/or/not Accent, скобки/операторы GraphicsColor, имена PrimaryTextColor, ошибки Error), маппинг через `chroma.Coalesce` в semantic colors активной темы, а также актуальное поведение редактора: в активном выделении TextArea цвета токенов не перекрашивают ячейки — сохраняется контрастный стиль выделения (`5979c20`). Хранилище провалидировано: `tasking_validate` вернул `valid: true`, `issues: null` (front matter документа корректен, `updated_at` обновлён).
    2. **`docs/business-logic.md`**: дополнено описание подсветки в TUI — выделенный zygomys Chroma-лексер вместо Common Lisp, точное отображение типов токенов в семантические цвета, защита от протекания незакрытой строки и сохранение цветов выделения в редакторе.
    3. **Запись `logic.tape` / `logic.gif`**:
       - В Hide-секцию `docs/images/logic.tape` добавлено `unset NO_COLOR` (окружение хоста содержит `NO_COLOR=1`, из-за которого tcell глушил цвета и кадры получались серыми; локальное снятие переменной совпадает с рекомендованным паттерном будущей глобальной задачи NO_COLOR для остальных tape).
       - Перезаписано на свежем бинарнике HEAD (`go build -o tasking .`, тема catppuccin-macchiato) командой `vhs docs/images/logic.tape` — завершилось без ошибок всех шагов и кодирования.
       - Объективная проверка: `ffprobe` — 1400×940, 1256 кадров, 50.24 с; кадры содержат палитру macchiato (фон `#24273a`, цветные пиксели присутствуют, размер GIF 1.6 МБ — сопоставим с прежним 1.6 МБ). Визуальная проверка извлечённых `ffmpeg` кадров через чтение изображений: в редакторе видно различимые цвета `defn` (акцент), `"ready"` (Highlight), `// active project hook` (Muted без раскраски внутри комментария), в diff и primitives — контрастная палитра и актуальная единая нижняя полоска контекстных подсказок.
       - Временный бинарник `./tasking` и временные каталоги записи удалены; рабочее дерево после коммитов чистое.
    4. **UX baselines**: существующих UX-сценариев и baselines для экранов логики в `.tasking/ux` нет (проверены списки сценариев и 24 текущих baseline) — ни один существующий UX-baseline не затронут, поэтому по ограничению подзадачи baselines не менялись. Общие остальные 6 GIF/tape с NO_COLOR этой задачей не перезаписывались — их обновление принадлежит отдельной задаче `TSK-01MAXYQKF9SZD19RGG8MFC4V7S`.

    Проверки: `tasking_validate` valid=true; `go test ./...`, `go vet ./...`, сборка и `go test ./internal/tui -run 'Lisp|LogicScreensHighlight'` прошли (применимые race/vet/build проверки кода проходили ранее на неизменном коде — здесь менялись только docs/plan/tape/GIF).
created_at: 2026-12-28T08:34:52.928340111Z
updated_at: 2026-12-30T13:02:16.588869661Z
completed_at: 2026-12-30T13:02:16.588869661Z
reopened_at: null
deleted_at: null
---

Зафиксировать выбор собственного chroma-лексера в разделе 11 product plan, обновить docs/business-logic.md и затронутые logic tape/GIF, проверить запись. UX baselines менять только для существующих затронутых сценариев.

<!-- tasking-decompose:fingerprint=1108b6cc1a6ba4fe9d102a130eb62c6e6565d7fb7882aed43490cc8abfc2d4ff:index=2 -->
