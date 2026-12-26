---
schema: 1
id: SUB-01MAS5RJAKSMG4D3WE8FM4PQEF
kind: subtask
title: Baseline documents-markdown-view
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Сценарий documents-markdown-view пройден (UXS-01MASFVM383KVR3J8GSWKZ4FZP, 47 шагов): документ Reading guide (DOC-01MASFVM3335VZT511T9XE0BF5) открыт через o+Enter, прочитан со скроллом на 120x40 и 80x24, задача переименована в Renamed task и перенесена из Source story в Target story (ID сохранён, 4 сущности), документ переоткрыт с тем же DOC ID и идентичным содержимым, fuzzy-поиск «Reading guide» подтвердил что документ не сущность (No results), тема переключена на Dark (Apply session) — документ рендерится, возврат Esc в список и дерево без потери выбора. Цель не достигнута полностью (8/14 критериев): найден дефект рендеринга — markdown документа жёстко перенесён по ширине ~15-20 колонок (по слову на строку, таблица измельчена, «Verify code rendering» нечитаемо), resize не перерендеривает. Зафиксирован FND-000001 и заведён баг BUG-01MASGKV85A27WN7AWCVYV3JT9 (medium, priority 10). Baseline documents-markdown-view сохранён (allow_stale_server=true: дельта бинарника сервера 52556af против HEAD не затрагивает экраны документов — фиксы Help/дерева/план-формы; поведение записано достоверно). Replay отчёта: 47 шагов, все 14 критериев совпали с источником (включая 6 проваленных из-за дефекта), ошибок несовместимости версий нет (RPT-01MASGMGW9R29H16E4QVPM877D). Проваленные критерии ожидаемо «заморожены» в baseline до исправления BUG-01MASGKV85A27WN7AWCVYV3JT9 — после фикса baseline нужно перезаписать.'
created_at: 2026-12-26T12:38:42.259269101Z
updated_at: 2026-12-26T15:49:04.831178267Z
completed_at: 2026-12-26T15:49:04.831178267Z
reopened_at: null
deleted_at: null
---

tasking_ux_start (persona newcomer, 120x40, сценарий documents-markdown-view) → finish → tasking_ux_save_baseline documents-markdown-view → коммит baselines. Находки — багами под TSK-01MAP2QHH9V7GH7TKY7PVYYYC5. Проверка: replay без ошибок версий.

<!-- tasking-decompose:fingerprint=049f120db020b4a0cf9f1823d38b547eb44084556e30f65e850174acbbe8e998:index=3 -->
