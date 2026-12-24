---
schema: 1
id: TSK-01MAKQGE4N1EHJZRRH74VC00AV
kind: task
title: Перезаписать docs/demo.gif после локализации заголовков режимов
priority: 700
parent: STO-01MA4V97EERJZDBM5C9K2D9069
created_at: 2026-12-24T09:53:23.605311301Z
updated_at: 2026-12-24T09:53:23.605311301Z
completed_at: null
reopened_at: null
deleted_at: null
---

Контекст: перезапись docs/demo.gif прервана дважды OOM-killer'ом на машине с 3.8 ГБ RAM. Причина ресурсоёмкости: vhs 0.12.2 записывает кадры через headless Chromium (chromedp) поверх ttyd и ffmpeg; chromium поднимает несколько процессов, ffmpeg буферизует кадры 1400×940. В BUG-01MAKN7VHKZ1GM4DB7N0TJK0JG (локализация заголовков режимов, 29 mode.* ключей в 9 локалях) шаг перезаписи пропущен по явному разрешению пользователя: docs/demo.gif восстановлен из HEAD и в фикс не входит, поэтому в GIF последний блок (regression browser и формы) ещё показывает прежние mode.* ключи в заголовке.

Что сделать: при ≥2 ГБ доступной памяти и без параллельных go-задач собрать бинарник (go build -o ~/bin/tasking .), выполнить vhs docs/demo.tape из корня репозитория, пройти проверку из гайда DOC-01MACMTC2EVX946GVP2N1EW914: кадры последнего блока (regression plans, plan viewer, run summary), ffprobe длительность, гистограмма цветов Macchiato. Дополнительно: добавить в гайд подраздел о ресурсоёмкости записи (chromium+ffmpeg, ~1–1.5 ГБ, риск OOM на машинах с малой RAM, не запускать параллельные тесты во время записи).
