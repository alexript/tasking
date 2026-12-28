---
schema: 1
id: SUB-01MAX7HP7PW88B9JWFE4YDTPWV
kind: subtask
title: Проверить слои и навигацию просмотрщика через SimulationScreen
priority: 40
parent: TSK-01MAVE0V1JFS1T9Y7YH9656GHH
result: 'Добавлен TestLogicSourcesKeyboardNavigationAndReadOnlyViewer: на SimulationScreen реальные Down проходят заголовки Personal/Project, Home возвращает к первому built-in файлу, Enter открывает read-only viewer без редактора, Escape возвращает список; рендер проверяет builtin/base.lisp. Существующий тест подтверждает видимость всех трёх слоёв на 120×40 и 80×24. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,5% при минимуме 60%. Коммит 7b875a2.'
created_at: 2026-12-28T02:26:51.76602029Z
updated_at: 2026-12-28T02:34:56.482459536Z
completed_at: 2026-12-28T02:34:56.482459536Z
reopened_at: null
deleted_at: null
---

Добавить или укрепить TUI-тесты: видны built-in, personal и project слои, навигация по файлам и открытие read-only просмотрщика работают через реальные клавиши на SimulationScreen.

<!-- tasking-decompose:fingerprint=b05b3b7e16ec4315e7644992558b58ee9386640be1d11cd57537ef8c14fdcedd:index=0 -->
