---
schema: 1
id: SUB-01MANGA1XMT6PXD080K76GG9SB
kind: subtask
title: Обновить product plan для related_to и похожести
priority: 900
parent: TSK-01MA4RPG9C03XQFS3CPGDPAKJC
result: 'Product plan дополнен доменным разделом related_to: допустимые kind, симметрия и canonical holder, строгое хранилище/capability, deleted/audit, идемпотентные link/unlink, expected_version и watcher. В список общего service добавлены LinkRelated, UnlinkRelated, Related, SimilarCandidates и FindParentCandidates. Существующий раздел алгоритма похожести уже содержит weights, IDF, defaults, score/reasons и deterministic ordering. git diff --check прошёл. Коммит 2217b49.'
created_at: 2026-12-25T02:26:03.3165797Z
updated_at: 2026-12-25T02:28:26.2027558Z
completed_at: 2026-12-25T02:28:26.2027558Z
reopened_at: null
deleted_at: null
---

Зафиксировать архитектурное решение related_to, хранение связей и алгоритм похожести с defaults, score и reasons.

<!-- tasking-decompose:fingerprint=3b7958933756e57b9dff88461f5e6a19a6494ce5166a733d51eec3fff9867b68:index=0 -->
