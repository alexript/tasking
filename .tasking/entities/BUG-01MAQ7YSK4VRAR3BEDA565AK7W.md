---
schema: 1
id: BUG-01MAQ7YSK4VRAR3BEDA565AK7W
kind: bug
title: 'Завершение tasking_ux_replay незаметно MCP-клиенту: оператор видит finished-сессию, агент не получает явного сигнала о завершении'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Разборка: дефекта доставки нет — tasking_ux_replay синхронен, ответ содержит end_reason/goal_achieved/report_id, наблюдённое «не заметил» было поведением агента (длинные цепочки внутренних вызовов без подтверждения оператору). Устранены наблюдаемость и документированный контракт: (1) internal/ux/replay.go — ReplayReportWithProgress с колбэком прогресса после каждого шага (ReplayReport сохранён как обёртка); (2) internal/mcpserver/ux_replay.go — логи в stderr: старт реплея, каждый 10-й шаг, финиш с end_reason и goal_achieved, лог ошибки при провале; (3) docs/mcp-server.md — явно записано: вызов синхронный, при возврате реплей полностью завершён, отдельного уведомления нет, прогресс — в stderr сервера. Тест TestReplayReportProgressCallbackReportsEveryStep. Проверки: go test ./..., go vet ./..., go build . зелёные.'
created_at: 2026-12-25T18:38:34.596196218Z
updated_at: 2026-12-25T19:14:25.345120182Z
completed_at: 2026-12-25T19:14:25.345120182Z
reopened_at: null
deleted_at: null
---

## Что происходило

Оператор дважды (25.12.2025) наблюдал: tasking_ux_replay завершился, а агент (MCP-клиент) не отреагировал на завершение, пока оператор не спросил об этом явно. Формулировка оператора: «реплей закончился, а ты этого не заметил. Признак бага».

## Что видно со стороны агента

- MCP-вызов tasking_ux_replay возвращается синхронно с готовым отчётом (report_id, criteria, end_reason=finished), то есть агент получает результат в-band в том же вызове — отдельного уведомления о завершении нет и, возможно, не нужно.
- Однако оператор видит в интерфейсе Tasking (TUI/состояние сессии), что реплей finished, и ожидает, что агент сразу продолжит работу с этим результатом, а не будет занят другими действиями.

## Возможные точки отказа (гипотезы)

1. Состояние UX-сессии в TUI/хранилище обновляется на finished независимо от ответа MCP-вызова, и между «сессия finished в UI» и «ответ доставлен клиенту» есть окно/рассинхрон.
2. MCP-клиент не имеет способа понять, что реплей завершился, кроме синхронного ответа — если клиент держит сессию открытой (ux_observe-цикл), нет push-сигнала/события о завершении.
3. Отсутствует явный маркер завершённости в ответе инструментов (например, сессия остаётся в статусе, который не читается как finished без парсинга отчёта).

## Влияние

Оператор вынужден вручную проверять и напоминать агенту о завершении реплея; автономный цикл «запустил реплей → дождался → обновил baseline» ненадёжен.

## Что уточнить при разборке

- Какой статус и где видит оператор (TUI-экран сессий? .tasking/ux? логи?) и в какой момент он расходится с фактической доставкой ответа MCP-клиенту.
- Нужен ли push-механизм (событие/уведомление) или достаточно документированного синхронного контракта инструмента.

## История глазами пользователя

 ● Now update the UX baseline for dependencies-edit. Need UX tools: tasking_ux_replay, tasking_ux_save_baseline, maybe
   tasking_ux_start/finish/observe. The AGENTS.md says: re-run affected scenarios through tasking_ux_replay and update
   baselines through tasking_ux_save_baseline from a fresh finished run.

   Load UX tools and check the scenario definition.

 ● Обновлю затронутый baseline сценария dependencies-edit: загружаю UX-инструменты.

 ● Used select_tools
   Loaded: mcp__tasking__tasking_ux_replay, mcp__tasking__tasking_ux_save_baseline, mcp__tasking__tasking_ux_start,
   mcp__tasking__tasking_ux_finish, mcp__tasking__tasking_ux_compare

 ❯ Что-то долго ты думаешь. Что-то сдохло?

 ● User asks if something hung. I was mid-flow: updating UX baseline for dependencies-edit. Just answer briefly and
   continue: check the baseline report id in dependencies-edit.md, replay, save baseline, commit, complete bug.

   $ head -40 .tasking/ux/baselines/dependencies-edit.md; grep -o 'RPT-[A-Z0-9]*' .tasking/ux/baselines/dependencies-e…

 ● The baseline references the report where the bugs were found. The scenario is version 1. Behavior changed:
   FND-000001 and FND-000002 are fixed by my change (Enter add works; 'a'/'r' no longer intercepted while typing —
   wait, FND-000002 says letters a/r intercepted while typing in fuzzy filter. Let me check: before my change, Layout
   InputCapture returned event immediately when focus was Search — so 'a' typed in search would... hmm, the capture
   returns event so InputField receives 'a' as text. But FND-000002 claims a/r were intercepted while typing. Wait —
   maybe at that time the code was different (the run was at 14:02, and perhaps the fix for that came later). Current
   code already returns event for Search focus. The summary says "Shortcut candidate added via the a-shortcut
   interception side effect" — that was against an older build. My change preserves Search-focus passthrough, so
   FND-000002 stays fixed.

   Now: replay the scenario to get a fresh report, then save baseline. tasking_ux_replay takes report_id — replay the
   baseline report RPT-01MAPR52Y522BYC026VVDT25D2.

   tasking: tasking_ux_replay

 ● Replay finished (64 steps, same as baseline). goal_achieved=false in this replay because some criteria differ — but
   note: the criteria differ partly due to locale (Russian labels: "Тип", "задача", "Состояние", "заблокирована",
   "Зависит от") — the baseline was recorded with English UI, this replay ran with Russian UI. Interesting: baseline
   criteria has English, replay has Russian. That's an environment locale difference, not my change. Hmm — that means
   the criteria comparison is locale-sensitive. That's concerning for baseline stability, but the summary says
   goal_achieved=false.

   Wait, but look at criteria: `shortcut_candidate_added` current_achieved=false — the replay's final Depends on shows
   only Existing dependency + Removable dependency, without Shortcut candidate and Enter candidate. And
   `enter_candidate_added` achieved=true with only Enter candidate shown at that step. Final state lost Shortcut and
   Enter? Actually the baseline final state has Shortcut, Existing, Enter. The replay final has Existing, Removable. So
   the scenario actions diverged — possibly because keyboard behavior changed (Enter now adds from the search field,
   Down moves focus), so the recorded action log replay produced a different interaction path.

   This is expected: the recorded action log encoded mouse-click workarounds (step 10 click). The replay re-executes
   recorded actions against new behavior. goal_achieved=false here is a replay result of the OLD action log against NEW
   behavior.

   Per AGENTS.md: update baselines from a fresh finished run. The recommended flow: tasking_ux_start → drive to
   finished → tasking_ux_finish → tasking_ux_save_baseline. But driving a scenario interactively through
   ux_observe/ux_action takes many steps (64). Alternatively, does ux_save_baseline accept this replay report? It says
   "Save a versioned UX baseline" from a report_id — report RPT-01MAQ7S7K715RJMVEDVB3K22NH is finished,
   goal_achieved=false though. The subtask instructions earlier said "довести до finished → tasking_ux_save_baseline
   (copy_snapshots)". goal_achieved=false may block saving? Let me check the summary of the replay report to understand
   why goal_achieved=false and whether the scenario intent was actually achieved (final: Work task blocked by Existing
   dependency open — blocked state preserved).

   Let me read the replay report markdown. It's in the state dir; the paths given: report.md inside the run dir?
   paths.archive is a zip. Let me find the report file.

 ● Ran 3 commands · 1 failed

 ├ Bash d=/home/alexript/.local/state/tasking/projects/fb85b80101797f980e31a0236e7953e32164c32df9fe5caee6d05e… · failed
 ├ Bash ls /home/alexript/.local/state/tasking/projects/fb85b80101797f980e31a0236e7953e32164c32df9fe5caee6d05ebf13efda…
 └ Bash cd /tmp && rm -rf uxreplaysummary && mkdir uxreplaysummary && cd uxreplaysummary && unzip -q /home/alexript/.l…

   Approved: Running: cd /tmp && rm -rf uxreplaysummary && mkdir uxrepla…

 ● The replay diverged: final state shows only Existing + Removable dependencies; Shortcut and Enter candidates are
   missing, and the removable dependency should have been removed per the scenario. The action log replay against new
   … (15 more lines, ctrl+o to expand)

 ● Реплей по старому логу не довёл сценарий до цели — записанные действия рассчитаны на старое поведение. Посмотрю
   сценарий и механику сессий.
