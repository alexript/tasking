---
schema: 1
id: TSK-01MA4R9CN2PKWF6FQX444DPZFN
kind: task
title: Валидация и smoke-запуск persona
priority: 500
parent: STO-01MA4R6G6V2RQD16TE73B8CH06
result: |-
    Реализовано (коммит 3289a1f): валидация и smoke-запуск persona из TUI.

    1) Готовность персоны (ux.PersonaSmokeIssues, internal/ux/types.go): блокирующие проверки перед smoke — допустимый уникальный ID (формат resourceIDPattern + уникальность против файлов других персон, свой файл исключается), положительная и поддерживаемая version, обязательные непустые name/description/experience и хотя бы одна содержательная (непустая) goal. Базовая Persona.Validate не ужесточалась — существующие минимальные персоны продолжают загружаться; строгость применяется к smoke-запуску.

    2) Smoke из формы персоны (internal/tui/persona_form.go): Ctrl+T открывает сценарий запуска. При проблемах готовности — отдельный экран «Persona is not ready for a smoke run» со списком проблем (Esc/Enter закрывает). Иначе — выбор сценария из проекта (ux.LoadScenarios, ошибки загрузчика показываются) с переключателем размера 120×40 ↔ 80×24 (клавиша s, размер в подсказке).

    3) Изолированный запуск: та же механика, что и tasking_ux_start — SessionManager + StartUXDriver на fixture сущностях сценария (временный проект), ошибка занятой сессии маппится в ux.ErrSessionActive, ошибки загрузчика fixture/сессии выводятся как ошибки без изменения исходного проекта.

    4) Экран smoke: персона, сценарий с версией, цель, критерии и первый snapshot; Enter или Esc завершает через общий Finish → отчёт строится и сохраняется в XDG-хранилище запусков (ux.NewStore(root).Save), статус и экран показывают ID отчёта и счётчик критериев (1/1 в тесте), повторное Esc закрывает экран. Закрытие формы при активном smoke выполняет Shutdown сессии.

    5) Рефакторинг: построение отчёта перенесено из mcpserver в общий ux-пакет (internal/ux/report.go: BuildReport, EvaluateCriteria, EvaluateCriterionAt, CompactText) — MCP и TUI используют одну реализацию; mcpserver-вызовы и тесты обновлены.

    6) Локализация: 9 новых ключей (tui.persona_smoke, tui.persona_smoke_hint, tui.persona_smoke_finish_hint, tui.persona_smoke_done, tui.persona_smoke_issues, tui.persona_smoke_summary, tui.persona_smoke_no_scenarios, tui.persona_smoke_goal_label, tui.persona_smoke_criteria_label) во всех 9 локалях через localetl; validate/missing чисты (432 ключа).

    Тесты: ux (PersonaSmokeIssues: готовая персона, занятый ID, минимальная персона со всеми проблемами, пустые goals), tui (TestPersonaSmokeReadinessGate: экран проблем с description/experience/goals и закрытие; TestPersonaSmokeIDTaken: чужой ID блокирует, свой нет; TestPersonaSmokePickerAndRun: полный цикл — выбор сценария, переключение размера на 80×24, изолированный запуск с реальным драйвером, snapshot/цель/критерии на экране, finish с отчётом в XDG store и статусом RPT-/criteria 1/1, неизменность исходного проекта по числу файлов, возврат в форму). Проверки: gofmt, go test ./..., go test -race (tui, ux, mcpserver), go vet, go build, покрытие 83.6%. PLAN-документ и README дополнены.
created_at: 2026-12-18T14:18:24.80274742Z
updated_at: 2026-12-22T13:35:04.541209934Z
completed_at: 2026-12-22T13:35:04.541209934Z
reopened_at: null
deleted_at: null
---

Проверять уникальность ID, положительную version, обязательные name/description/experience и хотя бы одну содержательную goal. Из TUI запускать изолированный `tasking_ux_start` с выбранной персоной и совместимым сценарием на 120×40/80×24, показывать ошибку загрузчика и завершать smoke через finish без изменения исходного проекта.
