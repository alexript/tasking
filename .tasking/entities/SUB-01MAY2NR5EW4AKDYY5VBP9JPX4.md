---
schema: 1
id: SUB-01MAY2NR5EW4AKDYY5VBP9JPX4
kind: subtask
title: Визуальные вкладки и безопасное переполнение
priority: 20
parent: TSK-01MAXX5N3QRJWDNWE3D2V6KHA2
result: 'Добавлен `logicTabBar` с собственным Draw поверх tview.TextView и включёнными dynamic colors. Активная вкладка использует Highlight на ContrastBackground, остальные Muted на PrimitiveBackground; существующие `[active]` и `*` dirty маркеры сохранены. Метки экранируются через tview.Escape. При переполнении отображаются только полностью помещающиеся вкладки в исходном порядке и финальное `…`; tabStarts/tabEnds строятся из TaggedStringWidth фактически показанных меток, скрытые вкладки и ellipsis не имеют hit target. MouseCapture/Tab/Backtab, dirty/external/session логика не менялись. SimulationScreen тесты покрывают viewer/editor на 120×40/80×24, foreground/background активной и неактивной вкладки, существующие переключения/позиции/undo/session, а также overflow и клик по `…` без смены buffer. Коммит 28b341f (`feat(tui): style logic tabs and bound their hit targets`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.7%.'
created_at: 2026-12-28T10:20:56.366261175Z
updated_at: 2026-12-28T10:42:31.917275022Z
completed_at: 2026-12-28T10:42:31.917275022Z
reopened_at: null
deleted_at: null
---

Переработать полосу открытых файлов: активная вкладка Highlight/Accent, остальные Muted, читаемый dirty marker; детерминированная деградация по ширине с многоточием и точные hit targets по отображаемым рунам. Сохранить Tab/Backtab/click, dirty/external/session поведение. Тесты SimulationScreen 120×40/80×24 и переполнение.

<!-- tasking-decompose:fingerprint=58376e66e3a0f795398de24cbaf1a0e66b965aaf0dc741878e684921fef81325:index=0 -->
