---
schema: 1
id: TSK-01MAHB0410SS6BHM3FRX8KN1YH
kind: task
title: Стабилизировать тест UX-драйвера с отменённым контекстом
priority: 40
parent: STO-01MAHAYXKZZD7373F3C4KNXCDR
created_at: 2026-12-23T11:36:17.184847507Z
updated_at: 2026-12-23T11:36:17.184847507Z
completed_at: null
reopened_at: null
deleted_at: null
---

Тест TestUXDriverStartWithCanceledContextReleasesSession (internal/tui/ux_driver_test.go) падает под параллельной нагрузкой полного go test ./... (воспроизведено 2026-12-23: «Start(canceled) error = <nil>»), но стабильно проходит при изолированном запуске (-count=5) и при повторных прогонах всего пакета internal/tui. Тест зависит от тайминга: Start должна вернуть ошибку отменённого контекста до освобождения сессии, а гонка с освобождением может выиграть при загруженной машине. Требуется детерминировать тест (управляемые каналы/события вместо таймингов) или ослабить утверждение до проверки освобождения сессии; зафиксировать стабилизацию race-тестом.
