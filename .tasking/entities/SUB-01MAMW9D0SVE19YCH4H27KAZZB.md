---
schema: 1
id: SUB-01MAMW9D0SVE19YCH4H27KAZZB
kind: subtask
title: Добавить пользовательскую YAML-тему в fixture
priority: 630
parent: TSK-01MA4QB9HABJSSX9NB63SFRAFF
depends_on:
    - SUB-01MAMW9D0SWEH88DFRAX3R575S
result: '`Fixture` получил `themes` с сырым YAML и safe unique ID. Добавлены `theme.LoadCustom` с общей file-based загрузкой и запись fixture themes во временный каталог isolated UX project; глобальное XDG environment не меняется. `change-theme` обновлён до version 3: custom Ocean выбирается по label, сохраняет stable name ocean и применяет semantic colors; добавлены 2 criteria. Тесты проверяют YAML, unsafe ID, Registry label/name/colors, source внутри temp root, выбор по DisplayName и ApplySession. Пройдены gofmt, go test ./..., go vet ./..., go build, tasking_validate. Race недоступен на windows/arm64. Код: commit bbf676d Support custom themes in UX fixtures.'
created_at: 2026-12-24T20:36:10.3939336Z
updated_at: 2026-12-24T20:49:53.3728978Z
completed_at: 2026-12-24T20:49:53.3728978Z
reopened_at: null
deleted_at: null
---

Добавить воспроизводимый способ загрузить пользовательскую YAML-тему в изолированный UX session и расширить change-theme: выбор по label, стабильный name, semantic colors. Проверить отсутствие записи в исходный проект.

<!-- tasking-decompose:fingerprint=773a08c8a2538a8049ef12bae1ff9d1ba129333e17f95c66b08a826681d0bdb6:index=1 -->
