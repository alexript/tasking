---
schema: 1
id: SUB-01MB1GXZG5HKEM5N0ZSVRAJES3
kind: subtask
title: Обновить regression-plan-newcomer baseline и проверить смежные сценарии
priority: 60
parent: TSK-01MAY10R78ZFBDFHZZJAK0TZSN
depends_on:
    - SUB-01MB1GXZG5HKEM5N0ZSSTWH42F
created_at: 2026-12-29T18:27:49.3816227Z
updated_at: 2026-12-29T18:27:49.3816227Z
completed_at: null
reopened_at: null
deleted_at: null
---

На свежем нестейлом MCP выполнить replay с goal_achieved=true и всеми критериями, сохранить baseline через tasking_ux_save_baseline, сравнить результат. Прогнать остальные сценарии с coordinate clicks по формам без прежних exposed controls и стандартные test/vet/build/coverage проверки.

<!-- tasking-decompose:fingerprint=38c36ae6afd70b5edd65b8da12428444612eafe2656b389801c7675b562159c1:index=3 -->
