---
schema: 1
id: BUG-01MAQFAX8VVFDTJ78QSBB790RF
kind: bug
title: 'UX MCP-сервер работает на устаревшем бинаре: фикс пиннга локали (56e55d5) не применён, en-US baselines заблокированы'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Реализована долгосрочная часть (коммит 4ef9864):

    1. internal/buildinfo: digest коммита в бинаре — ldflags в release.sh + fallback на VCS-стемпинг go build (vcs.revision).
    2. Новый read-инструмент MCP tasking_server_info: server_version, server_commit, project_git_head, server_stale, hint с указанием пересобрать и перезапустить. HEAD читается через go-git из корня проекта; при недоступности git — честный hint вместо ложного срабатывания.
    3. Warning «server binary is stale relative to the project git HEAD» в stderr при старте MCP-сервера (проверено end-to-end: бинарь от 8fa3200 на HEAD 4ef9864 выдаёт предупреждение с обоими digest).
    4. Commit также добавляется к Implementation.Version MCP-сервера (dev+abc1234567).
    5. Тесты: buildinfo (prefers/fallback/short/version), server_info (non-git, stale, fresh), TestStdioLifecycle с фиксированным ldflags-commit. Полный прогон go test ./... и -race по изменённым пакетам зелёные.
    6. docs/mcp-server.md: инструмент и поведение описаны.

    Краткосрочная часть (перезапуск хостом MCP-сервера со свежим бинарём) остаётся за владельцем хоста: текущий сессионный MCP-сервер всё ещё работает на старом бинаре, поэтому en-US baselines остаются заблокированы до ручного перезапуска. После перезапуска агент сможет диагностировать повторное устаревание через tasking_server_info.
created_at: 2026-12-25T20:47:31.611372682Z
updated_at: 2026-12-25T21:04:18.631000764Z
completed_at: 2026-12-25T21:04:18.631000764Z
reopened_at: null
deleted_at: null
---

## Контекст

UX baseline-подзадачи (SUB-01MAPKYZKRSZKQGNAQS1EV3EXQ и следующие) требуют канонической локали en-US. Дефект утечки локали исправлен в исходниках коммитом 56e55d5 (locale-pinning проталкивается в UX-приложение), регрессионные тесты в internal/tui зелёные.

## Наблюдение

Длинно-живущий процесс MCP-сервера (tasking MCP stdio), через который агенты вызывают tasking_ux_start и связанные инструменты, продолжает работать на бинаре, собранном до этого коммита. Проверено трижды (RPT-01MAQCHTM534XM3E0WJYC7QN34, RPT-01MAQCV7E3MZ4231QCDD42Z2X6, RPT-01MAQF9NJXZ1YKWCCSWWF8NGPX): tasking_ux_start с locale=en-US возвращает снапшоты с интерфейсом на русском (биндинги «зависимости», заголовок «главная»). Агент не может перезапустить сервер сам — процесс управляется хостом (Kimi Code MCP).

## Блокирующий эффект

Запись канонических en-US baselines невозможна, пока сервер не перезапущен со свежим бинарём; сценарные критерии со status_contains «Error:» оцениваются некорректно на не-en-US интерфейсе; baseline-подзадачи вынуждены ждать ручного перезапуска.

## Предложение

1. Краткосрочно: перезапустить MCP-сервер tasking со свежесобранным бинарём (go build .) и снять блокировку с SUB-01MAPKYZKRSZKQGNAQS1EV3EXQ.
2. Долгосрочно: рассмотреть автоинвалидацию/версионирование бинаря MCP-сервера (например, проверку digest коммита при старте сессии и предупреждение «server binary is stale»), чтобы агент мог диагностировать устаревший сервер без ручной сверки.
