---
schema: 1
id: SUB-01MB3CJDB1NKZ7B04TKBD5GK3J
kind: subtask
title: Docs, tape/GIF и UX baselines контраста тем
priority: 60
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
depends_on:
    - SUB-01MB3CJDB1NKZ7B04TK6C5EGEN
    - SUB-01MB3CJDB1NKZ7B04TK9BCHRSY
result: |-
    Выполнены обновление документации контраста для авторов пользовательских тем, проверка tape/GIF и прогон/обновление UX baselines контраста. Коммит документации: `4bc462d` (`docs(configuration): document enforced custom theme contrast rules`); baseline `change-theme` закоммичен серверным коммитом `ef65d56` (`tasking: ux.save_baseline 2 resources`). Рабочее дерево чистое, `tasking_validate` → `valid: true`, сервер нестейлый (`server_stale=false` — бинарники `/home/alexript/go/bin/tasking` и `/home/alexript/bin/tasking` пересобраны, MCP перезапущен после коммита).

    1. Документация `docs/configuration.md` (раздел `Color themes`):
    - Заменён мягкий совет «target a WCAG contrast ratio» на точное описание обязательной проверки при загрузке:
      - Порог WCAG 2.1 **4.5:1** (`minTextContrastRatio = 4.5`, расчёт из относительной яркости sRGB — та же функция и тот же список пар, что в `TestBuiltinControlContrast`).
      - Проверка в `loadFile` выполняется **после применения всех YAML-переопределений на `default`**: все опущенные поля наследуются от `default` и тоже проверяются на фонах темы. Уточнено, что пара `text/secondary` проверяет поле `secondary-text` (не `contrast-secondary-text`).
      - Полная таблица всех **16 фактических пар** `textContrastPairs`: имя пары в диагностике, точное поле YAML цвета переднего плана, точное поле YAML цвета фона (сверены с `yaml:` тегами `fileTheme` в `internal/theme/load.go` и `internal/theme/contrast.go`) и где пара используется.
      - Дедупликация провалов по неупорядоченной hex-паре (`min`/`max` от `Color.Hex()`) с сохранением первого имени роли в порядке списка; только пары `< 4.5`. Точный формат элемента `<pair>: fg=#rrggbb on bg=#rrggbb ratio=X.XX (need >=4.5)` и общей строки ошибки `theme <name> (<path>) low contrast text pairs: <first>; <second>; ...` (проверен по коду `load.go:119`).
      - Точное поведение при ошибке загрузки (проверено по `load.go` и `app.go`): `LoadCustom` прерывает всю загрузку на ошибке файла и НЕ возвращает частичный реестр — при старте интерактивного TUI (`NewWithOptions`) приложение не падает, берёт реестр `theme.Builtins()` и тему `default`, а в строку статуса выводит точную ошибку загрузки (ни одна пользовательская тема из неудачной загрузки в селекторе не появляется до исправления YAML и перезапуска). Отдельно пояснено отличие от ошибки неизвестного имени `theme` в конфиге (fallback на `default` внутри встроенного реестра) и от поведения UX-фикстур (`load UX fixture themes: ...` — UX-сессия с проваленной фикстурной темой не стартует на подменённой палитре, а возвращает ошибку).
      - Добавлена краткая сводка, что подсветка Markdown-блоков кода также строится из семантических цветов темы с порогом >= 4.5 на `contrast-background` (а не фиксированных внешних monokai/pygments).

    2. Tape / GIF и цветность:
    - Сопоставлены коммиты `.tape` и `.gif` с изменениями палитры/контраста: все 7 GIF записаны ПОСЛЕ изменения встроенной палитры `5979c20` (15:17) — `navigation`/`ux-resources` (`9e0fd66`, 16:42), `demo`/`entity-lifecycle`/`settings` (`e383077`, 18:16), `regression-plans` (`804b7be`, 20:20), `logic` (`28e49e6`, 23:09). Каждый `.tape` последний раз менялся до или вместе со своим `.gif`. Загрузка невалидных пользовательских тем с пониженным контрастом (`98d3dc4`) на отображение штатных/валидных тем не влияет: `settings.tape` и `demo.tape` используют валидные темы, новые поля YAML темы не добавлялись, раскладка и опции тем не менялись. Перезапись GIF не потребовалась.
    - Объективная проверка цветных кадров уже выполнена на этих файлах через PIL (каждый GIF 544–1575 кадров, цветные кадры catppuccin-macchiato присутствуют во всех; нулевая цветность только на стартовом shell-промпте до `unset NO_COLOR` в tape) и визуально через `ReadMediaFile` (кадр `settings.gif` с открытым `Theme: Catppuccin...` в цветной палитре macchiato — акценты фиолетового/голубого/жёлтого видны; в tape явно есть `unset NO_COLOR`, а `vhs` вызывался с `env -u NO_COLOR`).

    3. UX-сценарии и baselines (на нестейлом MCP `server_stale=false`, без `allow_stale_server`):
    - Сценарии, напрямую проверяющие темы/отображение настроек: `change-theme` и `settings-display` (оба на `scenario_version` актуального YAML — `change-theme` версия 4 с фикстурным Ocean, проходящим новую проверку контраста). Дополнительно все 10 смежных форм сценариев уже были прогнаны в предыдущей задаче и проходили replay/compare без регрессий.
    - `change-theme` обновлён из **свежей интерактивной сессии** (`tasking_ux_start` → `tasking_ux_action` → `tasking_ux_finish`, без сохранения replay-отчёта и без `allow_replay_report` — согласно нашей политике `save_baseline`): новый `source_report_id = report.id = RPT-01MB4CHSZP0WX104DJC7E1VZ3R`, `replay_of_report_id` отсутствует, 45 шагов, `goal_achieved=true` (вычислено сервером), все **21/21** критериев `achieved=true`, `scenario_version=4`. Replay нового baseline `RPT-01MB4CHXJNWBV2VW0YBTQAD2M0`: `goal=true`, `source_goal=true`, все критерии `same`; `tasking_ux_compare` между fresh и replay: `regressed=[]`, `new=[]`, `incompatibilities=[]`.
    - `settings-display` не требовал перезаписи (сравнение цветовых hex-тегов в снимках baseline и текущего replay дало пустые различия, критерии все совпадают): проверен повторно — replay `RPT-01MB4CJ0ADQE5M12TXZS9JHP2E` (`goal=true`, критерии `same`), `tasking_ux_compare` с `RPT-01MB3QBQWGKNXAQ2JS1TMF822S`: `regressed=[]`, `new=[]`.

    4. Стандартные проверки (явно выполнены после всех правок на этом дереве): `go vet ./...` — зелёный, `go test ./...` — `OK` (без падений), `go test -race ./...` — `OK` (без падений), `go build .` — успешно (бинарник удалён), `go test -covermode=atomic -coverprofile=coverage.out ./...` + `scripts/check-coverage.sh` — порог пройден, общее покрытие **86.2%** (>= 60%). `coverage.out` и `./tasking` удалены, `git status --short` пуст.
created_at: 2026-12-30T11:50:04.897945883Z
updated_at: 2026-12-30T21:17:02.522056919Z
completed_at: 2026-12-30T21:17:02.522056919Z
reopened_at: null
deleted_at: null
---

Обновить docs/configuration.md: правила контраста (порог 4.5:1, фактические пары текста и фона, поведение диагностики при загрузке пользовательской темы) для авторов кастомных тем. Сверить и при изменении отображения обновить затронутые *.tape/GIF (в т.ч. settings/change-theme и demo при необходимости; снимать цветные кадры с учётом NO_COLOR окружения — env -u NO_COLOR и объективная проверка наличия цветных пикселей кадра). Прогнать затронутые UX-сценарии (особенно change-theme) на свежем нестейлом MCP (проверить tasking_server_info и пересобрать/перезапустить MCP по AGENTS.md) и сохранить только затронутые baselines через tasking_ux_save_baseline из fresh finished runs, выполнить compare. Стандартные test/race/vet/build и coverage ≥60%.

<!-- tasking-decompose:fingerprint=e7a9b6b2ddbf0df7645f00e6e70b90d638fb80284e52358d05468ea02c2588ca:index=4 -->
