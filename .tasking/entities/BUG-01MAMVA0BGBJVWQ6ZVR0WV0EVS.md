---
schema: 1
id: BUG-01MAMVA0BGBJVWQ6ZVR0WV0EVS
kind: bug
title: UX fixtures cannot define linked documents
priority: 20
parent: TSK-01MA4QAG6H4S7FWABSGDJ3T3C8
result: '`Fixture` получил опциональный `documents` список с `FixtureDocument{id,title,entity_id,content}`. Валидация отклоняет пустые/duplicate ID, пустой title и unknown entity с точным field path. materializeUXFixture создаёт документы через общий `Service.CreateDocument` после материализации сущностей и timestamps. Тесты покрывают несколько документов на одной сущности, документы на разных сущностях, сохранение entity_id и Unicode Markdown, загрузку YAML, unknown entity и duplicate ID. Пройдены gofmt, go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit ca996c2 Support linked documents in UX fixtures.'
created_at: 2026-12-24T20:19:01.6165772Z
updated_at: 2026-12-24T20:27:35.2654931Z
completed_at: 2026-12-24T20:27:35.2654931Z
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
