---
schema: 1
id: TSK-01MA4RB3N02QYNHJ5MQ7D42HGX
kind: task
title: Детерминированное обновление baseline
priority: 500
parent: STO-01MA4R6GAKG3XFHEJD1H62EJ9Y
result: 'Коммит d22b432: обновление baseline из другого отчёта. ux-слой: BaselineStore.Build (детерминированная сборка JSON/Markdown без записи), UpdateResource (byte-identical → no-op без writes; иначе запись с ExpectedVersion обоих файлов — конкурентная правка отклоняется, hashes проверяются), CompareBaselines/BaselineDiff (source, scenario@version, fixture, rules, goal, snapshots, изменения статусов критериев включая добавленные/удалённые, findings по fingerprint: fixed/new/unchanged; ReportHasSnapshots, CriterionAchieved/Failed/Absent). Сервис: PreviewUXBaselineUpdate (diff до записи, валидация источника как при создании) и UpdateUXBaseline (Exists→UXBaselineMissingError, валидация unfinished/incompatible, операция ux.update_baseline с Subject и Resources, Commit только при изменении). TUI: клавиша u в просмотре baseline открывает update-флоу на базе UXBaselineSaveScreen (общий с созданием): выбор отчёта, live diff-превью (реагирует на copy_snapshots), модалка подтверждения; отмена/закрытие не пишут файлов; unchanged → «already up to date»; после обновления detail-экран обновляется (Refresh). gitTemplateOperations + ux.update_baseline. l10n: 18 новых ключей + расширение футера во всех 9 локалях через localetl, validate пройден. Тесты: ux diff (поля/критерии/находки/Empty), UpdateResource (byte-identity, замена, отсутствие baseline), service update (no-op+commit, замена без смешивания evidence, missing/unfinished/incompatible, preview), TUI (diff-превью, отмена без записи, применение+refresh, no-op, unfinished-отклонение). go test ./..., -race (ux/tui/service), vet, build, coverage 83.3%.'
created_at: 2026-12-18T14:19:21.120447415Z
updated_at: 2026-12-23T09:23:59.513648342Z
completed_at: 2026-12-23T09:23:59.513648342Z
reopened_at: null
deleted_at: null
---

Реализовать обновление выбранного baseline другим report с diff source, versions, criteria, findings и snapshots до подтверждения. Повторное сохранение неизменённого содержимого оставляет JSON и Markdown byte-identical; записи атомарны, hashes проверяются, старые evidence не смешиваются с новым источником, отмена не создаёт файлов.
