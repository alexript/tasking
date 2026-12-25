---
schema: 1
id: BUG-01MAQCWM2J536201EPP2E98NEK
kind: bug
title: 'UX dependencies-validation: A UX session started without an explicit locale pins the interface to the canonical en-US locale'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T20:04:46.290981143Z
updated_at: 2026-12-25T20:04:46.290981143Z
completed_at: null
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-validation

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

A UX session started without an explicit locale pins the interface to the canonical en-US locale

## Actual

The session was started without an explicit locale; every snapshot shows the interface in Russian (bindings like "зависимости", status "Ошибка: ... цикл зависимостей"), while AGENTS.md declares the canonical baseline locale is en-US with the scenario default en-US.

## Impact

Baselines recorded from such sessions contain localized text and cannot serve as canonical en-US baselines; criteria matching on English status text (Error:) fail under other locales

## Evidence

- Report: `RPT-01MAQCHTM534XM3E0WJYC7QN34`
- `action-log`: `steps.jsonl`
- `screen-step-000021-after`: `screens/step-000021-after.json`

<!-- tasking-ux:fingerprint=a66a9ff928cb0511da68561ee7ff39286299bb6bce5f17dcb9d76c844c29db8a -->
