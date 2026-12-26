# UX report RPT-01MAS7AR7WTKDDTS95VE04QYKW

- Scenario: `regression-plan-newcomer` (version 1)
- Persona: `newcomer`
- Fixture version: 1
- Rules version: 1
- Locale: en-US
- Started: 2026-12-26T13:06:06.719676396Z
- Finished: 2026-12-26T13:17:48.778616069Z
- Goal achieved: true
- End reason: finished

## Summary

Сценарий regression-plan-newcomer выполнен: план «Newcomer regression plan» создан с кейсом Login (steps, Expected «Login works», enabled) — шаги 3-42; ошибка валидации «Error: Enabled case requires at least one step» показана и форма сохранена — шаг 31; прогон с результатом blocked записан со сводкой «Newcomer run summary» (Ctrl+S) — шаги 44-53; история прогонов открыта (regression-run-history) — шаг 54; деталь прогона читается при 80x24, «Expected: Login works» виден на странице плана после ресайза — шаги 56-58; все 3 сущности сохранены. Все 8 критериев достигнуты. Наблюдение FND-000001 (high, accessibility): панель cases в форме плана недостижима клавиатурой — «n add» работает только после клика мышью.

## Success criteria

- `blocked_outcome_visible`: achieved=true; actual: regressions; evidence: `screen-final`
- `case_content_visible`: achieved=true; actual: regression-case-form; evidence: `screen-step-000026-after`
- `entity_preserved`: achieved=true; actual: regressions; evidence: `screen-final`
- `history_visible`: achieved=true; actual: regression-run-history; evidence: `screen-step-000054-after`
- `narrow_history_readable`: achieved=true; actual: regression-case-form; evidence: `screen-step-000026-after`
- `plan_created`: achieved=true; actual: regressions; evidence: `screen-final`
- `run_summary_visible`: achieved=true; actual: regression-run-summary; evidence: `screen-step-000051-after`
- `validation_error_visible`: achieved=true; actual: regression-case-form; evidence: `screen-step-000031-after`

## Steps

### Step 1

- Expectation: The Newcomer login task becomes the selected entity
- Action: click (30,7)
- Timestamp: 2026-12-26T13:06:20.568841601Z
- Evidence: `action-log`, `screen-step-000001-after`, `screen-step-000001-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Newcomer regression epic[-][::-]\\n\\n[#696969]ID:[-] EPI-01MAS7AR7PKGZSHNF1XE5WR7JF\\n[#696969]Kind:[-] [#800080]epic[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MAS7AR7PKGZSHNF1XE5WR7JF\",\"text\":\"tasking\\n[#800080]Research renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Newcomer regression epic[-]\\n[#000000]Newcomer regression story[-]\\n[#000000]Newcomer login task[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Newcomer login task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MAS7AR7Q26MCNK6KVWX4TNQQ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n[#000000:][-:-:-][#000000::-][-:-:-][#000000::-]Create and execute a regression plan for the login[-:-:-][#000000::-] flow.[-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MAS7AR7Q26MCNK6KVWX4TNQQ\",\"text\":\"tasking\\n[#800080]Research renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Newcomer regression epic[-]\\n[#000000]Newcomer regression story[-]\\n[#000000]Newcomer login task[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "EPI-01MAS7AR7PKGZSHNF1XE5WR7JF" → "TSK-01MAS7AR7Q26MCNK6KVWX4TNQQ"
- State `text`: "2f1c72ce5948dd875a61c101a37bba8d6416ffc6bf49b8d67c8294d53bc3a664" → "b8764759b0c4ad3cb2e97d4974381017f5da0d5ec129e2c1e900968f9a74c529"

### Step 2

- Expectation: The regression plan browser opens
- Action: key `g`
- Timestamp: 2026-12-26T13:06:29.344807171Z
- Evidence: `action-log`, `screen-step-000002-after`, `screen-step-000002-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Newcomer login task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MAS7AR7Q26MCNK6KVWX4TNQQ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n[#000000:][-:-:-][#000000::-][-:-:-][#000000::-]Create and execute a regression plan for the login[-:-:-][#000000::-] flow.[-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MAS7AR7Q26MCNK6KVWX4TNQQ\",\"text\":\"tasking\\n[#800080]Research renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Newcomer regression epic[-]\\n[#000000]Newcomer regression story[-]\\n[#000000]Newcomer login task[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Newcomer login task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MAS7AR7Q26MCNK6KVWX4TNQQ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n[#000000:][-:-:-][#000000::-][-:-:-][#000000::-]Create and execute a regression plan for the login[-:-:-][#000000::-] flow.[-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-][#000000::-] [-:-:-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MAS7AR7Q26MCNK6KVWX4TNQQ\",\"text\":\"tasking\\n[#800080]Research renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Newcomer regression epic[-]\\n[#000000]Newcomer regression story[-]\\n[#000000]Newcomer login task[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "regressions"
- State `state.mode`: "main" → "regressions"
- State `text`: "b8764759b0c4ad3cb2e97d4974381017f5da0d5ec129e2c1e900968f9a74c529" → "de1e4617c4b251ac70148a626c667254251cabd79256a3d997b451b71091e107"

### Step 3

- Expectation: A new regression plan form opens
- Action: key `Insert`
- Timestamp: 2026-12-26T13:06:39.226245089Z
- Evidence: `action-log`, `screen-step-000003-after`, `screen-step-000003-before`
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":16,\"y\":3,\"visible\":true}"
- State `page`: "regressions" → "regression-plan-form"
- State `state.mode`: "regressions" → "regression-plan-form"
- State `text`: "de1e4617c4b251ac70148a626c667254251cabd79256a3d997b451b71091e107" → "5e89a6c7c462106e0cad69cb7c6c6f66bc6f7be4909e75553766d9c71514cdc2"

### Step 4

- Expectation: The Title field shows Newcomer regression plan
- Action: text "Newcomer regression plan"
- Timestamp: 2026-12-26T13:06:51.347388072Z
- Evidence: `action-log`, `screen-step-000004-after`, `screen-step-000004-before`
- State `cursor`: "{\"x\":16,\"y\":3,\"visible\":true}" → "{\"x\":40,\"y\":3,\"visible\":true}"
- State `text`: "5e89a6c7c462106e0cad69cb7c6c6f66bc6f7be4909e75553766d9c71514cdc2" → "655e3e3dd95a40b7fa181cb186d427f38a0638a6fe6847f0099e8cf91414831a"

### Step 5

- Expectation: A new case row appears in the cases panel
- Action: key `n`
- Timestamp: 2026-12-26T13:07:03.854079043Z
- Evidence: `action-log`, `screen-step-000005-after`, `screen-step-000005-before`
- State `cursor`: "{\"x\":40,\"y\":3,\"visible\":true}" → "{\"x\":41,\"y\":3,\"visible\":true}"
- State `text`: "655e3e3dd95a40b7fa181cb186d427f38a0638a6fe6847f0099e8cf91414831a" → "5b8f72ec6e5ef153af18daf16b4f0c312cfe7b07298836b249c23e8bfb72c96d"

### Step 6

- Expectation: The extra n is removed from the Title field
- Action: key `Backspace`
- Timestamp: 2026-12-26T13:07:12.002391484Z
- Evidence: `action-log`, `screen-step-000006-after`, `screen-step-000006-before`
- State `cursor`: "{\"x\":41,\"y\":3,\"visible\":true}" → "{\"x\":40,\"y\":3,\"visible\":true}"
- State `text`: "5b8f72ec6e5ef153af18daf16b4f0c312cfe7b07298836b249c23e8bfb72c96d" → "655e3e3dd95a40b7fa181cb186d427f38a0638a6fe6847f0099e8cf91414831a"

### Step 7

- Expectation: Focus moves to the cases panel
- Action: click (30,29)
- Timestamp: 2026-12-26T13:07:20.073672984Z
- Evidence: `action-log`, `screen-step-000007-after`, `screen-step-000007-before`

### Step 8

- Expectation: Focus moves to the next field (Description or cases panel)
- Action: key `Tab`
- Timestamp: 2026-12-26T13:07:29.926306589Z
- Evidence: `action-log`, `screen-step-000008-after`, `screen-step-000008-before`
- State `cursor`: "{\"x\":40,\"y\":3,\"visible\":true}" → "{\"x\":16,\"y\":5,\"visible\":true}"

### Step 9

- Expectation: The Description field is filled
- Action: text "Regression plan for the login flow of the newcomer task."
- Timestamp: 2026-12-26T13:07:39.683390852Z
- Evidence: `action-log`, `screen-step-000009-after`, `screen-step-000009-before`
- State `cursor`: "{\"x\":16,\"y\":5,\"visible\":true}" → "{\"x\":72,\"y\":5,\"visible\":true}"
- State `text`: "655e3e3dd95a40b7fa181cb186d427f38a0638a6fe6847f0099e8cf91414831a" → "52b6fa5de7c024e415b10fc908e8b9ee6d46a0305bbf7f7f9d45be832f9f6dff"

### Step 10

- Expectation: Focus moves to the cases panel
- Action: key `Tab`
- Timestamp: 2026-12-26T13:07:46.814536826Z
- Evidence: `action-log`, `screen-step-000010-after`, `screen-step-000010-before`
- State `cursor`: "{\"x\":72,\"y\":5,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"

### Step 11

- Expectation: A new case edit form opens
- Action: key `n`
- Timestamp: 2026-12-26T13:07:55.384941735Z
- Evidence: `action-log`, `screen-step-000011-after`, `screen-step-000011-before`

### Step 12

- Expectation: The cases panel gains focus
- Action: click (60,28)
- Timestamp: 2026-12-26T13:08:05.40218507Z
- Evidence: `action-log`, `screen-step-000012-after`, `screen-step-000012-before`

### Step 13

- Expectation: Focus cycles to the next form field
- Action: key `Tab`
- Timestamp: 2026-12-26T13:08:37.900389874Z
- Evidence: `action-log`, `screen-step-000013-after`, `screen-step-000013-before`

### Step 14

- Expectation: The form attempts to save; either the plan saves or a validation error appears
- Action: key `Enter`
- Timestamp: 2026-12-26T13:08:56.981579238Z
- Evidence: `action-log`, `screen-step-000014-after`, `screen-step-000014-before`
- State `page`: "regression-plan-form" → "regression-plan-form-confirm"
- State `state.mode`: "regression-plan-form" → "regression-plan-form-confirm"
- State `text`: "52b6fa5de7c024e415b10fc908e8b9ee6d46a0305bbf7f7f9d45be832f9f6dff" → "275fb994ce8d4f2a2cee5a38321acb03e4060b9605094cf4039bdf03a7e751b7"

### Step 15

- Expectation: The confirmation dialog closes and the plan form remains open
- Action: key `Escape`
- Timestamp: 2026-12-26T13:09:07.260231361Z
- Evidence: `action-log`, `screen-step-000015-after`, `screen-step-000015-before`
- State `page`: "regression-plan-form-confirm" → "regression-plan-form"
- State `state.mode`: "regression-plan-form-confirm" → "regression-plan-form"
- State `text`: "275fb994ce8d4f2a2cee5a38321acb03e4060b9605094cf4039bdf03a7e751b7" → "52b6fa5de7c024e415b10fc908e8b9ee6d46a0305bbf7f7f9d45be832f9f6dff"

### Step 16

- Expectation: If n is handled globally, a new case form opens
- Action: key `n`
- Timestamp: 2026-12-26T13:09:22.931608443Z
- Evidence: `action-log`, `screen-step-000016-after`, `screen-step-000016-before`

### Step 17

- Expectation: Focus moves backward toward the Save button or cases panel
- Action: key `Shift+Tab`
- Timestamp: 2026-12-26T13:09:32.018173697Z
- Evidence: `action-log`, `screen-step-000017-after`, `screen-step-000017-before`

### Step 18

- Expectation: A new case form opens if focus reached the cases panel
- Action: key `n`
- Timestamp: 2026-12-26T13:09:39.025164543Z
- Evidence: `action-log`, `screen-step-000018-after`, `screen-step-000018-before`

### Step 19

- Expectation: The cases table gains focus
- Action: click (10,30)
- Timestamp: 2026-12-26T13:09:55.012591573Z
- Evidence: `action-log`, `screen-step-000019-after`, `screen-step-000019-before`
- State `text`: "52b6fa5de7c024e415b10fc908e8b9ee6d46a0305bbf7f7f9d45be832f9f6dff" → "408e39232b5ed42fb0035b0a7538fc8864601d01ffcbee3cb2587693cdeb4ea0"

### Step 20

- Expectation: A new case edit form opens
- Action: key `n`
- Timestamp: 2026-12-26T13:10:06.015870069Z
- Evidence: `action-log`, `screen-step-000020-after`, `screen-step-000020-before`
- State `text`: "408e39232b5ed42fb0035b0a7538fc8864601d01ffcbee3cb2587693cdeb4ea0" → "6b5f691356a5c013054eeafbcaeae82bd882f72b2abe5b79e59a236b624d60dd"

### Step 21

- Expectation: The case edit form opens
- Action: key `Enter`
- Timestamp: 2026-12-26T13:10:23.5947007Z
- Evidence: `action-log`, `screen-step-000021-after`, `screen-step-000021-before`
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":16,\"y\":3,\"visible\":true}"
- State `page`: "regression-plan-form" → "regression-case-form"
- State `state.mode`: "regression-plan-form" → "regression-case-form"
- State `text`: "6b5f691356a5c013054eeafbcaeae82bd882f72b2abe5b79e59a236b624d60dd" → "85858f78ea235f35d24a0a312a23500855c8a6dc474d1b67a9f89e71b386b1a6"

### Step 22

- Expectation: The Title field shows Login
- Action: text "Login"
- Timestamp: 2026-12-26T13:10:38.4085063Z
- Evidence: `action-log`, `screen-step-000022-after`, `screen-step-000022-before`
- State `cursor`: "{\"x\":16,\"y\":3,\"visible\":true}" → "{\"x\":21,\"y\":3,\"visible\":true}"
- State `text`: "85858f78ea235f35d24a0a312a23500855c8a6dc474d1b67a9f89e71b386b1a6" → "8e38e581a82130e4ae38e16090f58e09d67bc262e73a1af0ab89714cd7875401"

### Step 23

- Expectation: Focus moves to Preconditions
- Action: key `Tab`
- Timestamp: 2026-12-26T13:10:47.281680233Z
- Evidence: `action-log`, `screen-step-000023-after`, `screen-step-000023-before`
- State `cursor`: "{\"x\":21,\"y\":3,\"visible\":true}" → "{\"x\":16,\"y\":5,\"visible\":true}"

### Step 24

- Expectation: Focus moves to Steps
- Action: key `Tab`
- Timestamp: 2026-12-26T13:10:54.558240285Z
- Evidence: `action-log`, `screen-step-000024-after`, `screen-step-000024-before`
- State `cursor`: "{\"x\":16,\"y\":5,\"visible\":true}" → "{\"x\":16,\"y\":11,\"visible\":true}"

### Step 25

- Expectation: Focus moves to Expected
- Action: key `Tab`
- Timestamp: 2026-12-26T13:11:02.055768806Z
- Evidence: `action-log`, `screen-step-000025-after`, `screen-step-000025-before`
- State `cursor`: "{\"x\":16,\"y\":11,\"visible\":true}" → "{\"x\":16,\"y\":17,\"visible\":true}"

### Step 26

- Expectation: The Expected field shows Login works
- Action: text "Login works"
- Timestamp: 2026-12-26T13:11:07.988929341Z
- Evidence: `action-log`, `screen-step-000026-after`, `screen-step-000026-before`
- State `cursor`: "{\"x\":16,\"y\":17,\"visible\":true}" → "{\"x\":27,\"y\":17,\"visible\":true}"
- State `text`: "8e38e581a82130e4ae38e16090f58e09d67bc262e73a1af0ab89714cd7875401" → "064bd6536a73cec631e948cc61d406504756e9c8e05441a9fa51e279abd0c1e9"

### Step 27

- Expectation: Focus moves to Priority
- Action: key `Tab`
- Timestamp: 2026-12-26T13:11:16.389761146Z
- Evidence: `action-log`, `screen-step-000027-after`, `screen-step-000027-before`
- State `cursor`: "{\"x\":27,\"y\":17,\"visible\":true}" → "{\"x\":16,\"y\":23,\"visible\":true}"

### Step 28

- Expectation: Focus moves to Enabled
- Action: key `Tab`
- Timestamp: 2026-12-26T13:11:23.539820948Z
- Evidence: `action-log`, `screen-step-000028-after`, `screen-step-000028-before`
- State `cursor`: "{\"x\":16,\"y\":23,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"

### Step 29

- Expectation: The Enabled checkbox becomes checked
- Action: key `Space`
- Timestamp: 2026-12-26T13:11:32.082744073Z
- Evidence: `action-log`, `screen-step-000029-after`, `screen-step-000029-before`
- State `text`: "064bd6536a73cec631e948cc61d406504756e9c8e05441a9fa51e279abd0c1e9" → "0b9f0e367078b0aa4e4081084ec3f06ad0290375dff4881c963f21286a15c735"

### Step 30

- Expectation: Focus moves to the Save button
- Action: key `Tab`
- Timestamp: 2026-12-26T13:11:41.130627669Z
- Evidence: `action-log`, `screen-step-000030-after`, `screen-step-000030-before`

### Step 31

- Expectation: A validation error about the empty steps appears and the form is preserved
- Action: key `Enter`
- Timestamp: 2026-12-26T13:11:49.679184794Z
- Evidence: `action-log`, `screen-step-000031-after`, `screen-step-000031-before`
- State `status.level`: "info" → "error"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → "Error: Enabled case requires at least one step"
- State `text`: "0b9f0e367078b0aa4e4081084ec3f06ad0290375dff4881c963f21286a15c735" → "e5ff818c1eaa43ea107b83f89bd47d7829f4728d2a7dd4c1a540b4479d2fa745"

### Step 32

- Expectation: Focus moves from Save backward
- Action: key `Shift+Tab`
- Timestamp: 2026-12-26T13:12:02.467636189Z
- Evidence: `action-log`, `screen-step-000032-after`, `screen-step-000032-before`
- State `status.level`: "error" → "info"
- State `status.text`: "Error: Enabled case requires at least one step" → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys "
- State `text`: "e5ff818c1eaa43ea107b83f89bd47d7829f4728d2a7dd4c1a540b4479d2fa745" → "0b9f0e367078b0aa4e4081084ec3f06ad0290375dff4881c963f21286a15c735"

### Step 33

- Expectation: Focus moves backward one field
- Action: key `Shift+Tab`
- Timestamp: 2026-12-26T13:12:12.673744412Z
- Evidence: `action-log`, `screen-step-000033-after`, `screen-step-000033-before`
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":16,\"y\":23,\"visible\":true}"

### Step 34

- Expectation: Focus moves to Expected
- Action: key `Shift+Tab`
- Timestamp: 2026-12-26T13:12:20.648410729Z
- Evidence: `action-log`, `screen-step-000034-after`, `screen-step-000034-before`
- State `cursor`: "{\"x\":16,\"y\":23,\"visible\":true}" → "{\"x\":27,\"y\":17,\"visible\":true}"

### Step 35

- Expectation: Focus moves to Steps
- Action: key `Shift+Tab`
- Timestamp: 2026-12-26T13:12:33.007608705Z
- Evidence: `action-log`, `screen-step-000035-after`, `screen-step-000035-before`
- State `cursor`: "{\"x\":27,\"y\":17,\"visible\":true}" → "{\"x\":16,\"y\":11,\"visible\":true}"

### Step 36

- Expectation: The Steps field shows Open login page
- Action: text "Open login page"
- Timestamp: 2026-12-26T13:12:39.637583484Z
- Evidence: `action-log`, `screen-step-000036-after`, `screen-step-000036-before`
- State `cursor`: "{\"x\":16,\"y\":11,\"visible\":true}" → "{\"x\":31,\"y\":11,\"visible\":true}"
- State `text`: "0b9f0e367078b0aa4e4081084ec3f06ad0290375dff4881c963f21286a15c735" → "4a31ad1d5cb1af66bc5e6ac8233305761217a0350f3639ceb4e4aa456d5e15e7"

### Step 37

- Expectation: Focus moves to Expected
- Action: key `Tab`
- Timestamp: 2026-12-26T13:12:46.503859971Z
- Evidence: `action-log`, `screen-step-000037-after`, `screen-step-000037-before`
- State `cursor`: "{\"x\":31,\"y\":11,\"visible\":true}" → "{\"x\":27,\"y\":17,\"visible\":true}"

### Step 38

- Expectation: Focus moves to Priority
- Action: key `Tab`
- Timestamp: 2026-12-26T13:12:53.081218946Z
- Evidence: `action-log`, `screen-step-000038-after`, `screen-step-000038-before`
- State `cursor`: "{\"x\":27,\"y\":17,\"visible\":true}" → "{\"x\":16,\"y\":23,\"visible\":true}"

### Step 39

- Expectation: Focus moves to Enabled
- Action: key `Tab`
- Timestamp: 2026-12-26T13:13:00.337789364Z
- Evidence: `action-log`, `screen-step-000039-after`, `screen-step-000039-before`
- State `cursor`: "{\"x\":16,\"y\":23,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"

### Step 40

- Expectation: Focus moves to Save
- Action: key `Tab`
- Timestamp: 2026-12-26T13:13:07.340762491Z
- Evidence: `action-log`, `screen-step-000040-after`, `screen-step-000040-before`

### Step 41

- Expectation: The case is saved and the plan form reappears with the Login case listed
- Action: key `Enter`
- Timestamp: 2026-12-26T13:13:16.044234705Z
- Evidence: `action-log`, `screen-step-000041-after`, `screen-step-000041-before`
- State `page`: "regression-case-form" → "regression-plan-form"
- State `state.mode`: "regression-case-form" → "regression-plan-form"
- State `text`: "4a31ad1d5cb1af66bc5e6ac8233305761217a0350f3639ceb4e4aa456d5e15e7" → "ddecb4f2e321765e68fe0ad148a1503b6c0c6742b5562a31f363dc6e4f718589"

### Step 42

- Expectation: The plan is saved and the regression browser shows the new plan
- Action: click (51,11)
- Timestamp: 2026-12-26T13:13:28.797349251Z
- Evidence: `action-log`, `screen-step-000042-after`, `screen-step-000042-before`
- State `page`: "regression-plan-form" → "regressions"
- State `state.mode`: "regression-plan-form" → "regressions"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → "Regression plan saved"
- State `text`: "ddecb4f2e321765e68fe0ad148a1503b6c0c6742b5562a31f363dc6e4f718589" → "260f2ec285c4217c9d9d137464d7c4b0942c0bbd999179a152f5a9df8c2991e1"

### Step 43

- Expectation: The plan opens with its cases
- Action: key `Enter`
- Timestamp: 2026-12-26T13:13:44.586107769Z
- Evidence: `action-log`, `screen-step-000043-after`, `screen-step-000043-before`
- State `page`: "regressions" → "regression-plan"
- State `state.mode`: "regressions" → "regression-plan"
- State `status.text`: "Regression plan saved" → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys "
- State `text`: "260f2ec285c4217c9d9d137464d7c4b0942c0bbd999179a152f5a9df8c2991e1" → "90c6f4587d5ff72532ca4e8deb3a21605da532f09802705c569caa99990b2ac5"

### Step 44

- Expectation: The run form opens for recording results
- Action: key `r`
- Timestamp: 2026-12-26T13:13:57.942926103Z
- Evidence: `action-log`, `screen-step-000044-after`, `screen-step-000044-before`
- State `page`: "regression-plan" → "regression-run"
- State `state.mode`: "regression-plan" → "regression-run"
- State `text`: "90c6f4587d5ff72532ca4e8deb3a21605da532f09802705c569caa99990b2ac5" → "1b76f6fa80d98feefc724bb93bba92a5662d6b27cf7becb7927dc6931ce46d66"

### Step 45

- Expectation: The Login case is marked blocked and the counters update
- Action: key `b`
- Timestamp: 2026-12-26T13:14:10.87699489Z
- Evidence: `action-log`, `screen-step-000045-after`, `screen-step-000045-before`
- State `text`: "1b76f6fa80d98feefc724bb93bba92a5662d6b27cf7becb7927dc6931ce46d66" → "3ad72b4b0fc09498a80dbbbe5dc882ea7666011981a1bc1b5f7fe4dfc3706307"

### Step 46

- Expectation: The run screen closes, possibly prompting for a run summary
- Action: key `Escape`
- Timestamp: 2026-12-26T13:14:23.047078566Z
- Evidence: `action-log`, `screen-step-000046-after`, `screen-step-000046-before`
- State `page`: "regression-run" → "regression-run-confirm"
- State `state.mode`: "regression-run" → "regression-run-confirm"
- State `text`: "3ad72b4b0fc09498a80dbbbe5dc882ea7666011981a1bc1b5f7fe4dfc3706307" → "1878e7be312a68bb3a3622f3363598d93e9f7f13ba77cb658f01fa5dbf0c5a6d"

### Step 47

- Expectation: Focus moves to the Cancel button of the dialog
- Action: key `Tab`
- Timestamp: 2026-12-26T13:14:38.504892035Z
- Evidence: `action-log`, `screen-step-000047-after`, `screen-step-000047-before`

### Step 48

- Expectation: The dialog closes and the run screen returns
- Action: key `Enter`
- Timestamp: 2026-12-26T13:14:48.569045477Z
- Evidence: `action-log`, `screen-step-000048-after`, `screen-step-000048-before`
- State `page`: "regression-run-confirm" → "regression-run"
- State `state.mode`: "regression-run-confirm" → "regression-run"
- State `text`: "1878e7be312a68bb3a3622f3363598d93e9f7f13ba77cb658f01fa5dbf0c5a6d" → "3ad72b4b0fc09498a80dbbbe5dc882ea7666011981a1bc1b5f7fe4dfc3706307"

### Step 49

- Expectation: The run is recorded or a summary prompt appears
- Action: key `w`
- Timestamp: 2026-12-26T13:15:01.242344046Z
- Evidence: `action-log`, `screen-step-000049-after`, `screen-step-000049-before`

### Step 50

- Expectation: The run advances or completes with a summary prompt
- Action: key `n`
- Timestamp: 2026-12-26T13:15:15.59375621Z
- Evidence: `action-log`, `screen-step-000050-after`, `screen-step-000050-before`
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":1,\"y\":2,\"visible\":true}"
- State `page`: "regression-run" → "regression-run-summary"
- State `state.mode`: "regression-run" → "regression-run-summary"
- State `text`: "3ad72b4b0fc09498a80dbbbe5dc882ea7666011981a1bc1b5f7fe4dfc3706307" → "f0655dc717096c17d3e594b4877fa98a8adaf889fcadd721844188e26a614c19"

### Step 51

- Expectation: The summary contains the text Newcomer run summary
- Action: text "Newcomer run summary"
- Timestamp: 2026-12-26T13:15:34.090823956Z
- Evidence: `action-log`, `screen-step-000051-after`, `screen-step-000051-before`
- State `cursor`: "{\"x\":1,\"y\":2,\"visible\":true}" → "{\"x\":21,\"y\":2,\"visible\":true}"
- State `text`: "f0655dc717096c17d3e594b4877fa98a8adaf889fcadd721844188e26a614c19" → "d510bcfad7b50b716e0f81776db57bed2146406bb48f3fa707e5dc2a404cfe91"

### Step 52

- Expectation: The summary text is on its own line above the plan heading
- Action: key `Enter`
- Timestamp: 2026-12-26T13:15:46.938939668Z
- Evidence: `action-log`, `screen-step-000052-after`, `screen-step-000052-before`
- State `cursor`: "{\"x\":21,\"y\":2,\"visible\":true}" → "{\"x\":1,\"y\":3,\"visible\":true}"
- State `text`: "d510bcfad7b50b716e0f81776db57bed2146406bb48f3fa707e5dc2a404cfe91" → "3b704ee305ec4fb44ca0b2dd067db7fdab3e1eb86e5df325e5c4deed0b95375d"

### Step 53

- Expectation: The run is recorded and the plan view shows the blocked outcome
- Action: key `Ctrl+S`
- Timestamp: 2026-12-26T13:15:56.300621391Z
- Evidence: `action-log`, `screen-step-000053-after`, `screen-step-000053-before`
- State `cursor`: "{\"x\":1,\"y\":3,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `page`: "regression-run-summary" → "regression-plan"
- State `state.mode`: "regression-run-summary" → "regression-plan"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → "Regression run recorded"
- State `text`: "3b704ee305ec4fb44ca0b2dd067db7fdab3e1eb86e5df325e5c4deed0b95375d" → "c45b8a8de2a10b09879052362c8c97c9985a8a3bf29cb426fe38d0fe7b2fe96f"

### Step 54

- Expectation: The run history page opens
- Action: key `h`
- Timestamp: 2026-12-26T13:16:06.309234729Z
- Evidence: `action-log`, `screen-step-000054-after`, `screen-step-000054-before`
- State `page`: "regression-plan" → "regression-run-history"
- State `state.mode`: "regression-plan" → "regression-run-history"
- State `status.text`: "Regression run recorded" → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys "
- State `text`: "c45b8a8de2a10b09879052362c8c97c9985a8a3bf29cb426fe38d0fe7b2fe96f" → "0cda369935399db0c54da5f4bda062e893111f5edf3d42a680cc97c546e130c4"

### Step 55

- Expectation: The recorded run detail opens with the summary
- Action: key `Enter`
- Timestamp: 2026-12-26T13:16:22.140422332Z
- Evidence: `action-log`, `screen-step-000055-after`, `screen-step-000055-before`
- State `page`: "regression-run-history" → "regression-run-detail"
- State `state.mode`: "regression-run-history" → "regression-run-detail"
- State `text`: "0cda369935399db0c54da5f4bda062e893111f5edf3d42a680cc97c546e130c4" → "49a790f8ca040f37e94bc5fa9bd17c8e11e501ce5c4168780b228707f2925fc2"

### Step 56

- Expectation: The run detail remains readable at 80x24
- Action: resize 80x24
- Timestamp: 2026-12-26T13:16:42.547917899Z
- Evidence: `action-log`, `screen-step-000056-after`, `screen-step-000056-before`
- State `height`: "40" → "24"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 age … ? all keys "
- State `text`: "49a790f8ca040f37e94bc5fa9bd17c8e11e501ce5c4168780b228707f2925fc2" → "343e52ec297868491b45081e2a9151b53bd838a84d641ce39059792157b11354"
- State `width`: "120" → "80"

### Step 57

- Expectation: Back to the run history page
- Action: key `Escape`
- Timestamp: 2026-12-26T13:16:57.454418063Z
- Evidence: `action-log`, `screen-step-000057-after`, `screen-step-000057-before`
- State `page`: "regression-run-detail" → "regression-run-history"
- State `state.mode`: "regression-run-detail" → "regression-run-history"
- State `text`: "343e52ec297868491b45081e2a9151b53bd838a84d641ce39059792157b11354" → "ffa152d3e8ac8e90540cb91046c6fa9c4237ebb7ee0ec3e175234f517f695d50"

### Step 58

- Expectation: Back to the plan view showing the case with Expected Login works at 80x24
- Action: key `Escape`
- Timestamp: 2026-12-26T13:17:07.399878719Z
- Evidence: `action-log`, `screen-step-000058-after`, `screen-step-000058-before`
- State `page`: "regression-run-history" → "regression-plan"
- State `state.mode`: "regression-run-history" → "regression-plan"
- State `text`: "ffa152d3e8ac8e90540cb91046c6fa9c4237ebb7ee0ec3e175234f517f695d50" → "871cff4f280c2c07d068ddb8fa305d46adc694206fdd56e438affa8e236e3556"

### Step 59

- Expectation: Back to the regression plans browser
- Action: key `Escape`
- Timestamp: 2026-12-26T13:17:34.456814128Z
- Evidence: `action-log`, `screen-step-000059-after`, `screen-step-000059-before`
- State `page`: "regression-plan" → "regressions"
- State `state.mode`: "regression-plan" → "regressions"
- State `text`: "871cff4f280c2c07d068ddb8fa305d46adc694206fdd56e438affa8e236e3556" → "ccee6567185182408d671d5367319da33df3ab401671e72b519ff26b932f95bb"

## Findings

### FND-000001

- Origin: agent
- Category: accessibility
- Severity: high
- Screen: `regression-plan`
- Control: `regression-plan-form.cases`
- Expected: Подсказанная клавиша n add работает с клавиатуры: панель cases достижима через Tab (или n обрабатывается глобально на экране формы)
- Actual: В форме плана (regression-plan-form) клавиша n не добавляет кейс, когда фокус в полях формы или на кнопках (шаги 11, 16, 18); Tab проходит только по полям формы и кнопкам, панель cases в цикл фокуса не входит. Кейс добавился только после клика мышью по панели cases (шаг 19-20). Подсказка «n add» при этом видна всегда
- Impact: Пользователь клавиатуры не может добавить кейс в план: единственный путь — мышь. Подсказка обещает n add, но клавиша молча игнорируется
- Suggestion: Включить cases-панель в цикл фокуса формы (Tab) либо обрабатывать n/Enter в InputCapture экрана независимо от фокуса внутри формы
- Fingerprint: `9238e8ea9f7510f7c8fa2adb680dabe622a69bfe4eda86bb20d38829c10e81b9`
<!-- tasking-ux:fingerprint=9238e8ea9f7510f7c8fa2adb680dabe622a69bfe4eda86bb20d38829c10e81b9 -->
- Evidence: `action-log`, `screen-step-000058-after`

## Service events


## Evidence

- `action-log` (steps): `steps.jsonl`
- `screen-final` (snapshot): `screens/final.json` — Final screen
- `screen-initial` (snapshot): `screens/initial.json` — Initial screen
- `screen-step-000001-after` (snapshot): `screens/step-000001-after.json`, step 1 — After step
- `screen-step-000001-before` (snapshot): `screens/step-000001-before.json`, step 1 — Before step
- `screen-step-000002-after` (snapshot): `screens/step-000002-after.json`, step 2 — After step
- `screen-step-000002-before` (snapshot): `screens/step-000002-before.json`, step 2 — Before step
- `screen-step-000003-after` (snapshot): `screens/step-000003-after.json`, step 3 — After step
- `screen-step-000003-before` (snapshot): `screens/step-000003-before.json`, step 3 — Before step
- `screen-step-000004-after` (snapshot): `screens/step-000004-after.json`, step 4 — After step
- `screen-step-000004-before` (snapshot): `screens/step-000004-before.json`, step 4 — Before step
- `screen-step-000005-after` (snapshot): `screens/step-000005-after.json`, step 5 — After step
- `screen-step-000005-before` (snapshot): `screens/step-000005-before.json`, step 5 — Before step
- `screen-step-000006-after` (snapshot): `screens/step-000006-after.json`, step 6 — After step
- `screen-step-000006-before` (snapshot): `screens/step-000006-before.json`, step 6 — Before step
- `screen-step-000007-after` (snapshot): `screens/step-000007-after.json`, step 7 — After step
- `screen-step-000007-before` (snapshot): `screens/step-000007-before.json`, step 7 — Before step
- `screen-step-000008-after` (snapshot): `screens/step-000008-after.json`, step 8 — After step
- `screen-step-000008-before` (snapshot): `screens/step-000008-before.json`, step 8 — Before step
- `screen-step-000009-after` (snapshot): `screens/step-000009-after.json`, step 9 — After step
- `screen-step-000009-before` (snapshot): `screens/step-000009-before.json`, step 9 — Before step
- `screen-step-000010-after` (snapshot): `screens/step-000010-after.json`, step 10 — After step
- `screen-step-000010-before` (snapshot): `screens/step-000010-before.json`, step 10 — Before step
- `screen-step-000011-after` (snapshot): `screens/step-000011-after.json`, step 11 — After step
- `screen-step-000011-before` (snapshot): `screens/step-000011-before.json`, step 11 — Before step
- `screen-step-000012-after` (snapshot): `screens/step-000012-after.json`, step 12 — After step
- `screen-step-000012-before` (snapshot): `screens/step-000012-before.json`, step 12 — Before step
- `screen-step-000013-after` (snapshot): `screens/step-000013-after.json`, step 13 — After step
- `screen-step-000013-before` (snapshot): `screens/step-000013-before.json`, step 13 — Before step
- `screen-step-000014-after` (snapshot): `screens/step-000014-after.json`, step 14 — After step
- `screen-step-000014-before` (snapshot): `screens/step-000014-before.json`, step 14 — Before step
- `screen-step-000015-after` (snapshot): `screens/step-000015-after.json`, step 15 — After step
- `screen-step-000015-before` (snapshot): `screens/step-000015-before.json`, step 15 — Before step
- `screen-step-000016-after` (snapshot): `screens/step-000016-after.json`, step 16 — After step
- `screen-step-000016-before` (snapshot): `screens/step-000016-before.json`, step 16 — Before step
- `screen-step-000017-after` (snapshot): `screens/step-000017-after.json`, step 17 — After step
- `screen-step-000017-before` (snapshot): `screens/step-000017-before.json`, step 17 — Before step
- `screen-step-000018-after` (snapshot): `screens/step-000018-after.json`, step 18 — After step
- `screen-step-000018-before` (snapshot): `screens/step-000018-before.json`, step 18 — Before step
- `screen-step-000019-after` (snapshot): `screens/step-000019-after.json`, step 19 — After step
- `screen-step-000019-before` (snapshot): `screens/step-000019-before.json`, step 19 — Before step
- `screen-step-000020-after` (snapshot): `screens/step-000020-after.json`, step 20 — After step
- `screen-step-000020-before` (snapshot): `screens/step-000020-before.json`, step 20 — Before step
- `screen-step-000021-after` (snapshot): `screens/step-000021-after.json`, step 21 — After step
- `screen-step-000021-before` (snapshot): `screens/step-000021-before.json`, step 21 — Before step
- `screen-step-000022-after` (snapshot): `screens/step-000022-after.json`, step 22 — After step
- `screen-step-000022-before` (snapshot): `screens/step-000022-before.json`, step 22 — Before step
- `screen-step-000023-after` (snapshot): `screens/step-000023-after.json`, step 23 — After step
- `screen-step-000023-before` (snapshot): `screens/step-000023-before.json`, step 23 — Before step
- `screen-step-000024-after` (snapshot): `screens/step-000024-after.json`, step 24 — After step
- `screen-step-000024-before` (snapshot): `screens/step-000024-before.json`, step 24 — Before step
- `screen-step-000025-after` (snapshot): `screens/step-000025-after.json`, step 25 — After step
- `screen-step-000025-before` (snapshot): `screens/step-000025-before.json`, step 25 — Before step
- `screen-step-000026-after` (snapshot): `screens/step-000026-after.json`, step 26 — After step
- `screen-step-000026-before` (snapshot): `screens/step-000026-before.json`, step 26 — Before step
- `screen-step-000027-after` (snapshot): `screens/step-000027-after.json`, step 27 — After step
- `screen-step-000027-before` (snapshot): `screens/step-000027-before.json`, step 27 — Before step
- `screen-step-000028-after` (snapshot): `screens/step-000028-after.json`, step 28 — After step
- `screen-step-000028-before` (snapshot): `screens/step-000028-before.json`, step 28 — Before step
- `screen-step-000029-after` (snapshot): `screens/step-000029-after.json`, step 29 — After step
- `screen-step-000029-before` (snapshot): `screens/step-000029-before.json`, step 29 — Before step
- `screen-step-000030-after` (snapshot): `screens/step-000030-after.json`, step 30 — After step
- `screen-step-000030-before` (snapshot): `screens/step-000030-before.json`, step 30 — Before step
- `screen-step-000031-after` (snapshot): `screens/step-000031-after.json`, step 31 — After step
- `screen-step-000031-before` (snapshot): `screens/step-000031-before.json`, step 31 — Before step
- `screen-step-000032-after` (snapshot): `screens/step-000032-after.json`, step 32 — After step
- `screen-step-000032-before` (snapshot): `screens/step-000032-before.json`, step 32 — Before step
- `screen-step-000033-after` (snapshot): `screens/step-000033-after.json`, step 33 — After step
- `screen-step-000033-before` (snapshot): `screens/step-000033-before.json`, step 33 — Before step
- `screen-step-000034-after` (snapshot): `screens/step-000034-after.json`, step 34 — After step
- `screen-step-000034-before` (snapshot): `screens/step-000034-before.json`, step 34 — Before step
- `screen-step-000035-after` (snapshot): `screens/step-000035-after.json`, step 35 — After step
- `screen-step-000035-before` (snapshot): `screens/step-000035-before.json`, step 35 — Before step
- `screen-step-000036-after` (snapshot): `screens/step-000036-after.json`, step 36 — After step
- `screen-step-000036-before` (snapshot): `screens/step-000036-before.json`, step 36 — Before step
- `screen-step-000037-after` (snapshot): `screens/step-000037-after.json`, step 37 — After step
- `screen-step-000037-before` (snapshot): `screens/step-000037-before.json`, step 37 — Before step
- `screen-step-000038-after` (snapshot): `screens/step-000038-after.json`, step 38 — After step
- `screen-step-000038-before` (snapshot): `screens/step-000038-before.json`, step 38 — Before step
- `screen-step-000039-after` (snapshot): `screens/step-000039-after.json`, step 39 — After step
- `screen-step-000039-before` (snapshot): `screens/step-000039-before.json`, step 39 — Before step
- `screen-step-000040-after` (snapshot): `screens/step-000040-after.json`, step 40 — After step
- `screen-step-000040-before` (snapshot): `screens/step-000040-before.json`, step 40 — Before step
- `screen-step-000041-after` (snapshot): `screens/step-000041-after.json`, step 41 — After step
- `screen-step-000041-before` (snapshot): `screens/step-000041-before.json`, step 41 — Before step
- `screen-step-000042-after` (snapshot): `screens/step-000042-after.json`, step 42 — After step
- `screen-step-000042-before` (snapshot): `screens/step-000042-before.json`, step 42 — Before step
- `screen-step-000043-after` (snapshot): `screens/step-000043-after.json`, step 43 — After step
- `screen-step-000043-before` (snapshot): `screens/step-000043-before.json`, step 43 — Before step
- `screen-step-000044-after` (snapshot): `screens/step-000044-after.json`, step 44 — After step
- `screen-step-000044-before` (snapshot): `screens/step-000044-before.json`, step 44 — Before step
- `screen-step-000045-after` (snapshot): `screens/step-000045-after.json`, step 45 — After step
- `screen-step-000045-before` (snapshot): `screens/step-000045-before.json`, step 45 — Before step
- `screen-step-000046-after` (snapshot): `screens/step-000046-after.json`, step 46 — After step
- `screen-step-000046-before` (snapshot): `screens/step-000046-before.json`, step 46 — Before step
- `screen-step-000047-after` (snapshot): `screens/step-000047-after.json`, step 47 — After step
- `screen-step-000047-before` (snapshot): `screens/step-000047-before.json`, step 47 — Before step
- `screen-step-000048-after` (snapshot): `screens/step-000048-after.json`, step 48 — After step
- `screen-step-000048-before` (snapshot): `screens/step-000048-before.json`, step 48 — Before step
- `screen-step-000049-after` (snapshot): `screens/step-000049-after.json`, step 49 — After step
- `screen-step-000049-before` (snapshot): `screens/step-000049-before.json`, step 49 — Before step
- `screen-step-000050-after` (snapshot): `screens/step-000050-after.json`, step 50 — After step
- `screen-step-000050-before` (snapshot): `screens/step-000050-before.json`, step 50 — Before step
- `screen-step-000051-after` (snapshot): `screens/step-000051-after.json`, step 51 — After step
- `screen-step-000051-before` (snapshot): `screens/step-000051-before.json`, step 51 — Before step
- `screen-step-000052-after` (snapshot): `screens/step-000052-after.json`, step 52 — After step
- `screen-step-000052-before` (snapshot): `screens/step-000052-before.json`, step 52 — Before step
- `screen-step-000053-after` (snapshot): `screens/step-000053-after.json`, step 53 — After step
- `screen-step-000053-before` (snapshot): `screens/step-000053-before.json`, step 53 — Before step
- `screen-step-000054-after` (snapshot): `screens/step-000054-after.json`, step 54 — After step
- `screen-step-000054-before` (snapshot): `screens/step-000054-before.json`, step 54 — Before step
- `screen-step-000055-after` (snapshot): `screens/step-000055-after.json`, step 55 — After step
- `screen-step-000055-before` (snapshot): `screens/step-000055-before.json`, step 55 — Before step
- `screen-step-000056-after` (snapshot): `screens/step-000056-after.json`, step 56 — After step
- `screen-step-000056-before` (snapshot): `screens/step-000056-before.json`, step 56 — Before step
- `screen-step-000057-after` (snapshot): `screens/step-000057-after.json`, step 57 — After step
- `screen-step-000057-before` (snapshot): `screens/step-000057-before.json`, step 57 — Before step
- `screen-step-000058-after` (snapshot): `screens/step-000058-after.json`, step 58 — After step
- `screen-step-000058-before` (snapshot): `screens/step-000058-before.json`, step 58 — Before step
- `screen-step-000059-after` (snapshot): `screens/step-000059-after.json`, step 59 — After step
- `screen-step-000059-before` (snapshot): `screens/step-000059-before.json`, step 59 — Before step
- `service-events` (events): `events.jsonl`
