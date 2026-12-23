---
schema: 1
id: BUG-01MAHB09FSN5CEMYWQKAP90MZ5
kind: bug
title: TestUXDriverStartWithCanceledContextReleasesSession падает под параллельной нагрузкой
priority: 40
parent: TSK-01MAHB0410SS6BHM3FRX8KN1YH
result: 'Исправлено в коммите 909c466. Причина: WaitNextWithDone проверял value > previous до ctx, поэтому при первом draw из горутины app.Run() предотменённый контекст давал успешный старт (nil). Фикс в StartUXDriver: upfront ctx.Err() до acquireUXSession (нулевые побочные эффекты) и повторная проверка ctx.Err() после успешного ожидания первого draw с закрытием драйвера. Проверка: целевой тест -count=30 зелёный; -race -count=10 TestUXDriver* под параллельной сборкой других пакетов — зелёный; полный go test ./..., vet, build — зелёные.'
created_at: 2026-12-23T11:36:22.777486069Z
updated_at: 2026-12-23T11:53:26.386665476Z
completed_at: 2026-12-23T11:53:26.386665476Z
reopened_at: null
deleted_at: null
---

Воспроизведено 2026-12-23 при полном прогоне go test ./... на загруженной машине: TestUXDriverStartWithCanceledContextReleasesSession упал с «ux_driver_test.go:426: Start(canceled) error = <nil>», ожидается ошибка отменённого контекста. При изолированном запуске теста (-count=5) и двух повторных прогонах пакета internal/tui тест зелёный; правки в этом прогоне не затрагивали internal/tui/ux_driver*.go. Тест зависит от тайминга старта драйвера против отмены контекста; под параллельной сборкой других пакетов окно тайминга смещается. Заблокирован доверие к CI: случайный красный прогон требует ручного перезапуска.
