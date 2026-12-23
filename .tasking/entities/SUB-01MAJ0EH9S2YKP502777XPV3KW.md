---
schema: 1
id: SUB-01MAJ0EH9S2YKP502777XPV3KW
kind: subtask
title: Скрыть корневой узел дерева с сохранением состояния
priority: 10
parent: TSK-01MAHP5J6ZQZT1V2TA7EPGXQ3V
created_at: 2026-12-23T17:51:09.6255488Z
updated_at: 2026-12-23T17:51:09.6255488Z
completed_at: null
reopened_at: null
deleted_at: null
---

Исследовать возможности tview.TreeView и изменить только представление internal/tui так, чтобы проектный корень «tasking» не отображался и не участвовал в навигации. Сохранить выбранный ID, expand/collapse, восстановление состояния и иерархию пользовательских групп. Добавить сценарии tcell.SimulationScreen для видимого верхнего уровня, навигации и состояния. Новые строки добавлять через localetl с последующим validate. Прогнать стандартные Go-проверки.

<!-- tasking-decompose:fingerprint=71595006e3471c612d23b4fcc71aa3f11a416c337191316964cbc422b537151d:index=0 -->
