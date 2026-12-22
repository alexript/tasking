---
schema: 1
id: TSK-01MA4RBTDKPKT206YPPRWYSFD4
kind: task
title: Совместимость редакторов с активными UX-сеансами
priority: 400
parent: STO-01MA4R6GCCTT58YTKC3GW52T1G
result: |-
    Semantics зафиксированы тестом TestUXSessionDefinitionsPinnedWhileEditorsWrite (internal/mcpserver/ux_version_test.go, коммит bf7332c); изменений продакшн-кода не потребовалось — реализация уже соответствовала контракту.

    ## Что зафиксировано тестом
    - Версии: активный сеанс (fake-driver factory, захватывающая переданные persona/scenario) сохраняет исходные определения на весь жизненный цикл: правки scenario/persona/skill через редакторский путь service.WriteUXResources во время активного сеанса не влияют на сеанс (factory не вызывается повторно, Active().Scenario хранит Original goal и исходный набор критериев), а отчёт finish хранит исходные ScenarioVersion=1 и ровно исходные критерии, хотя файл уже содержит добавленный критерий.
    - Редакторы не вызывают действий в чужом активном сеансе: WriteUXResources для .tasking/ux/scenarios/create.yaml, .tasking/ux/personas/newcomer.yaml и .agents/skills/ux-researcher/SKILL.md выполняются без ошибки session_active и без нового запуска драйвера; после правок ux_action в активном сеансе продолжает работать.
    - Single-session conflict: второй ux_start → structured error code=session_active с SessionID активного сеанса.
    - Новый сеанс после finish получает сохранённые версии (goal Updated goal, 2 критерии, persona Renamed) и стартует без блокировок.
    - Не остаются блокировки/повреждения: source project содержит 0 сущностей и валиден, отредактированные файлы на диске в точности равны записанным редактором, драйвер закрыт ровно один раз.
    - Существующее покрытие подтверждено и дополнено: timeout/finish/отмена/остановка сервера — TestSessionManagerIdleTimeoutAndCancellation (ux), TestRunFinishesActiveUXSession (end_reason=server_stopped, драйвер закрыт), stdio e2e (отмена клиента → перезапуск без блокировок, источник не изменён); replay-версии — ux_replay_test (несовместимая версия сценария → invalid_argument); TUI-driver cleanup — tui/ux_driver_test.

    ## Документация
    - README.md (секция UX): активный сеанс держит persona/scenario/skill/baseline, правки файлов влияют только на новые start/replay.
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (§7.4): зафиксированы semantics закрепления определений, session_active с ID, очистка timeout/finish/отмена/shutdown без записи в исходный репозиторий.

    ## Проверки
    gofmt, go test ./..., go test -race (mcpserver+ux), go vet, go build, coverage 83.8% (check-coverage OK).
created_at: 2026-12-18T14:19:44.435612728Z
updated_at: 2026-12-22T09:39:02.382967567Z
completed_at: 2026-12-22T09:39:02.382967567Z
reopened_at: null
deleted_at: null
---

Зафиксировать semantics версий: активный start/replay использует исходные persona/scenario/skill/baseline, новые сеансы получают сохранённую версию. Редакторы не вызывают действия в чужом активном сеансе; single-session conflict, timeout, finish и остановка сервера не оставляют блокировки и не повреждают открытые несохранённые формы.
