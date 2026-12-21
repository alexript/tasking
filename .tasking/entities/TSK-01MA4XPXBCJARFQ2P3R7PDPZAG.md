---
schema: 1
id: TSK-01MA4XPXBCJARFQ2P3R7PDPZAG
kind: task
title: Хранить результаты UX-исследований в ZIP-архивах
priority: 100
parent: STO-01MA4XNVEQEW9BBANSSMECZPM3
result: |-
    Реализовано хранение результатов UX-исследований в ZIP-архивах (коммит 40f7845).

    ## Выбор реализации
    `archive/zip` + `compress/flate` из стандартной библиотеки Go (BSD-лицензия stdlib): без cgo, внешних бинарников и новых зависимостей в go.mod; DEFLATE достаточен для текстовых JSON/Markdown/JSONL.

    ## Формат
    Отчёты сохраняются как `ux/runs/<RPT-id>.zip` с отсортированными записями `report.json`, `report.md`, `steps.jsonl`, `events.jsonl`, `screens/*.json` и `manifest.json` (схема 1: путь, размер и SHA-256 каждого файла, сам manifest не перечислен). Записи имеют фиксированные timestamps и mode 0644, детерминизм подтверждён тестом байт-в-байт. Активный сеанс пишет только во временную область; полный отчёт упаковывается после finish/timeout/cancel.

    ## Запись
    Архив собирается во временный файл `.tasking-<id>-*.zip`, fsync, повторное чтение со сверкой manifest и хешей, затем атомарный rename; повреждённый или неполный архив не заменяет исходный результат. Повторное сохранение неизменённого отчёта не перезаписывает архив (сравнение manifest + проверка содержимого). Legacy-каталог `ux/runs/<report-id>` при Save мигрируется: архив публикуется, каталог и `.backup` удаляются.

    ## Чтение и совместимость
    Единый reader в internal/ux/archive.go для ZIP и несжатых каталогов: tasking_ux_replay, compare, create_tasks, save_baseline и загрузка evidence работают с обоими форматами через общий Load; ZIP читается по записям без полной распаковки. Отклоняются absolute paths, `..`, backslash, directory- и symlink-записи (zip-slip); лимиты: ≤4096 записей, ≤64 MiB на запись, ≤512 MiB суммарно. Неизвестная схема manifest, несовпадение хешей, незастрахованные записи возвращают структурированные ошибки (`ux report archive is corrupt/unsafe/exceeds limits`, `ux report not found`), а не частичные данные; CRC проверяется при чтении.

    ## Проверки
    Roundtrip полного отчёта со snapshots, уменьшение объёма на текстовом fixture, детерминизм байтов, legacy-каталог и миграция, corrupt/truncated ZIP, отсутствие/порча manifest, неизвестная схема, чужой report id, незастрахованная запись, zip-slip имена, symlink-запись, лимиты размера и числа записей, symlink-архив/каталог, конкурентные Save. Replay/compare/create_tasks (dry run)/save_baseline прогнаны через реальный stdio MCP на ZIP-отчёте и несжатом baseline (TestUXStdioEndToEnd расширен). gofmt, go test ./..., go test -race, go vet, go build, coverage 83.2% (порог 60%). PLAN.md и README.md обновлены: формат, совместимость, обоснование лицензии stdlib.
created_at: 2026-12-18T15:53:10.764437382Z
updated_at: 2026-12-21T11:26:23.44794974Z
completed_at: 2026-12-21T11:26:15.034484275Z
reopened_at: null
deleted_at: null
---

Реализовать сжатие результатов UX-исследований в ZIP-архивы без внешних инструментов и сторонних архивных процессов.

## Выбор реализации

Использовать `archive/zip` и `compress/flate` из стандартной библиотеки Go. Реализация поддерживается проектом Go под его BSD-style лицензией, работает без cgo, внешних бинарников и дополнительной зависимости в go.mod. DEFLATE достаточен для текстовых JSON/Markdown/JSONL; специализированная LZMA-зависимость не требуется.

## Формат хранения

- Активный сеанс продолжает писать во временную рабочую область; после finish/timeout/cancel результат сначала становится полным и только затем упаковывается.
- Итоговый `RPT-<ULID>.zip` содержит `report.json`, `report.md`, `steps.jsonl`, `events.jsonl`, `screens/*.json` и `manifest.json` с относительными путями, размерами и SHA-256 каждого файла.
- Пути и хеши evidence сохраняются без изменения смысла; имена архивных элементов нормализуются к slash-relative виду и сортируются, timestamps/modes фиксируются для воспроизводимости.
- Запись выполняется во временный ZIP с последующим fsync и atomic rename после чтения архива и сверки manifest. Повреждённый или неполный архив не заменяет исходный результат.

## Чтение и совместимость

Реализовать единый reader для ZIP и существующих несжатых `ux/runs/<report-id>` каталогов. `tasking_ux_replay`, `compare`, `create_tasks`, `save_baseline` и загрузка evidence работают с обоими форматами, включая чтение только нужных entries без обязательной распаковки всего архива.

При распаковке отклонять absolute paths, `..`, symlinks и zip-slip, ограничивать число/размер entries и общий распакованный размер. Повреждённые hashes и неизвестная схема возвращают структурированную ошибку, а не частичные данные.

## Проверки

Добавить roundtrip реального отчёта со всеми snapshots, проверку заметного уменьшения объёма на типичном текстовом fixture, детерминированный архив при одинаковых входных данных, legacy directory, corrupt/truncated ZIP, zip-slip и большой лимит распаковки. Прогнать replay/compare/save_baseline через stdio MCP на ZIP и несжатом baseline, стандартные test/race/vet/build/coverage. Обновить PLAN.md и README.md форматом, совместимостью и лицензионным обоснованием выбора stdlib.
