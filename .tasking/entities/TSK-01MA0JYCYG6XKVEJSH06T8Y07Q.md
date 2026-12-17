---
schema: 1
id: TSK-01MA0JYCYG6XKVEJSH06T8Y07Q
kind: task
title: Сопоставлять исход permission-диалога с Kind опции ACP
priority: 10
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:04.0486162Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

internal/acpclient/security.go:95-98: RequestPermission всегда возвращает params.Options[0].OptionId без учёта Kind. По схеме ACP опции типизированы allow_once/allow_always/reject_once/reject_always, порядок не гарантирован: первым может быть reject_once («Allow» → отказ) или allow_always (разовое «Allow» → постоянное расширение полномочий). SDK-пример выбирает по Kind. Требуется: маппинг «Allow» → allow_once, «Deny» → reject_once; постоянное разрешение — только явным выбором пользователя; тесты с разными порядками опций. Полное доказательство в дочернем баге.
