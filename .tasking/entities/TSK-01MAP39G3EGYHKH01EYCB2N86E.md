---
schema: 1
id: TSK-01MAP39G3EGYHKH01EYCB2N86E
kind: task
title: Обновить AGENTS.md и recording-гайд под мультизаписную структуру
priority: 20
parent: STO-01MAP372EFYN7X1JCNWK30K96K
depends_on:
    - TSK-01MAP38JGBS8PH43TMGP34BPAN
    - TSK-01MAP38K3Z5JZ0Y6VN8A3JTYEA
    - TSK-01MAP38KQ7SJ5SW53MEBH9DH2Q
    - TSK-01MAP38MGYRQA4EB335P312WKN
    - TSK-01MAP39FGJTHYE7523FM903KQM
    - TSK-01MAP39FT5X1YWDVEW62BQE191
result: 'Сделано. AGENTS.md (commit 71a9e8f): раздел «Interface demo GIF» переписан под мультизаписную структуру — demo.gif как минимальное первое впечатление, тематические записи docs/images/<name>.tape → <name>.gif в соответствующих главах docs (navigation → keyboard-controls.md, settings → configuration.md, entity-lifecycle/regression-plans/ux-resources → features.md), при изменении интерфейса обновляются все затронутые записи. Recording-гайд DOC-01MACMTC2EVX946GVP2N1EW914 переработан (через tasking_document_update, закоммичен сервером): таблица записей и размещения, пошаговая инструкция записи тематической tape (шаблон из существующей tape, свежий бинарник в ~/bin, фикстуры в Hide, детерминизм фильтров, проверка фокуса), обобщённая проверка результата с пунктом сверки ссылок, новые строки в таблице проблем (старый бинарник из go/bin, относительные пути cp, фокус фильтра браузера ресурсов). Ссылки сверены: все 6 tape имеют Output на существующий GIF (проверено скриптом), все упомянутые в README.md/docs gif существуют, устаревших ссылок нет.'
created_at: 2026-12-25T07:57:48.014986011Z
updated_at: 2026-12-26T18:41:13.043758852Z
completed_at: 2026-12-26T18:41:13.043758852Z
reopened_at: null
deleted_at: null
---

## Что сделать

После того как все tape-файлы созданы и gif перегенерированы:

- Обновить раздел «Interface demo GIF» в AGENTS.md: demo.gif — минимальное первое впечатление; тематические записи docs/images/<name>.tape → <name>.gif встраиваются в соответствующие главы docs; при изменении интерфейса обновляются затронутые записи.
- Обновить recording-гайд DOC-01MACMTC2EVX946GVP2N1EW914 (linked document под эпиком «Улучшение интерфейса»): пошаговая инструкция по записи нескольких тематических tape, типовые подводные камни, проверка ссылок в главах.
- Проверить, что README.md и затронутые главы docs ссылаются на существующие gif, а устаревшие ссылки отсутствуют.

## Проверки

Все *.tape проигрываются vhs без сбоев; все ссылки на gif из markdown валидны; AGENTS.md и recording-гайд описывают актуальную структуру записей.
