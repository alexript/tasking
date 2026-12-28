---
schema: 1
id: SUB-01MAX7HP7PW88B9JWFE6WX7V7T
kind: subtask
title: Проверить подсветку, тему и адаптивность просмотрщика
priority: 30
parent: TSK-01MAVE0V1JFS1T9Y7YH9656GHH
depends_on:
    - SUB-01MAX7HP7PW88B9JWFE4YDTPWV
result: 'Добавлен TestLogicViewerHighlightsCellsWithThemeAtSupportedSizes: на SimulationScreen 120×40 и 80×24 проверяются реальные foreground-атрибуты ячеек для пунктуации, ключевого слова, строки, числа и комментария по индивидуальным semantic colors активной темы, внутренние размеры viewer, заголовок project/rules.lisp и полная исходная строка. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,5% при минимуме 60%. Коммит 0783de1.'
created_at: 2026-12-28T02:26:51.76602029Z
updated_at: 2026-12-28T02:41:16.015800168Z
completed_at: 2026-12-28T02:41:16.015800168Z
reopened_at: null
deleted_at: null
---

Добавить или укрепить SimulationScreen-тесты Lisp-подсветки с семантическими цветами активной темы и читаемой компоновки 120×40 и 80×24; выполнить стандартные проверки и покрытие.

<!-- tasking-decompose:fingerprint=b05b3b7e16ec4315e7644992558b58ee9386640be1d11cd57537ef8c14fdcedd:index=1 -->
