---
schema: 1
id: TSK-01MAVE66QHD1EEGVYRVSYN9PXS
kind: task
title: Quick-open файла по нечёткому имени
priority: 30
parent: STO-01MARJC826GAZMHTH46SW86MAA
depends_on:
    - TSK-01MAVE66B772DE6GE95QTDYWGK
result: 'Добавлен Ctrl+P quick-open: общий Service.SearchLogicFiles использует sahilm/fuzzy по именам файлов всех слоёв, score desc + layer/name tie-breakers, пустой запрос возвращает все файлы в load order. Экран отображает layer/file, Enter открывает выбранный буфер, no matches и Esc обработаны. Добавлены сервисный determinism и SimulationScreen-тесты, локали всех строк, docs и logic.tape. Коммит 0f50b67 (`feat(tui): add fuzzy logic file quick open`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.5%.'
created_at: 2026-12-27T09:44:26.60985084Z
updated_at: 2026-12-28T01:48:22.46526616Z
completed_at: 2026-12-28T01:48:22.46526616Z
reopened_at: null
deleted_at: null
---

Быстрое открытие файла по нечёткому имени (quick-open) по всем слоям, согласовано с fuzzy-паттернами поиска TUI. Часть истории STO-01MARJC826GAZMHTH46SW86MAA.
