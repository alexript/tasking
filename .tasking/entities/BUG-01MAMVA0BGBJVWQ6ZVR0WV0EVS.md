---
schema: 1
id: BUG-01MAMVA0BGBJVWQ6ZVR0WV0EVS
kind: bug
title: UX fixtures cannot define linked documents
priority: 20
parent: TSK-01MA4QAG6H4S7FWABSGDJ3T3C8
created_at: 2026-12-24T20:19:01.6165772Z
updated_at: 2026-12-24T20:19:01.6165772Z
completed_at: null
reopened_at: null
deleted_at: null
---

## User scenario

documents-list-empty and documents-markdown-view

## Steps to reproduce

Define a UX fixture with linked Markdown documents for an epic, story, task, subtask, and bug.

## Expected

A fixture can declare document title, linked fixture entity, and Markdown content; the isolated service exposes those documents through the normal list/get operations.

## Actual

`Fixture` contains only entities. `NewUXApp` initializes an empty project and materializes no documents, while the TUI document screen only lists existing records and has no creation action.

## Impact

Ready document scenarios cannot verify linked-document lists, Preview, Markdown reading, or empty-versus-populated behavior in an isolated UX session.

## Suggested fix

Add optional fixture documents with entity-reference validation, materialize them through `Service.CreateDocument`, and cover multiple documents, ordering, unknown parents, and Markdown content with tests.
