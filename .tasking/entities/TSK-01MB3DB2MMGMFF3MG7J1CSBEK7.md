---
schema: 1
id: TSK-01MB3DB2MMGMFF3MG7J1CSBEK7
kind: task
title: Контраст синтаксиса Markdown CodeBlock (chroma monokai/pygments) на фоне ContrastBackground
priority: 50
parent: STO-01MA01WBBSR8NP2KKPSRG7X5X3
created_at: 2026-12-30T12:03:33.140363386Z
updated_at: 2026-12-30T12:03:33.140363386Z
completed_at: null
reopened_at: null
deleted_at: null
---

Найдено при построении матрицы контраста тем (родственная TSK-01MAXWHYK20ANBQYV72D6H8TVZ).

В markdown_code.go / markdown_cache.go `markdownStyles` выбирает сторонний chroma-стиль `monokai` или `pygments` по яркости `PrimitiveBackgroundColor` (`backgroundIsLight`), но фоном CodeBlock задаёт `ContrastBackgroundColor` (`markdown_cache.go:115-118,134-136`). Токены chroma имеют жёсткие hex цвета стиля и не связаны с семантической палитрой Theme.

Замер WCAG 2.1 (порог 4.5:1) репрезентативных токенов (Text, Keyword, KeywordType, Name, NameFunction, NameBuiltin, LiteralString, LiteralNumber, Comment, Operator, Punctuation, Error) на фактическом фоне `ContrastBackgroundColor`:
- default: monokai на `#0000ff` — 5 из 13 токенов ниже 4.5 (min 1.01: Error `#960051` = 1.01, Comment `#75715f` = 1.75, Operator = 2.27, Number = 2.45).
- dark: monokai на `#000000` — min 2.42 (Comment 4.28, Error 2.42).
- light: pygments на `#ffffff` — все 13 >= 4.54 (проходит).
- catppuccin-latte: pygments на `#ccd0da` — Keyword 3.33, LiteralString 4.09, LiteralNumber/Operator 3.72, Comment 2.94 (ниже 4.5).
- catppuccin-frappe: monokai на `#414559` — min 1.09 (5/13 провалов).
- catppuccin-macchiato: monokai на `#363a4f` — min 1.29 (5/13 провалов).
- catppuccin-mocha: monokai на `#313244` — min 1.45 (5/13 провалов).

Цель: кодовые блоки Markdown читаются во всех 7 встроенных темах (и пользовательских темах) с контрастом >= 4.5:1. Варианты решения (выбрать с проверкой): собственный chroma style, отображающий токены на семантические цвета Theme с проверенной парой на `ContrastBackgroundColor` (по аналогии с `lisp_highlight.go`), либо оформление CodeBlock без внешней chroma-палитры (единый `PrimaryTextColor` на проверенном фоне + выделение синтаксиса проверенными парами). Расширить guard-тест и обновить затронутые markdown previews / baselines при смене вида.
