---
schema: 1
id: TSK-01MACYVTKP9RH7RJ201234P55F
kind: task
title: 'Контраст цветов контролов ввода: анализ и исправление для каждой темы'
priority: 10
parent: STO-01MAC8ZM7Q2WY1S7EC3V37NZ1K
result: 'Для всех 7 встроенных тем введён единый WCAG-порог 4.5:1: label, display/focus/editing поля, selector/options, checkbox, обычная/активированная кнопка, выделение дерева, status и error. Первый прогон выявил нарушения во всех темах; исправлены Error default/dark, MoreContrast dark, Highlight light, ContrastSecondary light/default, Muted и secondary Catppuccin, а также Highlight и MoreContrast Latte. Итоговый TestBuiltinControlContrast проходит для всех пар и предотвращает регрессии. TestControlScreensRenderForEveryBuiltinTheme открывает main/entity form/search/settings на 120×40 и 80×24 для каждой темы. README документирует назначение contrast-background/more-contrast-background и рекомендацию 4.5:1 для пользовательских тем. UX-сценарии не требовали изменения критериев; baselines не тронуты. demo.gif перезаписан и проверен визуально по кадру Settings. Пройдены gofmt, go test ./..., go vet ./..., go build ., UX-прогоны и coverage 82.8% при минимуме 60%. go test -race недоступен на windows/arm64.'
created_at: 2026-12-21T18:47:15.830241Z
updated_at: 2026-12-29T13:59:00.444263501Z
completed_at: 2026-12-29T13:59:00.444263501Z
reopened_at: 2026-12-28T15:40:23.518760916Z
deleted_at: null
---

## Текущее поведение
В контролах ввода (формы, диалог настроек, поиск) цвета пар «фон/текст» для многих тем подобраны неудачно и сливаются: подписи (Muted) и текст полей (PrimaryTextColor) на фоне ContrastBackgroundColor плохо различимы, при фокусе и редактировании (ContrastBackgroundColor/MoreContrastBackgroundColor) текст пропадает. Пары задаются в `styleForm` (internal/tui/presentation.go:132-143), дереве (internal/tui/app.go:345-347) и стилях тем (internal/theme/theme.go). Встроенные темы: default, dark, light, catppuccin latte/frappe/macchiato/mocha; пользовательские темы — YAML (internal/theme/load.go).

## Что сделать
- Систематизировать проверяемые цветовые пары для каждой темы: подпись/фон, текст поля/фон поля в трёх состояниях (отображение, фокус, редактирование), выпадающие списки, чекбоксы, кнопки (обычная/активированная), выделение строки дерева (MoreContrastBackgroundColor), статусная строка.
- Определить измеримый критерий контраста (например, коэффициент контрастности WCAG) и минимальный порог для текстовых пар.
- Проанализировать каждую встроенную тему по этому критерию и скорректировать значения (semantic-цвета и/или tview.Styles) так, чтобы все пары проходили порог; не ломать различимость семантики (вид, состояние, акцент, ошибка).
- Зафиксировать порог юнит-тестом по всем встроенным темам (internal/theme), чтобы регресс не проходил молча; для пользовательских YAML-тем — задокументировать рекомендации по полям contrast-background/more-contrast-background в README.
- Проверить визуально на 120×40 и 80×24: диалог настроек, формы сущностей, поиск, выделение в дереве.

## Требования
- Не менять API тем и названия полей YAML; правки — только значения по умолчанию во встроенных темах (internal/theme/theme.go:75-119, catppuccinTheme) и/или точечные изменения выбора цветов в TUI, если причина в использовании.
- Существующие тесты тем (internal/theme/theme_test.go) и UX-сценарий change-theme привести в соответствие; при изменении видимых текстов/цветов success criteria — повысить версии сценариев, baselines не править.
- По правилу «Interface demo GIF» из AGENTS.md: если меняется дефолтная тема, обновить `docs/demo.tape` и перезаписать `docs/demo.gif` через vhs.

## Критерий готовности
Для каждой встроенной темы все систематизированные пары проходят порог контраста в трёх состояниях, юнит-тест порога проходит и ловит регрессы, визуальная проверка форм/настроек/поиска на 120×40 и 80×24 без сливающихся текстов, стандартные проверки (gofmt, test, race, vet, build, coverage) зелёные, README/документация тем обновлены.
