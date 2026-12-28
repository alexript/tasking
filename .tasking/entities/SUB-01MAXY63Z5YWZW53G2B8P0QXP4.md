---
schema: 1
id: SUB-01MAXY63Z5YWZW53G2B8P0QXP4
kind: subtask
title: Единый механизм контекстных подсказок
priority: 30
parent: TSK-01MAXWCY8CS87B6ZSFNQY50EDR
depends_on:
    - SUB-01MAXY63Z5YWZW53G2B6X9K8JN
result: 'Реализован единый механизм контекстных подсказок. ActionRegistry.HintsFor(frontPage) показывает обычные Action только на main; ScreenBinding получил optional Pages для явной привязки к front page, а legacy bindings без Pages скрываются на transient overlays. App.hints/frontPage используют Pages.GetFrontPage, page switches обновляют hints даже при сохранённом transient mode, Help строится из снимка исходной страницы и не смешивает main actions с другими страницами. StatusView получил hintsProvider и пересчитывает контекст при Draw, поэтому изменения focus/состояния после InputHandler попадают в отрисовку. Все production вызовы переведены на контекстный путь; docs/keyboard-controls.md и комментарии обновлены. Тесты покрывают main/form/transient scopes, отсутствие main hints на entity-form, восстановление main hints и существующие regression contexts. Коммит 4d71d13 (`feat(tui): scope key hints to the front page`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.7%. Миграция всех форм/Footer и собственные клавиши overlays выполняются следующей зависимой подзадачей.'
created_at: 2026-12-28T09:02:29.861092858Z
updated_at: 2026-12-28T09:32:04.177231675Z
completed_at: 2026-12-28T09:32:04.177231675Z
reopened_at: null
deleted_at: null
---

Реализовать выбранный механизм ScreenBindings/эквивалент для front page и состояния, согласовать StatusView с локальными Footer, устранить глобальные неработающие подсказки на формах и добавить focused unit-тесты механизма.

<!-- tasking-decompose:fingerprint=404b54dc97cb8d8a49af9a79b44ac7fb45a28296ac235f1779402132ecffb670:index=1 -->
