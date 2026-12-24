---
schema: 1
id: TSK-01MA4QB9JTVVMQTR22HJ4J51CM
kind: task
title: Сценарий переключения языков
priority: 640
parent: STO-01MA4Q5N508CB9YWBZ4XSR947Q
result: 'Добавлен `.tasking/ux/scenarios/settings-locales.yaml` (version 1): 3 Unicode/CJK entities и все 9 locale. Цель покрывает en-US/ru-RU/fr-FR/es-ES/de-DE/ko-KR/ja-JP/it-IT/zh-TW, немедленный перевод открытых экранов на 120x40/80x24, стабильные entity/action/config IDs, Apply session, защиту Save user, Save project внутри fixture, возврат English и fallback без изменения entity/session data. 15 criteria проверяют каждую locale, Apply, защищённый и project Save, English, Unicode tree и entity_count=3. Актуальный StartUXDriver загружает сценарий на обоих размерах; tasking_validate valid=true. Код: commit 8ab68c6 Add locale switching UX scenario.'
created_at: 2026-12-18T14:01:58.618079978Z
updated_at: 2026-12-24T20:55:26.9327011Z
completed_at: 2026-12-24T20:55:26.9327011Z
reopened_at: null
deleted_at: null
---

Добавить `settings-locales`: выбрать все девять locale по очереди, проверить немедленный перевод открытых экранов, стабильность ID/action/config keys и читабельность CJK/Unicode на 80×24. Проверить Apply session, Save user/project, возврат English и fallback отсутствующей строки без изменения данных сущностей.
