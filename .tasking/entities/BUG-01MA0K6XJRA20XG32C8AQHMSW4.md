---
schema: 1
id: BUG-01MA0K6XJRA20XG32C8AQHMSW4
kind: bug
title: Permission-диалог вслепую выбирает первую опцию
priority: 10
parent: TSK-01MA0JYCYG6XKVEJSH06T8Y07Q
created_at: 2026-12-16T23:32:43.2240588Z
updated_at: 2026-12-17T07:29:54.995755026Z
completed_at: 2026-12-17T07:29:54.995755026Z
deleted_at: null
---

acpclient/security.go:95-98 RequestPermission безусловно возвращает Outcome Selected(params.Options[0].OptionId): Kind опций (allow_once/allow_always/reject_once/reject_always, SDK types_gen.go:6870-6880) не учитывается, порядок не гарантирован. Возможны «Allow» → reject_once (отказ) и «Allow» → allow_always (разовое разрешение становится постоянным — расширение полномочий). SDK-пример выбирает по Kind. Воспроизводится любым агентом, первым вариантом дающим reject.
