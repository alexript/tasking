---
schema: 1
id: BUG-01MB3BWKK2B8Z4CETF7JY4M6PM
kind: bug
title: Replay клика с control_id по списку попадает в центр контрола вместо записанной позиции
priority: 40
parent: TSK-01MAY10R78ZFBDFHZZJAK0TZSN
created_at: 2026-12-30T11:38:10.402675704Z
updated_at: 2026-12-30T11:38:10.402675704Z
completed_at: null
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
