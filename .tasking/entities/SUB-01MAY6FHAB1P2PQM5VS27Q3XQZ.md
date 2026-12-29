---
schema: 1
id: SUB-01MAY6FHAB1P2PQM5VS27Q3XQZ
kind: subtask
title: Локализация, документация и UX ReadyScreen
priority: 30
parent: TSK-01MAY0N7C36QTZD9H4JYAX4KZ6
depends_on:
    - SUB-01MAY6FHAB1P2PQM5VRZSP543R
result: |-
    Готово (коммит 869f781 «ready screen: hint Tab focus in footer and fix Tab after mouse click»).

    1) Локализация: новый ключ tui.ready_footer (« Enter open · Tab focus · Esc close ») добавлен через localetl во все 9 локалей с переводами; localetl validate зелёный (9 локалей, 856 ключей). Общую строку tui.enter_open_esc_close менять было нельзя: она показывает футеры logic-списка (Tab там переключает буферы только в редакторе) и search; отдельный ключ по паттерну tui.<screen>_footer.

    2) Код: ReadyScreen использует tui.ready_footer. По ходу UX-прогона обнаружен и исправлен баг фичи TSK-01MAY0N7C36QTZD9H4JYAX4KZ6 (585c335): первое Tab после клика мышью по списку не переключало фокус — tview-обработчик мыши ставит фокус на встроенный *tview.Table (table.go:1699 setFocus(t)), а capture сравнивал GetFocus() с обёрткой *readyTable, попадал в else-ветку и повторно фокусировал таблицу. Исправлено сравнением screen.Table.HasFocus() (общий бокс); регрессионный тест TestReadyTabAfterMouseClick прокидывает setFocus через настоящий колбэк диспетчеризации. На UX-сеансе на исправленном бинарнике Tab после клика и Backtab работают (шаги 4-5 прогона RPT-01MB0J2NYRGFW0KEF66Z7R3X07).

    3) UX baseline: ready-work-ranking перезаписан tasking_ux_save_baseline из свежего finished-прогона RPT-01MB0J2NYRGFW0KEF66Z7R3X07 (persona newcomer, en-US, 120×40, 10 шагов, 10/10 критериев, end_reason finished); server_stale=false проверен перед сохранением; tasking_ux_replay (RPT-01MB0J4QMGSZEZMM3KET2X98C6) и tasking_ux_compare — без regressed/new, delta 0. Сценарий не менялся: критерии не проверяют текст футера.

    4) Документация и записи: docs/keyboard-controls.md дополнен (Tab/Backtab фокус, прокрутка Details, скроллбары по настройке scrollbars); navigation.tape демонстрирует Tab/Shift+Tab на ReadyScreen; navigation.gif и demo.gif перезаписаны vhs v2 (важно: запускать vhs из корня репозитория — Output в tape относительный; при запуске из docs/images vhs писал в docs/images/docs/images/, каталог-мусор удалён).

    5) Проверки: gofmt чист; go test ./... зелёный; go test -race ./internal/tui ./internal/ux ./internal/mcpserver зелёный; go vet ./... и go build . чистые; покрытие 84.9% (порог 60%).

    6) Зафиксировано в Tasking по правилам AGENTS.md: BUG-01MB0J1WKWPXSYDVGZJGK45VNT — UX-сеанс молча завершается по idle-таймауту (5 мин), observe после этого теряется без report_id (возник при анализе между действиями); TSK-01MB0JJDXG875MG2X00JSRDJR4 — перезаписать устаревший baseline ready-work-empty-refresh (не обновлялся с 27.12, пропустил изменения 585c335 и футер).
created_at: 2026-12-28T11:27:27.051738236Z
updated_at: 2026-12-29T09:53:22.881959709Z
completed_at: 2026-12-29T09:53:22.881959709Z
reopened_at: null
deleted_at: null
---

Обновить footer через localetl во всех локалях, docs/keyboard-controls.md и затронутые tape/GIF; обновить ready-work-ranking scenario только при необходимости и его baseline из fresh finished run через tasking_ux_save_baseline, проверить replay/compare.

<!-- tasking-decompose:fingerprint=d01bfe1c22cb7b413d3d322fd0d26e82ea5605af2c5ab23b959fb43eb43ecd7a:index=1 -->
