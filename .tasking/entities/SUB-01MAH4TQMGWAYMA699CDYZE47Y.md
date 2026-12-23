---
schema: 1
id: SUB-01MAH4TQMGWAYMA699CDYZE47Y
kind: subtask
title: Целостность UX-ресурсов при Save и Archive
priority: 130
parent: TSK-01MA4RBTBB1Q35BM4E3JDPWTC3
depends_on:
    - SUB-01MAH4TQMGAN3EE66Q6Y9N73NC
    - SUB-01MAH4TQMGBDCGXZ2ND13031FC
result: 'Коммит 6542bd9. Service: UXReferenceIssues(name, content) — предупреждения ДО записи: переименование persona/scenario при наличии inbound-ссылок (baselines+reports, сводка «baselines a, b and reports r1» с cap 4), сценарная версия/fixture версия, расходящаяся с закреплённой в ссылках; UXArchiveIssues(name) — последствия архивации при inbound-ссылках. TUI: persona/scenario формы перед записью показывают confirm-модал «Saving may break existing references» (Save/Cancel, Esc — отмена без записи); ResourceEditorScreen.showSaveConfirm включает предупреждения в заголовок (высота растёт), requestArchive добавляет предупреждения архивации в сообщение; непомеченные ресурсы сохраняются без лишнего шага. l10n ключ tui.resource_reference_warnings во всех 9 локалях (validate OK). Тесты: service/ux_integrity_test.go (rename/version/fixture/archive/none) и tui/ux_integrity_test.go (persona rename Esc/Enter, scenario version, editor save/archive confirms, no-references skip). go test ./tui+service ok, -race ok, vet ok, build ok.'
created_at: 2026-12-23T09:48:29.200035566Z
updated_at: 2026-12-23T10:29:58.964743881Z
completed_at: 2026-12-23T10:29:58.964743881Z
reopened_at: null
deleted_at: null
---

Перед Save persona/scenario и перед Archive показывать broken references (ссылки baselines на переименованный/удаляемый ресурс) и несовместимые версии до записи; архивация ресурса с inbound-ссылками предупреждает о последствиях.

<!-- tasking-decompose:fingerprint=ec44d68a96e7c3324e75201656b09dfae5e1e0834fe173d1c635c758bb492391:index=3 -->
