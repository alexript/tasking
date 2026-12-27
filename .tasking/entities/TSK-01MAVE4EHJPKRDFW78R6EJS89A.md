---
schema: 1
id: TSK-01MAVE4EHJPKRDFW78R6EJS89A
kind: task
title: Справочник доменных примитивов в TUI
priority: 20
parent: STO-01MARJ6ZJZ4GWB84NS6JBMH5NC
depends_on:
    - TSK-01MAVE4E4D0VK492K4H7TFRJ90
result: 'Справочник доменных примитивов реализован (коммит 9b60b1e). Из списка логики по p открывается экран Service.LogicReference на основе logic.HostReference: список имён с сигнатурами, подробная панель с типами аргументов и результата, описанием, примером вызова и результатом. Текстовый фильтр ищет по имени, сигнатуре, описанию, примеру и результату; пустой результат очищает детали. Primitive.Signature и HookPoint.Signature экспортированы из общего реестра и используются Markdown/шаблонами без дублирования формата. Добавлены строки всех 9 локалей через localetl, документация обновлена. SimulationScreen-тест сравнивает все записи экрана и service Markdown с реальным реестром, проверяет фильтрацию, entityDependsPath, размеры 120×40 и 80×24 и пустой результат. Дополнительно исправлен race-баг BUG-01MAWEERSD2JRQMKS5WNPGQKF5 (коммит 7aba700): порог memory-теста стабилизирован. Проверки go test ./..., go test -race ./..., go vet ./..., go build . и localetl validate прошли.'
created_at: 2026-12-27T09:43:29.074256717Z
updated_at: 2026-12-27T19:11:24.484894829Z
completed_at: 2026-12-27T19:11:06.005801588Z
reopened_at: null
deleted_at: null
---

Справочник примитивов в TUI: имя, сигнатура, типы аргументов и результата, описание, пример вызова; поиск и фильтрация по справочнику. Часть истории STO-01MARJ6ZJZ4GWB84NS6JBMH5NC.
