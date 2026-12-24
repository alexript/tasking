---
schema: 1
id: SUB-01MAMXRAF2E7GWVD9XTFJ45JND
kind: subtask
title: Добавить user/project overrides в UX fixture
priority: 640
parent: TSK-01MA4QB9Q2EK4HZ60SSYWH5EN5
result: '`Fixture` получил `configuration.user/project` как YAML mappings с валидацией. Добавлен `config.LoadIsolatedWithOverrides`: user слой сохраняется при каждом reload, project сохраняется через config.Save и остаётся выше user. NewUXApp загружает effective config без изменения глобального XDG/session. Добавлен UX control `settings.sources`. Новый `settings-sources-defaults` v1 содержит user/project overrides и 6 criteria для effective value, source labels, reload, main tree и сохранения entities. Тесты проверяют слои, источники, YAML errors, reload и отсутствие записи вне fixture. Пройдены gofmt, go test ./..., go vet ./..., go build, tasking_validate. Race недоступен на windows/arm64. Код: commit 4129e15 Support configuration layers in UX fixtures.'
created_at: 2026-12-24T21:01:47.8748027Z
updated_at: 2026-12-24T21:13:08.2686606Z
completed_at: 2026-12-24T21:13:08.2686606Z
reopened_at: null
deleted_at: null
---

Добавить воспроизводимые user/project configuration layers в isolated UX sessions и начать settings-sources-defaults: effective values и source labels для user/project overrides.

<!-- tasking-decompose:fingerprint=ec0bae75d817d73da6b4324f5b7ce00cd14a0a953b0bbdf5facc6cfcb776c1c7:index=0 -->
