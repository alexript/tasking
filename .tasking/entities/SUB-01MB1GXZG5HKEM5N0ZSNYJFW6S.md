---
schema: 1
id: SUB-01MB1GXZG5HKEM5N0ZSNYJFW6S
kind: subtask
title: Экспонировать UX controls форм регрессионных планов
priority: 40
parent: TSK-01MAY10R78ZFBDFHZZJAK0TZSN
depends_on:
    - SUB-01MB1GXZG5HKEM5N0ZSNAVBP0N
result: |-
    Выполнено в коммите 49e4ec5 (`feat(ux): expose regression plan and case form controls`).

    Добавленные controls (ux_controls.go):
    - `regression-plan-form`: `title` (input), `description` (text), `cases` (list, Label = локализованный Cases, Value = текущий выбранный пункт списка, Text = все строки кейсов для критериев), `save` и `cancel` (button, существующие saveButton/cancelButton формы).
    - `regression-case-form`: `title` (input), `preconditions`, `steps`, `expected` (text), `priority` (number), `enabled` (checkbox, Value true/false), `save` и `cancel` (Form.GetButton(0/1)).
    - Координаты берутся из `GetRect()` реальных виджетов после отрисовки; фокус контрола — `HasFocus()`, `captureUXSnapshot` нормализует единственный `FocusControlID`. Поля disabled/uxDisabled поддерживаются через существующий механизм `SetUXControlEnabled`.

    Видимость и геометрия:
    - `uxActiveViewport` дополнен для двух страниц: для плана регионы — inner rect Form и rect панели Cases (как для settings Form+ButtonBar), для редактора кейса — inner rect Form (поля и кнопки, ушедшие за пределы окна прокрутки формы, получают `Visible:false` до скролла к ним — проверено обходом Tab на 80×24).
    - Адаптеры открытой под ней страницы (`regression-plan-form`, пока сверху `regression-case-form`) и контролы `main.*` получают `Visible:false`, поэтому `ControlAtPoint` при hit-testing кликов выбирает только контролы передней страницы.

    Перепривязка кликов:
    - Найден и закрыт баг `BUG-01MB3BWKK2B8Z4CETF7JY4M6PM`: шаги, у которых `ControlID` уже был записан, replay раньше кликал в геометрический центр контрола (для списка кейсов — не в ту строку). `rebindRecordedAction` теперь пересчитывает относительное смещение клика внутри контрола по prev/current bounds (и сохраняет row-text matching для tree) и передаёт драйверу точные координаты; `SessionManager` заново прикрепляет `ControlID` к сохранённому шагу. Fallback при отсутствии контрола/Before и контракт `control_id` важнее stale-координат при прямом вызове `Perform` сохранены.

    Проверки:
    - `internal/tui/ux_regression_form_controls_test.go`: SimulationScreen-снимки 120×40 и 80×24 проходят `snapshot.Validate()`, проверены уникальность ID, видимость/скрытие main и нижележащих форм, bounds и значения, фокус через Tab (включая скролл к нижним полям и кнопкам на 80×24), реальные клики `UXDriver` по координатам строки кейса (открывает именно нужный кейс, а не центральную строку), полю и кнопкам, `ControlID` клики и пересчитанный координатный клик после ресайза 120×40 → 80×24.
    - `internal/ux/replay_click_rebind_test.go`: пересчёт смещения для шага с готовым `ControlID`, fallback при пропавшем контроле, полный цикл `ReplayReport` (исполнение mapped-координат и повторная привязка `ControlID` в сохранённом отчёте).
    - Прошли `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`, покрытие 85.1% (минимум 60%). Визуальный вид TUI не менялся (только UX-снимки и механика replay-кликов), поэтому tape/GIF и baselines не перезаписывались — baseline `regression-plan-newcomer` обновляется следующими зависимыми подзадачами `SUB-01MB1GXZG5HKEM5N0ZSSTWH42F` и `SUB-01MB1GXZG5HKEM5N0ZSVRAJES3`.
created_at: 2026-12-29T18:27:49.3816227Z
updated_at: 2026-12-30T11:49:32.468693235Z
completed_at: 2026-12-30T11:49:32.468693235Z
reopened_at: null
deleted_at: null
---

Добавить controls для страниц regression-plan-form и regression-case-form, включая поля, панель кейсов и кнопки, с корректными focus/geometry. Покрыть SimulationScreen-снапшоты и перепривязку coordinate clicks по control_id.

<!-- tasking-decompose:fingerprint=38c36ae6afd70b5edd65b8da12428444612eafe2656b389801c7675b562159c1:index=1 -->
