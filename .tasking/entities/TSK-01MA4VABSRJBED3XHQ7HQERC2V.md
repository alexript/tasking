---
schema: 1
id: TSK-01MA4VABSRJBED3XHQ7HQERC2V
kind: task
title: Markdown storage планов и запусков
priority: 100
parent: STO-01MA4V96ZNABX9YFH0SMV2EN3K
created_at: 2026-12-18T15:11:22.42438069Z
updated_at: 2026-12-18T15:20:30.492210285Z
completed_at: null
deleted_at: null
---

Определить строгие schema/front matter для `.tasking/regressions/plans` и `runs`, произвольный Markdown description/summary и детерминированную сериализацию без не связанных перестановок. Реализовать atomic writes, project lock, strict unknown fields/IDs/timestamps, rebuildable entity/plan indexes, external reload и ChangeSet для автоматических Git-коммитов.
