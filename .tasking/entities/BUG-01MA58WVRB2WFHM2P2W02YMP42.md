---
schema: 1
id: BUG-01MA58WVRB2WFHM2P2W02YMP42
kind: bug
title: 'Windows: ACP securePath принимает путь внутри обычного файла'
priority: 0
parent: TSK-01MA58WSR735ZXMC5GBBGMTCJ7
result: ACP отклоняет не-directory родителя и ошибки разрешения пути до авторизации операции. Целевой security-тест и весь ACP-пакет проходят на Windows.
created_at: 2026-12-18T19:08:40.0754583Z
updated_at: 2026-12-18T19:08:43.7328481Z
completed_at: 2026-12-18T19:08:43.7328481Z
deleted_at: null
---

## Проблема
Для пути `<root>/regular-file/child` Windows сообщала `ErrNotExist`, а `EvalSymlinks` родительского `regular-file` мог завершаться успешно, хотя родитель не был каталогом. Старая ветка `securePath` игнорировала ошибки разрешения родителя и проверяла только нахождение в root. В результате вызывался authorizer, а затем `os.ReadFile` возвращал платформенную ошибку вместо отказа на этапе проверки пути.

## Исправление
В `internal/acpclient/security.go` ошибка `EvalSymlinks` родителя теперь возвращается вызывающей стороне. Разрешённый родитель дополнительно проверяется через `os.Stat`; не-directory родитель отклоняется до вызова authorizer. Проверка выхода за пределы проекта сохранена.

## Проверка
`TestSecurePathRejectsSymlinkResolutionErrors` подтверждает наличие ошибки, отсутствие `ErrPermissionDenied` и отсутствие вызова authorizer. Полный пакет `internal/acpclient` проходит.
