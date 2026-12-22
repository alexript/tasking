---
schema: 1
id: TSK-01MA4RAAZ9JDHXK42H08G6H9RA
kind: task
title: Основные параметры scenario
priority: 500
parent: STO-01MA4R6G8CF3NTA1KFR6D51WTA
result: |-
    Реализовано (коммит c695cbe): форма основных параметров scenario.

    1) Форма (internal/tui/scenario_form.go, ScenarioForm): поля id, version, title, goal (TextArea), max_steps. В режиме редактирования id read-only (стабилен, файл соответствует ID); version и max_steps редактируемы. Create генерирует стабильный ID и строит форму из шаблона ux.ScenarioTemplate (fixture-пример и один критерий переносятся в форму); Ctrl+D дублирует параметры вместе с fixture и success_criteria под новым ID.

    2) Валидация при сохранении: положительная версия (error.scenario_version_invalid), max_steps — целое 1..1000 (error.scenario_max_steps_invalid), непустая цель (error.scenario_goal_required), допустимый ID. Несовместимые изменения (удаление/правка существующих сущностей fixture или критериев без повышения версии) отклоняются существующим service-гейтом, ошибка выводится в форму.

    3) Хирургическое сохранение (ux.UpdateScenarioFields, internal/ux/scenario_fields.go): редактирование существующего сценария переписывает ТОЛЬКО строки верхнего уровня version, title, goal, max_steps; блоки fixture и success_criteria сохраняются байт-в-байт (проверено тестом: 2-пробельные списки и порядок строк не меняются). Многострочная цель записывается литеральным блоком (|-), значения экранируются через yaml-скаляр (title с «:»/«#» → single-quoted). Отсутствующий title вставляется после version, пустой — строка удаляется. Создание нового сценария пишет полный YAML через ux.MarshalScenario.

    4) Preview (Ctrl+P): цель, сводка fixture (число сущностей и версия: tui.scenario_preview_fixture) и число критериев (tui.scenario_preview_criteria); предупреждение (tui.scenario_steps_warning), когда max_steps меньше суммы сущностей fixture и критериев — «достаточный лимит» проверяется и surfaced как предупреждение, доменное ограничение 1..1000 остаётся блокирующим.

    5) Интеграция: браузер UX-ресурсов открывает scenario в форме (Enter), Insert создаёт сценарий через форму; остальные типы — как раньше. ux.MarshalScenario добавлен рядом с MarshalPersona.

    6) Локализация: 13 новых ключей (tui.scenario, tui.scenario_create, tui.scenario_id, tui.scenario_version, tui.scenario_goal, tui.scenario_max_steps, tui.scenario_goal_heading, tui.scenario_preview_fixture, tui.scenario_preview_criteria, tui.scenario_steps_warning, error.scenario_goal_required, error.scenario_version_invalid, error.scenario_max_steps_invalid) во всех 9 локалях через localetl; validate/missing чисты (445 ключей).

    Тесты: ux (UpdateScenarioFields: хирургическое сохранение fixture/criteria байт-в-байт, вставка/удаление title после version, экранирование значений, многострочная цель литеральным блоком с round-trip, ошибка при отсутствии верхнеуровневых полей), tui (редактирование с сохранением несвязанных блоков и перечитыванием; create/duplicate/валидации version/max_steps/goal; preview с целью, сводкой fixture, числом критериев и предупреждением о лимите; интеграция браузера Enter/Insert). Проверки: gofmt, go test ./..., go test -race (tui, ux), go vet, go build, покрытие 83.6%. PLAN-документ и README дополнены.
created_at: 2026-12-18T14:18:55.849063008Z
updated_at: 2026-12-22T13:50:46.592449181Z
completed_at: 2026-12-22T13:50:46.592449181Z
reopened_at: null
deleted_at: null
---

Реализовать форму `id`, `version`, `title`, `goal`, `max_steps` с созданием, дублированием и стабильным ID. Проверять положительные version/max_steps и достаточный лимит для сценария; Preview показывает цель, fixture summary и число criteria, а Save сохраняет текущие YAML без не связанных с изменением перестановок.
