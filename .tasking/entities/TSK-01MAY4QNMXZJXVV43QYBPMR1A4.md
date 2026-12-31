---
schema: 1
id: TSK-01MAY4QNMXZJXVV43QYBPMR1A4
kind: task
title: Решение по Lisp-слою gomacs (v9 или вырезание)
priority: 4000
parent: STO-01MAY4PN3GEYZCN7Q87DQ7M2VZ
depends_on:
    - TSK-01MAY4Q511M23YNDD593WQP7E8
result: |-
    Выполнено напрямую как атомарное звено ранее декомпозированной цепочки gomacs (prio 4000). Коммит: 510ef0c9408c2e671ea4f6f53bf45c7c5da87562 (обновление плана автокоммитом сервера отдельно).

    РЕШЕНИЕ: миграция Lisp-слоя редактора на github.com/glycerine/zygomys/v9/zygo v9.6.4 (вариант миграции, не вырезания).
    Причины: (1) zygomys v9 уже используется бизнес-логикой Tasking в internal/logic — миграция устраняет две параллельные версии интерпретатора и позволяет полностью удалить github.com/glycerine/zygomys v5.1.2+incompatible из go.mod и go.sum; (2) проверка API-совместимости показала, что все 12 используемых символов glisp (Zlisp, Sexp, SexpStr, SexpInt, SexpBool, SexpArray, SexpFunction, SexpNull, MakeList, WrongNargs, ZlispUserFunction, NewZlisp) и методы AddFunction/Apply/EvalString присутствуют в v9.6.4 с теми же сигнатурами и полями структур, поэтому тип CommandFunc.Com func(*glisp.Zlisp) и все ~100 команд в commands.go сохраняются без изменения логики; (3) скриптинг команд/биндингов/хуков редактора продолжает работать и проверен тестом.

    Что изменено:
    - В 10 файлах internal/gomacs импорт заменён на glisp "github.com/glycerine/zygomys/v9/zygo"; go mod tidy удалил v5 из go.mod и go.sum.
    - LoadDefaultConfig больше не печатает ошибки EvalString через fmt.Println в stdout (нарушение правила JSON-RPC на stdout для MCP), а пишет через AddErrorMessage; в runStandalone добавлен defer env.Close() (остановка parser-горутины v9 при выходе standalone-режима).
    - ExecHooksForMode (modes.go) защищён от nil env и больше не игнорирует ошибки env.Apply — записывает их через AddErrorMessage.
    - Найденная при миграции особенность zygomys v9: env.Apply на пользовательской функции оставляет env.pc в середине подфункции (CurrentFunctionSize=252, ReachedEnd=false в диагностике), после чего EvalString→LoadExpressions дописывает код в mainfunc и запускает его со старого pc, молча пропуская новые формы. Решение: хелпер evalLispString (env.Clear() перед env.EvalString — официальный паттерн v9 из тестов zygomys, сохраняющий глобальную область и определения) используется для верхнеуровневой загрузки скриптов (LoadDefaultConfig и тесты), а вызовы команд/хуков из Go выполняются через env.Apply.
    - Новый internal/gomacs/lisp_v9_test.go проверяет: NewLispInterp(false) на v9 загружает весь дефолтный конфиг без единой ошибки (0 AddErrorMessage) и регистрирует дефолтные команды; EvalString арифметики, settabstop/setsofttab/gettabstr, emacsdefinecmd + запуск команды с замыканием (fn [] ...) через env.Apply, addhook Lisp-хука и ExecHooksForMode, безопасность nil env, WrongNargs при неверном числе аргументов, корректный EvalString после Apply и сохранность глобальных функций после Clear().

    Проверки: go vet ./... (rc=0), полный go test ./... -count=1 (rc=0), go build . (rc=0), go test -race ./internal/gomacs/... ./internal/logic (rc=0), покрытие 80.1% при минимуме 60% (check-coverage.sh rc=0). UI/поведение TUI не менялось, baselines и tape не затронуты.
created_at: 2026-12-28T10:56:56.477088361Z
updated_at: 2026-12-31T05:24:16.540400509Z
completed_at: 2026-12-31T05:24:16.540400509Z
reopened_at: null
deleted_at: null
---

Принять решение по lisp.go gomacs (803 строки): мигрировать на glycerine/zygomys/v9 v9.6.4, проверив API-совместимость (в gomacs он на v5.1.2+incompatible), либо осознанно вырезать Lisp-скриптинг редактора — он не связан с бизнес-логикой tasking; решение и причины записать в результат задачи; выбранный вариант должен пройти race/vet.
