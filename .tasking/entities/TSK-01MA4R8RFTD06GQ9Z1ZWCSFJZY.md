---
schema: 1
id: TSK-01MA4R8RFTD06GQ9Z1ZWCSFJZY
kind: task
title: Проверка и применение UX-skill
priority: 500
parent: STO-01MA4R6G48V93BJT7CBS2VRNBM
result: |-
    Реализовано (коммит 25bef3c): проверка и применение UX-skill при сохранении.

    1) Парсер skill (internal/ux/skill.go): ParseSkill разбирает SKILL.md по контракту проектного skill loader — YAML front matter (name/description/whenToUse) + Markdown-инструкции; незакрытый front matter трактуется как инструкции без ошибок, сломанный YAML front matter даёт ошибку. SkillLinks извлекает относительные цели inline Markdown-ссылок (dedup, path.Clean, снятие #fragment, отсечение схем http/mailto/протокол-относительных).

    2) Валидация содержимого (internal/ux/diagnostics.go): для SKILL.md добавлены проблемы front matter — сломанный YAML = blocking error; отсутствующий front matter, пустые name/description = warning. Пустой SKILL.md и бинарное содержимое остались блокирующими (по план-документу), секреты — предупреждениями.

    3) Service-слой (internal/service/ux_skill.go): SkillWriteIssues — структура каталога skill (наличие/читаемость/разбор SKILL.md с диска при сохранении другого файла) и разрешение относительных ссылок действующего SKILL.md; цель, совпадающая с сохраняемым файлом, считается разрешённой; ссылки за пределами каталога/на отсутствующие файлы/symlink — предупреждения. validateSkillWrites подключён к writeUXResources: пустой SKILL.md и сломанный front matter при записи SKILL.md блокируются через любой интерфейс. LoadSkill — чтение SKILL.md каталога с traversal/symlink-защитой и разбор front matter (контракт загрузчика).

    4) TUI (internal/tui/resources.go): save() для skill-ресурсов объединяет per-file issues со структурными (dedup), блокирующие отклоняют сохранение с панелью Issues; после чистого сохранения (без предупреждений, не архив) выполняется smoke-проверка LoadSkill — успех показывает статус «Saved; project skill loads: <name>» (новый ключ tui.resource_skill_loaded во всех 9 локалях через localetl, validate OK), сбой — ошибку; предупреждения сохраняют статус «Saved with warnings».

    5) Diff/rollback через версии: сохранение пишет новую версию с CAS по expected_version, Ctrl+S показывает diff сохранённой/текущей версии, Esc откатывает (существующий механизм, проверен тестами); session-семантика подтверждена: правка SKILL.md во время активного сеанса не трогает сеанс, новый запуск читает обновлённую версию (расширен TestUXSessionDefinitionsPinnedWhileEditorsWrite проверкой ReadUXResource после записи).

    Тесты: ux (ParseSkill/SkillLinks/front matter), service (ссылки, отсутствующий/пустой/бинарный/сломанный SKILL.md, блокировки записи, LoadSkill, версии для новых запусков, traversal/symlink), tui (валидация + smoke, skill-файл без SKILL.md). Проверки: gofmt, go test ./..., go test -race ./..., go vet, go build, покрытие 84.0% (SkillWriteIssues 100%, ParseSkill/SkillLinks 100%, LoadSkill 87.5%). Флейк TestUXDriverDescriptionResizeKeepsControlsUsable при параллельном прогоне проходит в изоляции. Документация: PLAN-документ §6.5 расширен, README дополнен.
created_at: 2026-12-18T14:18:04.154471688Z
updated_at: 2026-12-22T12:11:51.822338851Z
completed_at: 2026-12-22T12:11:51.822338851Z
reopened_at: null
deleted_at: null
---

Перед сохранением проверять наличие SKILL.md, читаемость и структуру skill, относительные ссылки и отсутствие пустого содержимого. После Save новый исследовательский запуск получает обновлённые инструкции, активный агент продолжает со своей версией; предусмотреть diff/rollback через новую версию и smoke-проверку проектным skill loader.
