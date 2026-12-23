---
schema: 1
id: SUB-01MAH3KW1DA5FFNZCZGSWHD5FM
kind: subtask
title: TUI replay из baseline browser
priority: 500
parent: TSK-01MA4RB3PK4ZWZ2V0WGBJP88H0
depends_on:
    - SUB-01MAH3JNQWFZG3CBFMTBHPW183
result: 'В baseline viewer добавлена клавиша r: ReplayReport запускается через новый изолированный SessionManager с реальным TUI-драйвером, менеджер обязательно закрывается defer Shutdown; активная UX/smoke-сессия отклоняется с отдельным локализованным сообщением. Read-only экран replay показывает новый report ID, source report, переход goal achieved, сравнение критериев с actual, steps и end reason; Esc возвращает к baseline. Добавлены локализации для 9 языков через localetl и README. Тесты: fake driver проверяет действия/закрытие/итог/неизменность source, SimulationScreen проверяет экран, реальный изолированный TUI-драйвер проверяет сквозной replay и освобождение сессии, занятая сессия проверяет отказ. Пройдены localetl validate, go test ./..., go vet ./..., go build ., git diff --check, coverage 83.5% (min 60%). go test -race ./... недоступен на windows/arm64 (-race is not supported).'
created_at: 2026-12-23T09:27:15.757356789Z
updated_at: 2026-12-23T21:00:56.8593079Z
completed_at: 2026-12-23T21:00:56.8593079Z
reopened_at: null
deleted_at: null
---

Клавиша r в TUI-просмотре baseline запускает replay source-отчёта через изолированную сессию TUI-драйвера; итог (goal, сравнение критериев, steps, end reason, новый report id) показывается read-only экраном; при активной smoke-сессии запуск отклоняется с понятным сообщением; менеджер сессии закрывается после прогона.
