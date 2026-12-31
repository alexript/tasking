---
schema: 1
id: STO-01MAY4PN3GEYZCN7Q87DQ7M2VZ
kind: story
title: 'Завершение: Lisp-слой, тесты, документация'
priority: 4000
parent: EPI-01MAY4P9VQF78NPVF5JDMGP8RD
created_at: 2026-12-28T10:56:23.152388273Z
updated_at: 2026-12-31T07:10:30.755857601Z
completed_at: 2026-12-31T07:10:30.755857601Z
reopened_at: null
deleted_at: null
---

Финализация: миграция lisp.go с zygomys v5.1.2 на glycerine/zygomys/v9 v9.6.4 (или осознанное вырезание Lisp-слоя gomacs с задокументированным решением — его Lisp это скриптинг редактора, не бизнес-логика); обновление simulation-screen тестов logic_editor под новую курсорную модель; go test/race/vet/build + coverage ≥ 60%; обновление docs, tape-записей и UX baselines, если изменились наблюдаемые поведение и раскладка экрана.
