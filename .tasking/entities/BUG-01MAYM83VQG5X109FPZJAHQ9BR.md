---
schema: 1
id: BUG-01MAYM83VQG5X109FPZJAHQ9BR
kind: bug
title: 'Форма просмотра документов: клавиатурная навигация не работает'
priority: 20
parent: TSK-01MA287TPKV6EGYMJTA8WYN69T
result: |-
    Исправлено. Клавиатурная навигация документов восстановлена, решения по всем пунктам зафиксированы ниже.

    ## Решения (зафиксированы по требованию задачи)

    1. Tab/Backtab в списке: перехват на уровне Layout ДО List (по образу internal/tui/regressions.go:145-159) — tview.List больше не тратит Tab/Backtab на движение выделения. Wrap-around движения выделения стрелками Up/Down остался tview-дефолтом без изменений.
    2. Подсказки: единый механизм ScreenBindings (ActionRegistry.RegisterScreenBindings) для страниц documents/document — подсказки показывает общая Status-полоса: на списке «Tab preview · Backtab list · Enter open · Esc close», в полном просмотре «Up/Down/PgUp/PgDn/Home/End scroll · Esc close». Локальный Footer экрана документов удалён (Status — единственный источник, «двух противоречащих источников» нет; полномасштабная контекстность остальных экранов остаётся в TSK-01MAXWCY8CS87B6ZSFNQY50EDR). Новые l10n-ключи action.focus_preview/action.focus_list/action.scroll добавлены через localetl во все 9 локалей, localetl validate зелёный; подписи Enter/Esc переиспользуют action.open/action.close.
    3. Полный просмотр: Esc — единственный выход (вернуться к списку); Tab в полном просмотре решён ИНЕРТНЫМ и в подсказках не упоминается (реклама дублирующего выхода не нужна); прокрутка j/k/g/G работает как раньше, но сознательно не рекламируется. Страница document осталась одной панелью без отдельного футера — подсказки берутся из Status.
    4. q: решено «игнорируется» — только на страницах documents/document (navigation.go: чтение не должно гибнуть от случайной буквы). На остальных не-main страницах прежнее поведение q-quit сохранено: контрактный тест TestDiagnosticsQuitRealEventLoop вскрыл, что q-выход с diagnostics — ожидаемое поведение, и глобальное удаление ломало его (первая итерация изменения была сужена). Выход с документов: Esc → main → q, либо Ctrl+C везде.
    5. Стоимость: ScreenBindings — статические записи в реестре, проверка Available() — сравнение строки режима; лишней работы на Select нет.

    ## Изменения

    - internal/tui/documents.go: ScreenBindings (document.focus.preview/list, document.open, document.scroll, document.close), Tab/Backtab-перехват фокуса List↔Preview, удалён локальный Footer.
    - internal/tui/navigation.go: q инертен только на documents/document.
    - internal/tui/documents_test.go: TestDocumentsTabFocusesPreviewAndScrolls (фокус, скролл превью, подсказки на 120×40 и 80×24, Esc закрывает), TestDocumentViewerShowsRealHintsAndKeepsLettersInert (Enter через InputHandler, реальные подсказки, q инертен на document и documents).
    - internal/l10n/locales/*/messages.yml: три новых ключа во всех 9 локалях.
    - docs/data-model.md, docs/keyboard-controls.md, .tasking/ux/scenarios/documents-markdown-view.yaml (version 2).

    ## Проверки (финальные)

    - go test ./... — зелёный; go test -race ./... — зелёный; go vet ./... и go build . — ок.
    - Coverage: total 84.8% при минимуме 60% (scripts/check-coverage.sh зелёный; internal/tui 85.4%).
    - UX: scenario documents-markdown-view повышен до version 2, свежий finished-прогон RPT-01MB0BPKSFM190A7MGJJRE1348 (goal_achieved=true, 14/14 критериев, 48 шагов), baseline documents-markdown-view сохранён через tasking_ux_save_baseline (server_stale=false после пересборки ~/go/bin/tasking и перезапуска MCP-процесса). Tape/GIF не менялись: ни одна *.tape не показывает экран документов (проверено по docs/images).
    - tcell.SimulationScreen 120×40 и 80×24 покрыты новыми тестами и UX-сессией: Tab ходит список↔предпросмотр, фокусные стрелки/страницы скроллят предпросмотр; в полном просмотре стрелки скроллят; q на documents и document не завершает приложение; Esc и Enter работают как раньше.

    ## Попутные находки (feedback loop)

    - BUG-01MB0C599W5YERD9AZQXWB85X9 — пользовательские epic-группы из XDG state протекают в изолированные UX-проекты (фантомные «Research renamed renamed»/«Research» в дереве свежих сессий; причина — internal/state/groups_store.go читает пользовательский XDG state, драйвер изолирует только корень проекта; подтверждено содержимым ~/.local/state/tasking/groups).
    - 2 rule-находки help_unavailable_at_narrow_width в отчёте UX-сессии (на экранах документов недоступна подсказка `?`) — закрытие в рамках TSK-01MAXWCY8CS87B6ZSFNQY50EDR.
created_at: 2026-12-28T15:28:03.959693864Z
updated_at: 2026-12-29T07:53:06.219897642Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение (оператор, 2026-12-28)

В форме просмотра документов сущности (экран «Связанные документы», клавиша `o`) невозможна навигация клавиатурой.

## Проверка по коду и tcell.SimulationScreen (2026-12-28)

Что работает (probe на 120×40, сценарий: `o` → список → Enter → полный просмотр):

- в списке: Up/Down/Home/End/PgUp/PgDn двигают выделение; Enter открывает документ;
- в полном просмотре: Up/Down/PgUp/PgDn/Home/End и g/G/j/k скроллят; Esc возвращает к списку.

Что не работает или вводит в заблуждение:

1. **Tab/Backtab не переключают фокус между списком и предпросмотром** — правая панель предпросмотра недостижима с клавиатуры, её нельзя проскроллить отдельно; длинный документ в предпросмотре виден только с начала. Причина: tview.List потребляет Tab/Backtab как движение выделения (tview v0.42.0 list.go:624-627, wrapAround=true по умолчанию — Tab с последнего элемента перескакивает на первый), а у DocumentsScreen нет собственной логики переключения фокуса (internal/tui/documents.go:48-54 обрабатывает только Esc). На других двухпанельных экранах механизм есть (internal/tui/regressions.go:145-159; задача TSK-01MAY0N7C36QTZD9H4JYAX4KZ6 для экрана готовой работы).
2. **В полном просмотре документа нет своей строки подсказок**: страница «document» заменяет Layout одной панелью (documents.go:127-131), а глобальная Status продолжает показывать подсказки главного экрана («o Documents», «q Quit» и т.п.), которые на этой странице мертвы — handleKey на не-main страницах зарегистрированные действия не обрабатывает (internal/tui/navigation.go:122-143); контекстность подсказок — открытая задача TSK-01MAXWCY8CS87B6ZSFNQY50EDR.
3. **Нажатие `q` при чтении закрывает всё приложение** (navigation.go:128-134: на не-main странице `q` при фокусе не на текстовом вводе вызывает Application.Stop), а не документ или экран — чтение легко потерять одной буквой.
4. **Tab в полном просмотре поглощается TextView без действия** (tview textview.go:1327-1333: done-колбэк не задан), единственный выход — Esc, о чём нигде не сообщается.

## Требуемое поведение

- Tab/Backtab переключают фокус между списком и предпросмотром в обе стороны; когда фокус в предпросмотре, Up/Down/PgUp/PgDn/Home/End скроллят его; Enter в списке открывает документ, Esc закрывает экран — текущее поведение списка и открытие не регрессируют.
- В полном просмотре показать подсказки реальных клавиш (прокрутка стрелками/страницами, Esc к списку, Tab к списку — состав решить и зафиксировать), согласовать с задачей контекстных подсказок TSK-01MAXWCY8CS87B6ZSFNQY50EDR, чтобы не осталось двух противоречащих источников подсказок.
- Буквенные клавиши на страницах documents/document не закрывают приложение: `q` либо игнорируется, либо служит закрытию документа/экрана — решение зафиксировать в result; изменение в navigation.go согласовать с другими не-main страницами (search, regressions, ready).
- Решение по Tab/Backtab в списке (перехват на уровне Layout до List, как в regressions.go, или иное) и по wrap-around зафиксировать в result.

## Проверки

- tcell.SimulationScreen 120×40 и 80×24: Tab ходит список↔предпросмотр, фокусные стрелки/страницы скроллят предпросмотр; в полном просмотре стрелки скроллят, подсказка соответствует реально работающим клавишам; `q` на documents и document не завершает приложение; Esc и Enter работают как раньше.
- Существующие тесты documents (internal/tui/documents_test.go, mouse_selection_test.go) и UX-сценарий documents-markdown-view не регрессируют; при изменении наблюдаемого вида подсказок — success criteria повысить версии, baselines обновить из свежих finished-прогонов, затронутые tape/GIF перезаписать по правилам AGENTS.md.
- Стандартные: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage ≥ 60%.

## Влияние

Высокое для чтения: документы (включая план продукта DOC-01MAC8TJ9VF5KXW9BJE899823Z) полноценно читаются только через полный просмотр, предпросмотр обрезан без признаков продолжения, Tab мёртв, показанные подсказки мертвы, а `q` при чтении закрывает приложение; данные не теряются.
