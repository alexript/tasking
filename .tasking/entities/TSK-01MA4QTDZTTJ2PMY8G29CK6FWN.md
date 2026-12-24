---
schema: 1
id: TSK-01MA4QTDZTTJ2PMY8G29CK6FWN
kind: task
title: Персона дизайнера пользовательских интерфейсов
priority: 600
parent: STO-01MA4QRQ9B518MNB80GQ8XPBQV
result: 'Добавлена `.tasking/ux/personas/ui-designer.yaml` (id ui-designer, version 1): визуальная иерархия, типографика, иконки, контраст, consistency controls/dialogs, видимость focus/selection/highlight, равнодоступность клавиатуры и мыши, сравнение 120x40 и 80x24 на clipping/truncation/overflow/lost context, выбор действий по текущему экрану и находки только со snapshot/control/observable visual consequence. Smoke `UXS-01MAMNF2Z7C2FNA7Y3RWXN3FN7`: персона успешно загружена для существующего change-theme при 120x40, получены initial snapshot и 4 criteria, корректный finish сохранил `RPT-01MAMNF2Z7C2FNA7Y3RWXN3FN7` без действий и находок (goal_achieved=false намеренно для smoke). `tasking_validate`: valid=true. Код: commit c4e679e Add UI designer UX persona.'
created_at: 2026-12-18T14:10:14.65008691Z
updated_at: 2026-12-24T18:37:44.8662495Z
completed_at: 2026-12-24T18:37:44.8662495Z
reopened_at: null
deleted_at: null
---

Добавить `.tasking/ux/personas/ui-designer.yaml`. Цели: оценивать визуальную иерархию, видимость фокуса и выбора, единообразие controls/dialogs, типографику, иконки, контраст тем, обрезание текста, адаптивность и равнодоступность клавиатуры/мыши. Действия выбирать по текущему экрану, сравнивая 120×40 и 80×24; находки формулировать только по snapshots с конкретным control и визуальным последствием. Проверить персону smoke-запуском существующего сценария.
