---
schema: 1
id: SUB-01MAY4S7SB670DY3F8N66FW2C4
kind: subtask
title: Новая геометрия и фиксированные маркеры дерева
priority: 20
parent: TSK-01MAXZEVXX0AXWNYSPJW14MHKY
result: 'Дерево переведено на новую стабильную геометрию: title рисуется слева без префикса, priority и маркеры находятся в зарезервированной области справа; markersX вычисляется от правого края с учётом vertical scrollbar, priorityX — слева от markers. Выделенная строка получает selected background по всей ширине до scrollbar. Горизонтальный scroll применяется только к title-области; max offset и horizontal scrollbar исключают правую область. Маркеры фиксированные ASCII без l10n: kind EPI/STO/TSK/SUB/BUG, state OPN/RDY/BLK/DON/DEL, цвета KindColor/StateColor сохранены. Nerd-символы удалены только из маркеров дерева, остальные action icons сохранены. Режимы: full = KIND+STATE+priority; compact = KIND+priority; minimal = KIND; при недостатке места дополнительные колонки скрываются. Очень длинные priority ограничиваются до 8 ячеек при нехватке места и клиппируются tview без повреждения color tags. Тесты обновлены и дополнены: supported sizes, узкий экран, selected background, горизонтальный scroll, en-US/ru-RU + expand/collapse/scroll стабильность, таблица деградации 100/30/20/10, groups и semantic/Nerd Font expectations. Коммит a6ba711 (`feat(tui): place tree titles before fixed status markers`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.7%.'
created_at: 2026-12-28T10:57:47.819872815Z
updated_at: 2026-12-28T11:25:30.743553516Z
completed_at: 2026-12-28T11:25:30.743553516Z
reopened_at: null
deleted_at: null
---

Изменить tree.go/app.go: дерево слева без префикса, priority следующим, правые фиксированные kind/state маркеры EPI/STO/TSK/SUB/BUG и OPN/RDY/BLK/DON/DEL без l10n, сохранить цвета. Маркеры не зависят от видимых узлов/locale/horizontal offset; учесть scrollbar и selected row. Зафиксировать nerd-символы и full/compact/minimal поведение.

<!-- tasking-decompose:fingerprint=4e7f2cf28d1554a483b59e9aa75d28bf6f672d4034a12b2aa5faa5af4750dda4:index=0 -->
