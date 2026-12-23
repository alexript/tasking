---
schema: 1
id: TSK-01MA4X7JVPYT7RKY4EKW0HY91G
kind: task
title: Назначение и перемещение эпиков между группами
priority: 500
parent: STO-01MA4X5B1Z3KR4X86A61ZRWC2R
result: 'Выполнено. 7db6661: M форма назначения/перемещения эпика со всеми активными группами и Ungrouped, MoveEpic/UnassignEpic без смены ID/parent, Cancel, keyboard/mouse, Help/README и 9 локалей. SimulationScreen подтверждает selection/expand/order после reopen и отсутствие phantom membership удалённых эпиков. 33e2dcb: локализованный mode.epic-group-form и реальные DropDown клавиши. 2371ca8: изолированный XDG demo.tape и проверенный demo.gif с Delivery · 1 и возвратом в Ungrouped. Полный go test ./..., go vet ./..., go build ., localetl validate (638) и git diff --check зелёные; race не поддерживается windows/arm64.'
created_at: 2026-12-18T15:44:48.502808679Z
updated_at: 2026-12-23T20:05:16.0190517Z
completed_at: 2026-12-23T20:04:51.4623471Z
reopened_at: null
deleted_at: null
---

Реализовать выбор группы для эпика с вариантами всех активных групп и «Без группы», перемещение между группами без смены Epic ID или parent и отмену без записи. Сохранять выбор, раскрытые группы/ветви и порядок в XDG state после перезапуска; внешние entity changes не оставляют фантомного membership, удалённый эпик скрывается согласно общим правилам.
