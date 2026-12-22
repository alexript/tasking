---
schema: 1
id: TSK-01MA4R9CH4RS7597MDE1EPNRMT
kind: task
title: Форма создания и редактирования persona
priority: 500
parent: STO-01MA4R6G6V2RQD16TE73B8CH06
result: |-
    Реализовано (коммит 060a8b6): структурированная форма создания и редактирования persona.

    1) Форма (internal/tui/persona_form.go, PersonaForm): поля схемы persona — id, version, name, description (TextArea), experience (TextArea). В режиме редактирования id read-only (ID стабилен после создания), version read-only и всегда поддерживаемая схема версия (1); в режиме создания id предзаполнен сгенерированным стабильным ID и доступен для правки, имя файла соответствует ID (.tasking/ux/personas/<id>.yaml). description поддерживает профессиональную роль и ожидания как свободный текст. Existing goals сохраняются при сохранении неизменными (их редактор — отдельная задача), пустые поля не пишутся в YAML (omitempty).

    2) Валидация: пустое имя и неверный формат ID дают локализованные ошибки (error.persona_name_required, error.persona_id_invalid во всех 9 локалях); конфликт существующего файла при создании отклоняется CAS-записью через общий service (CreateUXResource/WriteUXResources с expected_version).

    3) Preview (Ctrl+P): итоговая персона как Markdown без YAML-шума — имя, описание, опыт (Experience) и список целей (Goals), рендер через renderMarkdown; Esc/Ctrl+P возвращает к форме.

    4) Дублирование (Ctrl+D): открывает форму создания с копией текущих полей и goals и новым сгенерированным ID; исходная персона не меняется до сохранения копии.

    5) Интеграция (internal/tui/ux_resources.go): Enter в браузере UX-ресурсов открывает persona в форме (остальные типы — в редакторе ресурсов), Insert открывает создание ресурса типа выбранной группы (persona — через форму создания). Esc возвращает в браузер/дерево. Добавлены ux.ValidResourceID и ux.MarshalPersona (детерминированный порядок полей, стиль согласован с PersonaTemplate/DuplicatePersonaYAML).

    6) Локализация: 10 новых ключей (tui.persona, tui.persona_create, tui.persona_id, tui.persona_version, tui.persona_name, tui.persona_experience_label, tui.persona_experience_heading, tui.persona_goals_heading, error.persona_name_required, error.persona_id_invalid) во всех 9 локалях через localetl; validate/missing чисты (414 ключей).

    7) Демо: исправлен предзаписанный дефект docs/demo.tape — перед вторым Hide TUI не завершался, и shell-команды подготовки UX-фикстур печатались в работающий TUI, из-за чего фикстуры не создавались и U-браузер в GIF всегда был пустым (теперь перед Hide выполняется q, после Show TUI перезапускается); fixture-персона обогащена description/experience/goals; в демо добавлен сегмент формы персоны (Enter) и предпросмотра (Ctrl+P); docs/demo.gif перезаписан (vhs, 19.68s, фон Macchiato #212436, переходы подтверждены фреймами и логом клавиш). Гайд записи (DOC-01MACMTC2EVX946GVP2N1EW914) дополнен описанием сегмента.

    Тесты: persona_form_test.go — создание со стабильным ID/файлом по ID, правка с сохранением goals, валидация имени/ID/дубликата, дублирование с сохранением исходника, предпросмотр без YAML-шума, интеграция браузера (Enter/Insert). Обновлены браузерные тесты под новую семантику OpenSelected. Проверки: gofmt, go test ./..., go test -race ./..., go vet, go build; покрытие 84.0%. Флейк TestUXDriverDescriptionResizeKeepsControlsUsable под параллельной нагрузкой подтверждён в изоляции. README и PLAN-документ (§6.5) дополнены.
created_at: 2026-12-18T14:18:24.676814126Z
updated_at: 2026-12-22T12:50:35.63026394Z
completed_at: 2026-12-22T12:50:35.63026394Z
reopened_at: null
deleted_at: null
---

Реализовать поля `id`, `version`, `name`, `description`, `experience` по действующей схеме, создание с нуля и дублирование существующей персоны. ID после создания стабилен, имя файла соответствует ID, description поддерживает профессиональную роль и ожидания; Preview показывает итоговую персону без YAML-шума.
