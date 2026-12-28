---
schema: 1
id: SUB-01MAXA62MVWFEP8JRV7A3ZBS3T
kind: subtask
title: Проверить локализацию, тему и реестр справочника
priority: 30
parent: TSK-01MAVE4F9VN5EHTJ4WE6FM33XR
depends_on:
    - SUB-01MAXA62MVWFEP8JRV797ZW1J6
result: 'Добавлен TestLogicReferenceUsesRussianLocaleAndActiveTheme: после ApplyPreferences(light) border и details background соответствуют активной теме; ru-RU заголовок и hook-контракт отображаются на SimulationScreen 80×24, включая корректное сокращение длинного заголовка. TestLogicReferenceUsesRegistryAndFilters сравнивает каждый primitive и Markdown с реальным HostReference. localetl validate: 9 локалей по 828 ключей; явно проверены en-US/ru-RU title и hook details. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,6%. Коммит 968e60b.'
created_at: 2026-12-28T03:12:56.987345137Z
updated_at: 2026-12-28T04:01:06.4323764Z
completed_at: 2026-12-28T04:01:06.4323764Z
reopened_at: null
deleted_at: null
---

Проверить en-US/ru-RU строки через localetl validate, semantic colors активной темы и тест сравнения содержимого справочника с реальным host registry; выполнить стандартные проверки и покрытие.

<!-- tasking-decompose:fingerprint=72ffa9a0915a2a4327882d77e22e00ae65959e68ae53e85138a04016dc8fdf93:index=1 -->
