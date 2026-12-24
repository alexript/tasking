---
schema: 1
id: SUB-01MAHA7WW39NQDTANT0BRGZM2E
kind: subtask
title: Список regression cases и операции
priority: 510
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
depends_on:
    - SUB-01MAHA7WW3T4R4TR6AEZGTGE18
result: 'Реализовано, коммит e6753ef. В RegressionPlanForm добавлен упорядоченный список cases с title, priority, enabled и ID; n создаёт disabled case с уникальным RLC ID, Ctrl+D дублирует с новым ID, Del удаляет, Ctrl+Up/Down меняют порядок. Create/UpdateRegressionPlan получают актуальный список; dirty/cancel учитывает изменения cases, preview использует черновой список. Настроены Tab/Backtab и возврат фокуса из preview, semantic colors при смене темы. Добавлены 3 ключа во все 9 локалей через localetl. Тесты SimulationScreen покрывают операции клавишами, переходы фокуса, порядок, уникальность и сохранение IDs при create/update. Обновлены docs/demo.tape и docs/demo.gif; записанный сценарий визуально проверен по кадрам (2 cases в preview, успешное сохранение и выход). Проверки: go test ./..., go vet ./..., go build ., localetl validate — успешно; coverage 83.4% при минимуме 60%; go test -race ./... недоступен на windows/arm64. Зафиксированы BUG-01MAJCBG7471TZZSM980NRM9ZJ (декомпозиция subtask) и BUG-01MAJDCJXPSEQ8QEWSBQDS6KGY (ReadDirectoryChanges через VHS на Windows/arm64).'
created_at: 2026-12-23T11:23:03.427202906Z
updated_at: 2026-12-24T00:37:10.6296127Z
completed_at: 2026-12-24T00:37:10.6296127Z
reopened_at: null
deleted_at: null
---

В форме плана добавить упорядоченный список cases с отображением title, priority, enabled. Реализовать добавление (n), дублирование (Ctrl+D), удаление (Del) и reorder (Ctrl+Up/Down) с сохранением IDs существующих cases и генерацией уникальных ID для новых. Сохранение плана должно записывать текущий порядок и все изменения списка. Тесты SimulationScreen на операции, порядок, IDs и сохранение.
