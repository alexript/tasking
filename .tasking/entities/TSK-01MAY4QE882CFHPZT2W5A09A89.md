---
schema: 1
id: TSK-01MAY4QE882CFHPZT2W5A09A89
kind: task
title: Машина состояний вместо PollEvent
priority: 4000
parent: STO-01MAY4PKYNWHAY5W3RE8SSH71H
depends_on:
    - TSK-01MAY4Q511M23YNDD593WQP7E8
created_at: 2026-12-28T10:56:48.904969632Z
updated_at: 2026-12-28T10:57:06.986200433Z
completed_at: null
reopened_at: null
deleted_at: null
---

Переписать три блокирующих цикла termbox.PollEvent в input.go (основной цикл, yes/no промпты, минибуфер M-x) как асинхронную машину состояний: gomacs не тормозит горутину ввода, а потребляет события по одному; промпты живут в состоянии и рендерятся в регионе виджета; без блокировки event loop tview.
