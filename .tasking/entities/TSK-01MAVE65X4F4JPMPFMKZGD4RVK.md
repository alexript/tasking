---
schema: 1
id: TSK-01MAVE65X4F4JPMPFMKZGD4RVK
kind: task
title: Оглавление определений файла логики
priority: 10
parent: STO-01MARJC826GAZMHTH46SW86MAA
result: 'Оглавление определений реализовано (коммит 495006c). Новый тип logicOutline (internal/tui/logic_outline.go): список верхнеуровневых определений диалекта (defn/def/defmac, ScanDefinitions) в порядке исходника с номерами строк, выбор — переход к строке; для файла без определений показывается placeholder. Решение зафиксировано: упрощённый статический список без следования за прокруткой (задокументировано в комментарии типа). Клавиша `o` переключает outline в просмотрщике и редакторе (action logic.outline зарегистрирован в справке TUI, Available в режимах logic-file/logic-editor). Просмотрщик: страница обёрнута в Flex, выбор прокручивает TextView.ScrollTo до строки определения. Редактор: курсор ставится на начало строки через TextArea.Select по байтовому смещению (byteOffsetOfLine), фокус возвращается в редактор; Esc сначала закрывает outline, затем экран. Строки action.logic_outline, tui.logic_outline_title, tui.logic_no_definitions добавлены через localetl во все 9 локалей (ru-RU переведены), validate OK. Тесты SimulationScreen: переключение и переход в просмотрщике (сдвиг прокрутки), placeholder пустого файла, переход курсора в редакторе, порядок Esc (outline → экран), возврат фокуса, unit-тест byteOffsetOfLine. Полные проверки зелёные: go test ./..., race (tui), vet, build. UX baselines не затронуты: сценарии экраны логики не покрывают. Таблица клавиш главы docs/business-logic.md дополнена строкой `o`.'
created_at: 2026-12-27T09:44:25.76421705Z
updated_at: 2026-12-27T14:01:46.585571238Z
completed_at: 2026-12-27T14:01:46.585571238Z
reopened_at: null
deleted_at: null
---

Оглавление файла: список верхнеуровневых определений выбранного диалекта (defn/def и аналоги) с быстрым переходом к строке; режим следования за прокруткой или упрощённый список — решение зафиксировать. Часть истории STO-01MARJC826GAZMHTH46SW86MAA.
