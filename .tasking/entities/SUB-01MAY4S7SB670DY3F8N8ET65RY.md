---
schema: 1
id: SUB-01MAY4S7SB670DY3F8N8ET65RY
kind: subtask
title: Тесты геометрии, деградации и взаимодействий дерева
priority: 30
parent: TSK-01MAXZEVXX0AXWNYSPJW14MHKY
depends_on:
    - SUB-01MAY4S7SB670DY3F8N66FW2C4
result: 'Покрытие уже реализовано вместе с геометрией в коммите a6ba711 и повторно проверено полными прогонами после всех исправлений. Существующие и новые тесты в internal/tui/tree_test.go, groups_test.go, presentation_test.go и symbols_test.go покрывают: порядок title→priority→markers на 120×40/80×24, узкие экраны и таблицу режимов 100/30/20/10, одинаковые позиции en-US/ru-RU, expand/collapse и horizontal scroll, selected background всей строки, mouse selection/scroll через существующие Tree tests, session expand/selection и main.entities через существующие UX/navigation suites. Отдельно проверено отсутствие Nerd-символов в фиксированных маркерах и сохранение semantic colors. Полные go test ./..., go test -race ./..., go vet ./..., go build . и coverage 84.7% прошли. Дополнительный код или дублирующие тесты не потребовались.'
created_at: 2026-12-28T10:57:47.819872815Z
updated_at: 2026-12-28T11:26:45.758176733Z
completed_at: 2026-12-28T11:26:45.758176733Z
reopened_at: null
deleted_at: null
---

SimulationScreen 120×40/80×24 и узкие размеры: порядок, стабильность при expand/collapse/scroll и en-US/ru-RU, selected цвет всей строки, mouse hit-testing/drag, main.entities UX value/text, session expand/selection. Исправить существующие тесты под новую геометрию.

<!-- tasking-decompose:fingerprint=4e7f2cf28d1554a483b59e9aa75d28bf6f672d4034a12b2aa5faa5af4750dda4:index=1 -->
