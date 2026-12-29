---
schema: 1
id: SUB-01MB08SB2B6Q9TVHQQXTWB5T9T
kind: subtask
title: Кэш Markdown-рендера, дерева и подсказок TUI
priority: 30
parent: TSK-01MAZZMPXN3XWVZF9K950MYBQT
depends_on:
    - SUB-01MB08SB2B6Q9TVHQQXNND59CN
result: |-
    ## Реализация (коммит f825732)

    **1. Кэш Markdown-рендера** — internal/tui/markdown_cache.go: LRU на 128 записей с ключом {themeSignature, width, content}. Вывод renderMarkdown — чистая функция от (контент, ширина, тема), поэтому ключ по содержимому сам покрывает требование «содержимое+версия сущности»: любое изменение сущности меняет контент → промах кэша; resize меняет width; смена темы — сигнатуру. themeSignature (используется и деревом) строится из 9 фактических цветов рендера (Primary/Secondary/Graphics/Accent/Muted/Highlight/Error/PrimitiveBackground/ContrastBackground) + профиль светлоты фона — чувствителен к любому изменению темы, включая загрузку кастомной.

    **2. Переиспользование glamour-рендерера** — пул по ключу (тема, ширина), ёмкость 16; ansi.StyleConfig строится один раз на ключ. Проверено по исходникам glamour v1.0.1: TermRenderer.RenderBytes конвертирует через tr.md.Convert в свежий буфер — последовательное переиспользование безопасно; конкурентный доступ сериализован мьютексом кэша. Ошибки создания рендерера не кэшируются — фолбэк на tview.Escape как прежде.

    **3. Кэш дерева/групп** — internal/tui/tree_cache.go: refresh() сначала читает UserGroups и строит отпечаток (fnv-1a): Service.TreeFingerprint() (internal/service/fingerprint.go — хеш ID/ParentID/Kind/Title/Priority/CompletedAt/ReopenedAt/DeletedAt/DependsOn по всем сущностям; Description/Result/RelatedTo исключены сознательно) + активные группы/членства + l10n.Locale() + themeSignature. При совпадении с кэшем дерево НЕ перестраивается: сохраняются те же *tview.TreeNode (и вместе с ними scroll, expansion, columns TreeView); epicGroups переиспользуются; хвост выбора выделен в restoreSelection(). При изменении — rebuildTree() с ОДНИМ вызовом Service.Tree("") (раньше — два: в loadTreeGroups и в refresh); loadTreeGroups переписан на приём (listing, treeNodes). Fingerprint меняется при: смене заголовка, приоритета, завершении, удалении, скрытии, зависимостях, создании/переименовании/удалении групп и членств, смене темы и локали. Кэш хранится в App.treeCache и перезаписывается каждым rebuild.

    **4. Кэш ActionRegistry.HintsFor** — internal/tui/actions.go: на страницу хранится {generation, showIcons, булевы вердикты Available(), text}. Порядок вызова Available() сохранён дословно (глобальные — только для main, отсортированные по ID; экраны — по порядку регистрации с фильтром Pages/transient), строка переиспользуется только при неизменных generation (Register/RegisterScreenBindings/SetLabel/SetShowIcons инвалидируют), showIcons и всех вердиктах. Поведение идентично прежнему, включая скрытие legacy-биндингов на transient-оверлеях.

    ## Измерения (Xeon Gold 6240, до → после)
    - BenchmarkAppSelect: 4.2–5.2 ms/op → 15–80 µs/op (~60–300x): двойной renderMarkdown из Details теперь попадает в кэш.
    - BenchmarkAppRefresh (данные не менялись): ~91 ms → 0.4–1.2 ms.
    - BenchmarkAppRefreshRebuild (новый, кэш сбрасывается каждую итерацию): ~30 ms — полный ребилд подешевел против прежних ~91 ms за счёт однократного Service.Tree; путь сохранён для реальных изменений.
    - BenchmarkRenderMarkdown теперь замеряет steady-state (cache hit); добавлен BenchmarkRenderMarkdownUncached для пути промаха (рендерер всё равно из пула).

    ## Тесты
    - Новые: tree_cache_test.go (переиспользование при неизменных данных, ребилд при title/priority/complete/delete/теме/группах; маркеры состояния проверяются в Tree.columns), markdown_cache_test.go (эквивалентность cached/uncached, различение ширины и тем, ёмкость LRU и вытеснение, граница пула рендереров, стабильность сигнатуры темы), actions_cache_test.go (переиспользование и инвалидация по availability/label/icons/screen-binding, раздельный кэш по страницам), fingerprint_test.go (стабильность, нечувствительность к Description, чувствительность к priority/complete/delete).
    - Стандартные проверки: gofmt чисто, go test ./... (ok), go test -race ./... (ok), go vet ./... (чисто), go build . (ok), покрытие 84.9% ≥ 60% (scripts/check-coverage.sh пройден).

    ## Решения и оговорки
    - Наблюдаемое поведение интерфейса не изменилось (вывод кэшей байт-в-байт равен прежнему рендеру), поэтому tape/GIF и UX-baselines не трогались (правило AGENTS.md для behavior-preserving изменений).
    - Коммит кода: f825732 «cache markdown rendering, tree build and action hints in the TUI».
created_at: 2026-12-29T06:46:14.347439301Z
updated_at: 2026-12-29T09:16:13.095663259Z
completed_at: 2026-12-29T09:16:13.095663259Z
reopened_at: null
deleted_at: null
---

Кэш renderMarkdown по ключу (содержимое+версия сущности, ширина панели, тема/профиль светлоты) с иннвалидацией при изменении сущности, resize, смене темы и переиспользованием glamour-рендерера/стилей вместо создания на каждый вызов. Кэш дерева/групп и ActionRegistry.Hints(): перестраивать только при изменении набора, порядка узлов или доступности действий.

<!-- tasking-decompose:fingerprint=2726cf403095c1166332bbb9c9a7d1cfd0c8c731ec6d3f116741a94fc5d79152:index=3 -->
