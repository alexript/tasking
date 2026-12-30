---
schema: 1
id: BUG-01MB3BWKK2B8Z4CETF7JY4M6PM
kind: bug
title: Replay клика с control_id по списку попадает в центр контрола вместо записанной позиции
priority: 40
parent: TSK-01MAY10R78ZFBDFHZZJAK0TZSN
result: 'Исправлено в коммите 49e4ec5 (`feat(ux): expose regression plan and case form controls`). `rebindRecordedAction` (internal/ux/replay.go) теперь обрабатывает не только legacy-шаги без ControlID, но и шаги, у которых ControlID уже записан в Action.Click: находит исходные bounds контрола по ID в recorded.Before и текущие bounds в текущем снимке, пересчитывает X/Y с сохранением относительного смещения (и прежним row-text matching для role=tree), а в исполняемый action ставит координаты без ControlID. UXDriver.injectClick исполняет их как точный координатный клик вместо центра списка, а SessionManager.Action после исполнения заново привязывает ControlID к сохранённому шагу через resolveClickControlID. Если контрол не найден или нет Before, шаг возвращается неизменным — прежний fallback на controlCenter/исходные координаты сохраняется. Прямой API-вызов driver.Perform с ControlID и stale координатами не менялся (контракт ux_click_fallback_test.go:32 соблюдён). Покрыто unit-тестами пересчёта/fallback и полным ReplayReport-тестом (driver получает вычисленные координаты, в сохранённом отчёте снова есть control_id). Стандартные test/race/vet/build/coverage (85.1%) зелёные.'
created_at: 2026-12-30T11:38:10.402675704Z
updated_at: 2026-12-30T11:49:24.113155447Z
completed_at: 2026-12-30T11:49:24.113155447Z
reopened_at: null
deleted_at: null
---

## Проблема
При replay шага, у которого в сохранённом Action.Click уже заполнен ControlID (такие шаги записывает SessionManager.resolveClickControlID для любых координатных кликов по контролам), позиция клика внутри контрола теряется.

## Механизм (по коду)
1. internal/ux/replay.go:134 rebindRecordedAction: при action.Click.ControlID != "" функция сразу возвращает action без пересчёта X/Y по текущим bounds.
2. internal/tui/ux_input.go:42 UXDriver.injectClick: если ControlID != "" и контрол найден, x,y заменяются на x+width/2, y+height/2 (controlCenter) — центр всего контрола.
Для многострочного контрола (список кейсов плана, список сущностей и т.п.) центр списка — не та строка, по которой кликали при записи. При записи клик по строке исполняется по исходным координатам (SessionManager.Action передаёт в Perform исходный action, комментарий session.go:233), а при replay того же шага клик переезжает в центр списка.

## Воспроизведение (логика)
Записать координатный клик по первой строке высокого списка (y = top+1), на которой нет пересечения с другими контролами: шаг сохраняется с ControlID списка и Y строки. При replay injectClick кликает Y = bounds.Y + bounds.Height/2. Для List контрола это другая строка.

## Ожидаемое поведение
rebindRecordedAction пересчитывает относительное смещение клика внутри контрола по prev bounds из recorded.Before и current bounds (с row-text matching там, где Text отражает строки экрана) и отдаёт в driver.Perform координатный клик по вычисленной позиции (как это уже сделано для legacy шагов без ControlID); SessionManager затем заново обогащает сохранённый шаг ControlID через resolveClickControlID. Прямой API-вызов driver.Perform(Click{ControlID, stale X/Y}) без replay сохраняет контракт «control_id важнее stale координат» (ux_click_fallback_test.go:32).
