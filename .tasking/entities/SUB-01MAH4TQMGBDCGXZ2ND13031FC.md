---
schema: 1
id: SUB-01MAH4TQMGBDCGXZ2ND13031FC
kind: subtask
title: Fallback чтения archived UX-ресурсов
priority: 110
parent: TSK-01MA4RBTBB1Q35BM4E3JDPWTC3
result: 'Коммит 0f82596: LoadPersona/LoadScenario в internal/ux/load.go получили fallback в .tasking/ux/archive (personas/scenarios): активный ресурс приоритетен, архивная копия обязана пройти ту же валидацию (версии не ослаблены), LoadPersonas/LoadScenarios продолжают листить только активные; ошибка чтения архива (битый YAML, дубли ID) возвращается вместо «unknown». Тесты: internal/ux/archive_fallback_test.go (fallback, приоритет, отклонение version:2/0, ошибка активного каталога), TestReplayReportFallsBackToArchivedResources в replay_test.go (replay по архивным ресурсам + version guard), TestCreateUXBaselineUsesArchivedResources в service (baseline из старого отчёта после ArchiveUXResource). go build/vet/test ok, -race ux+service ok.'
created_at: 2026-12-23T09:48:29.200035566Z
updated_at: 2026-12-23T09:59:10.200306169Z
completed_at: 2026-12-23T09:59:10.200306169Z
reopened_at: null
deleted_at: null
---

LoadPersona/LoadScenario находят отсутствующий ресурс в .tasking/ux/archive (personas/scenarios), чтобы старые baselines и replay работали после архивации; проверки версий не ослабляются; тесты на fallback и приоритет активного ресурса.

<!-- tasking-decompose:fingerprint=ec44d68a96e7c3324e75201656b09dfae5e1e0834fe173d1c635c758bb492391:index=1 -->
