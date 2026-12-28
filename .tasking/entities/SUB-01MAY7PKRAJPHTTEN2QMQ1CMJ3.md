---
schema: 1
id: SUB-01MAY7PKRAJPHTTEN2QMQ1CMJ3
kind: subtask
title: Боковые отметки фокуса и их тесты
priority: 20
parent: TSK-01MAY10R78ZFBDFHZZJAK0TZSN
result: 'В focusedForm добавлены вертикальные `┃` Highlight на ContrastBackground слева и справа только у сфокусированного поля. Перед каждым Form.Draw централизованный reserveFocusMarkers отслеживает автоширокие элементы и назначает им ширину `available-labelWidth-1` через SetFieldWidth/SetSize (включая dropDownView); поэтому содержимое и курсор не сдвигаются при смене фокуса. Фиксированные поля не изменяются, их правая отметка использует свободную ячейку сразу правее поля. Левая отметка занимает существующий пробел перед полем. InputField/DropDown/Checkbox используют высоту 1, TextArea — каждую видимую строку; ButtonBar и кнопки отметок не получают. Если ширины недостаточно или нет свободной правой ячейки, отметки пропускаются без дальнейшего сжатия. TextArea scrollbar остаётся на краю уменьшенной области и не конфликтует с отметкой; settings panel scrollbar рисуется после focusedForm и имеет приоритет при совпадении. Открытые dropdown redraw идут в прежнем обратном порядке поверх маркеров. SimulationScreen тесты покрывают entity/settings/search/persona на 120×40/80×24, Tab/Backtab и неизменную геометрию/текст, TextArea всю высоту, отсутствие маркеров на кнопках и узком поле. TestBuiltinControlContrast расширен focus/marker для всех 7 тем. Коммит 8edbf70 (`feat(tui): mark the focused form field`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.7%.'
created_at: 2026-12-28T11:48:47.498412295Z
updated_at: 2026-12-28T12:08:20.462156052Z
completed_at: 2026-12-28T12:08:20.462156052Z
reopened_at: null
deleted_at: null
---

В focusedForm реализовать вертикальные отметки слева/справа только у сфокусированного поля, постоянный резерв знакомест без сдвига содержимого, корректные InputField/DropDown/Checkbox/TextArea, кнопки без отметок, деградацию на узких экранах и приоритет scrollbar. Добавить SimulationScreen тесты форм на 120×40/80×24 и расширить TestBuiltinControlContrast для всех 7 тем.

<!-- tasking-decompose:fingerprint=2eeed73a21f3ba315d3059772471ef4118a5501efcca5de72b43d99225533731:index=0 -->
