---
schema: 1
id: BUG-01MASD6JVX4YDXV5T4P07APHYB
kind: bug
title: 'UX settings-display: With Nerd Font set to never, all borders remain single-line rectangular (┌─┐) everywhere, including when a form control is focused'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Не дефект, работает как задумано (после технической проверки). Двойная рамка (╔═╗) — это универсальный индикатор фокуса tview (HorizontalFocus/VerticalFocus, tview.Borders по умолчанию), применяемый во всех режимах: в always фокусная рамка — ╭═╮ (скруглённые углы, те же двойные линии, наблюдалось в шаге 12 отчёта RPT-01MASCSFFV2EJX9R4Z2BAED1MF), в never — ╔═╗. applyBorderStyle (internal/tui/symbols.go:71) меняет только угловые символы; замысел подтверждён исходным коммитом a6488db «feat: add Nerd Font icons and rounded borders» и ранее принятыми UX-baselines (complete-reopen-hierarchy, dependencies-validation и др. содержат ╔═══ для фокусных панелей). Обещание never «rectangular borders» не нарушено: все нефокусные рамки — одинарные ┌─┐, фокусная рамка прямоугольна (двойная). Предлагаемый фикс (одинарная рамка фокуса в never) разрушил бы видимость фокуса и сделало бы never отличным от always. Код не менялся.'
created_at: 2026-12-26T14:48:41.597966159Z
updated_at: 2026-12-26T14:51:18.599407518Z
completed_at: 2026-12-26T14:51:18.599407518Z
reopened_at: null
deleted_at: null
---

## User scenario

settings-display

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

With Nerd Font set to never, all borders remain single-line rectangular (┌─┐) everywhere, including when a form control is focused

## Actual

After Apply session with nerdfont=never the settings panel border is rectangular (┌─┐), but as soon as a form control (selector or checkbox) receives focus the settings panel border is redrawn as double-line (╔═╗) while neighbouring panels stay ┌─┐. The same happens in auto mode when no Nerd Font is detected (step after Apply with auto). In always (rounded) mode the focused border stays single-line rounded (╭╮).

## Impact

In never/auto-without-nerd-font mode the user sees two different border styles on one screen; the never promise of rectangular borders is broken for focused panels, and layout shifts visually when moving focus between buttons and form fields.

## Suggestion

Use the same single-line rectangular border runes for the focused settings panel when nerd font glyphs are unavailable, or mark focus with color only.

## Evidence

- Report: `RPT-01MASCSFFV2EJX9R4Z2BAED1MF`
- Control: `settings.scrollbars`
- `action-log`: `steps.jsonl`
- `screen-step-000016-after`: `screens/step-000016-after.json`

<!-- tasking-ux:fingerprint=042f07c03c64b73cd7a15f7f95c013a7057f4a1d86bc8c2740bc6dd1d7882271 -->
