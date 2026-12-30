# UX report RPT-01MB4AF1ZZGKSZYTWPNVRYDCD8

- Scenario: `dependencies-edit` (version 1)
- Persona: `newcomer`
- Fixture version: 1
- Rules version: 1
- Locale: en-US
- Started: 2026-12-30T20:32:32.259455291Z
- Finished: 2026-12-30T20:32:33.312541856Z
- Goal achieved: true
- End reason: finished

## Summary

Fresh interactive session for dependencies-edit on contextual hints build

## Success criteria

- `blocked_jump`: achieved=true; actual: [::b][#800080]Work task[-][::-]

[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#008080]blocked[-]

; evidence: `screen-final`
- `blocked_state_visible`: achieved=true; actual: [::b][#800080]Work task[-][::-]

[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#008080]blocked[-]

; evidence: `screen-final`
- `close_preserves_relations`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]
- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `dependency_jump`: achieved=true; actual: [::b][#800080]Existing dependency[-][::-]

[#696969]ID:[-] TSK-01MB4AF1ZBCN8P4SWT0AM44Z13
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#696969]open[-]

; evidence: `screen-step-000050-after`
- `editor_opens`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `enter_candidate_added`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]
- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `enter_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `entity_count_preserved`: achieved=true; actual: main; evidence: `screen-final`
- `existing_dependency_preserved`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]
- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_added`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]
- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`

## Steps

### Step 1

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-30T20:32:32.275151665Z
- Evidence: `action-log`, `screen-step-000001-after`, `screen-step-000001-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies epic[-][::-]\\n\\n[#696969]ID:[-] EPI-01MB4AF1Z8TZ9ZXPRNWDY9J24S\\n[#696969]Kind:[-] [#800080]epic[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4AF1Z8TZ9ZXPRNWDY9J24S\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies story[-][::-]\\n\\n[#696969]ID:[-] STO-01MB4AF1Z9MFEHFCXKJGDCS8Q8\\n[#696969]Kind:[-] [#008080]story[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MB4AF1Z9MFEHFCXKJGDCS8Q8\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "EPI-01MB4AF1Z8TZ9ZXPRNWDY9J24S" → "STO-01MB4AF1Z9MFEHFCXKJGDCS8Q8"
- State `text`: "87c768439b2afb93c6015e4de27778662f9552d25353e9f12d1841e9c0db992b" → "88c4e1fdd24f18c358dbd5e89489a523de55d8fe5386cb7b0d27b3383977050a"

### Step 2

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-30T20:32:32.304924884Z
- Evidence: `action-log`, `screen-step-000002-after`, `screen-step-000002-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies story[-][::-]\\n\\n[#696969]ID:[-] STO-01MB4AF1Z9MFEHFCXKJGDCS8Q8\\n[#696969]Kind:[-] [#008080]story[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MB4AF1Z9MFEHFCXKJGDCS8Q8\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "STO-01MB4AF1Z9MFEHFCXKJGDCS8Q8" → "TSK-01MB4AF1ZA482W4J2BHPX9ZXRE"
- State `text`: "88c4e1fdd24f18c358dbd5e89489a523de55d8fe5386cb7b0d27b3383977050a" → "ee472e3b5071a72c4bf8a3d79da4ce2c8169cc75267cfd127da7c866bb3ca695"

### Step 3

- Expectation: Dependency editor opens for Work task
- Action: key `D`
- Timestamp: 2026-12-30T20:32:32.318352018Z
- Evidence: `action-log`, `screen-step-000003-after`, `screen-step-000003-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\\ntask Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → " Tab switch focus · Enter select · Esc close "
- State `text`: "ee472e3b5071a72c4bf8a3d79da4ce2c8169cc75267cfd127da7c866bb3ca695" → "9b079697e3648bb670e6e0f02ba39f74cb2642b0c09c18d7d274c956ccd5bd40"

### Step 4

- Expectation: Filter candidates to Enter candidate
- Action: text "Enter candidate"
- Timestamp: 2026-12-30T20:32:32.36087056Z
- Evidence: `action-log`, `screen-step-000004-after`, `screen-step-000004-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\\ntask Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"task Enter candidate\",\"text\":\"task Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "9b079697e3648bb670e6e0f02ba39f74cb2642b0c09c18d7d274c956ccd5bd40" → "9f1f2bbcb1f1ce91fd7496bebe71ce58c4d66026fd9f1eed3c971a3886e47548"

### Step 5

- Expectation: Enter adds Enter candidate to Depends on
- Action: key `Enter`
- Timestamp: 2026-12-30T20:32:32.397785703Z
- Evidence: `action-log`, `screen-step-000005-after`, `screen-step-000005-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"task Enter candidate\",\"text\":\"task Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "9f1f2bbcb1f1ce91fd7496bebe71ce58c4d66026fd9f1eed3c971a3886e47548" → "7d64fe8c65e47badf6b53b6f73b0e39c17d06fffe2c866e028e27110cb605865"

### Step 6

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.422519135Z
- Evidence: `action-log`, `screen-step-000006-after`, `screen-step-000006-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "7d64fe8c65e47badf6b53b6f73b0e39c17d06fffe2c866e028e27110cb605865" → "29ac59448d88e4daee9274da6e8b552712d61780e1110b5ca69479a912a58ada"

### Step 7

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.437077889Z
- Evidence: `action-log`, `screen-step-000007-after`, `screen-step-000007-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "29ac59448d88e4daee9274da6e8b552712d61780e1110b5ca69479a912a58ada" → "f41f149745edea3925f7cd27f7ed80416107f5f52beb5c000b0538aad7b3fe64"

### Step 8

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.459900187Z
- Evidence: `action-log`, `screen-step-000008-after`, `screen-step-000008-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "f41f149745edea3925f7cd27f7ed80416107f5f52beb5c000b0538aad7b3fe64" → "6baf1a516216a778a6ca71484b2bbea4b852543257e89abb66c3191e13ea8d6f"

### Step 9

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.48531733Z
- Evidence: `action-log`, `screen-step-000009-after`, `screen-step-000009-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "6baf1a516216a778a6ca71484b2bbea4b852543257e89abb66c3191e13ea8d6f" → "8d303074869a84a744c313721cb8b8ffe6dc52cccb52ed13802c3e6182bd92ec"

### Step 10

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.501315109Z
- Evidence: `action-log`, `screen-step-000010-after`, `screen-step-000010-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "8d303074869a84a744c313721cb8b8ffe6dc52cccb52ed13802c3e6182bd92ec" → "594056f0da593572d179682bd1aedee19c7b9e8cdb624b6157f61e0e55e59893"

### Step 11

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.515176851Z
- Evidence: `action-log`, `screen-step-000011-after`, `screen-step-000011-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "594056f0da593572d179682bd1aedee19c7b9e8cdb624b6157f61e0e55e59893" → "28e5570b52165240734af71369a594c12320440b414732f83014aa2093f1943d"

### Step 12

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.530134611Z
- Evidence: `action-log`, `screen-step-000012-after`, `screen-step-000012-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"
- State `text`: "28e5570b52165240734af71369a594c12320440b414732f83014aa2093f1943d" → "5a256ec57b2d043cc04d199a81abdfe75c5a831f742897fc699b5a3613e8ec15"

### Step 13

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.544806667Z
- Evidence: `action-log`, `screen-step-000013-after`, `screen-step-000013-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "5a256ec57b2d043cc04d199a81abdfe75c5a831f742897fc699b5a3613e8ec15" → "ab59c2b1d77f0fb2da7778c826efc10bc787246a5fba66507b833a0772cfa908"

### Step 14

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.557313585Z
- Evidence: `action-log`, `screen-step-000014-after`, `screen-step-000014-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "ab59c2b1d77f0fb2da7778c826efc10bc787246a5fba66507b833a0772cfa908" → "962a447af709c51fc6134d9fb82f7db908b6ffb2933663e3e24428f5c6642778"

### Step 15

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.575717306Z
- Evidence: `action-log`, `screen-step-000015-after`, `screen-step-000015-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"

### Step 16

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.58737011Z
- Evidence: `action-log`, `screen-step-000016-after`, `screen-step-000016-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "962a447af709c51fc6134d9fb82f7db908b6ffb2933663e3e24428f5c6642778" → "1d81e9b39fed89645d1d835e87578c7b03ed15b2f99dfdd351b671b4af3b8d15"

### Step 17

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.599803026Z
- Evidence: `action-log`, `screen-step-000017-after`, `screen-step-000017-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"
- State `text`: "1d81e9b39fed89645d1d835e87578c7b03ed15b2f99dfdd351b671b4af3b8d15" → "72e763eb67ba41e9765e166dc10025886a464f4371de23ce0568e47ab72e3c6a"

### Step 18

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.61319336Z
- Evidence: `action-log`, `screen-step-000018-after`, `screen-step-000018-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "72e763eb67ba41e9765e166dc10025886a464f4371de23ce0568e47ab72e3c6a" → "0921da1c16de3feb91d6ed7b7f34f1c92e35114eb63b6fd28cee2315fd1b5780"

### Step 19

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.625359372Z
- Evidence: `action-log`, `screen-step-000019-after`, `screen-step-000019-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "0921da1c16de3feb91d6ed7b7f34f1c92e35114eb63b6fd28cee2315fd1b5780" → "1a35eef0e9b7a1cad87affa34e163c8a268a54d25d12d6152ed38fbff6d1ca61"

### Step 20

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.640060128Z
- Evidence: `action-log`, `screen-step-000020-after`, `screen-step-000020-before`
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "1a35eef0e9b7a1cad87affa34e163c8a268a54d25d12d6152ed38fbff6d1ca61" → "2b79420999f319276350a8299a564b27cd22c4b63a9b5eca8cf7ec3b6ccf5f7a"

### Step 21

- Expectation: Filter candidates to Shortcut candidate
- Action: text "Shortcut candidate"
- Timestamp: 2026-12-30T20:32:32.699496265Z
- Evidence: `action-log`, `screen-step-000021-after`, `screen-step-000021-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":27,\"y\":1,\"visible\":true}"
- State `text`: "2b79420999f319276350a8299a564b27cd22c4b63a9b5eca8cf7ec3b6ccf5f7a" → "6de8e81b9611c9e038e6e2d8e54d614959dfec688aeccdfa92ebef70eb0dcd60"

### Step 22

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-30T20:32:32.711699578Z
- Evidence: `action-log`, `screen-step-000022-after`, `screen-step-000022-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":27,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "dependencies.candidates"
- State `status.text`: " Tab switch focus · Enter select · Esc close " → " Tab switch focus · Backtab switch focus · Enter select · a add · Esc close "
- State `text`: "6de8e81b9611c9e038e6e2d8e54d614959dfec688aeccdfa92ebef70eb0dcd60" → "85adeef52d4e82d1a3854c4514311efb26f5fc5fa348250f53ac8c475810645c"

### Step 23

- Expectation: The a shortcut adds Shortcut candidate to Depends on
- Action: key `a`
- Timestamp: 2026-12-30T20:32:32.725793224Z
- Evidence: `action-log`, `screen-step-000023-after`, `screen-step-000023-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `status.text`: " Tab switch focus · Backtab switch focus · Enter select · a add · Esc close " → " Tab switch focus · Backtab switch focus · Enter select · Esc close "
- State `text`: "85adeef52d4e82d1a3854c4514311efb26f5fc5fa348250f53ac8c475810645c" → "9379984f153cf8ca7397915edeadd67846c3b85b68802e394fbe98d73d944c54"

### Step 24

- Expectation: Focus moves back to the fuzzy input
- Action: key `Backtab`
- Timestamp: 2026-12-30T20:32:32.73821434Z
- Evidence: `action-log`, `screen-step-000024-after`, `screen-step-000024-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":27,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "dependencies.candidates" → ""
- State `status.text`: " Tab switch focus · Backtab switch focus · Enter select · Esc close " → " Tab switch focus · Enter select · Esc close "
- State `text`: "9379984f153cf8ca7397915edeadd67846c3b85b68802e394fbe98d73d944c54" → "660998ee109eda54b7416dbb39fbced8a84c795086d24db1c1370d76c124355b"

### Step 25

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.755445441Z
- Evidence: `action-log`, `screen-step-000025-after`, `screen-step-000025-before`
- State `cursor`: "{\"x\":27,\"y\":1,\"visible\":true}" → "{\"x\":26,\"y\":1,\"visible\":true}"
- State `text`: "660998ee109eda54b7416dbb39fbced8a84c795086d24db1c1370d76c124355b" → "40ad6e2a11f3072ee76ce8decb563a9fd5b9b25a2d4d46282b623dfc97f56976"

### Step 26

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.770691907Z
- Evidence: `action-log`, `screen-step-000026-after`, `screen-step-000026-before`
- State `cursor`: "{\"x\":26,\"y\":1,\"visible\":true}" → "{\"x\":25,\"y\":1,\"visible\":true}"
- State `text`: "40ad6e2a11f3072ee76ce8decb563a9fd5b9b25a2d4d46282b623dfc97f56976" → "1e013ce63ac6a03228a6463d254e719d333ed140412de5571064fc8e8ede0fd1"

### Step 27

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.782802618Z
- Evidence: `action-log`, `screen-step-000027-after`, `screen-step-000027-before`
- State `cursor`: "{\"x\":25,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "1e013ce63ac6a03228a6463d254e719d333ed140412de5571064fc8e8ede0fd1" → "3ae1eeb39bda7bb585d49e23bc3fc0ae64fd52a9bb3e6ba160b0ecd561d8112b"

### Step 28

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.794685125Z
- Evidence: `action-log`, `screen-step-000028-after`, `screen-step-000028-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "3ae1eeb39bda7bb585d49e23bc3fc0ae64fd52a9bb3e6ba160b0ecd561d8112b" → "d0093fcdb29a40bb3bbecf12ac114f521cb4cfc369b915ff55a414be9cd1ab99"

### Step 29

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.806280627Z
- Evidence: `action-log`, `screen-step-000029-after`, `screen-step-000029-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "d0093fcdb29a40bb3bbecf12ac114f521cb4cfc369b915ff55a414be9cd1ab99" → "ab70bcec0ae155bf385625acaf8900dc9afeea8240d2e366ea7b3192cc645da0"

### Step 30

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.81789033Z
- Evidence: `action-log`, `screen-step-000030-after`, `screen-step-000030-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "ab70bcec0ae155bf385625acaf8900dc9afeea8240d2e366ea7b3192cc645da0" → "b901aa7ac5d4057265f4e7f7006d2f53501423c5b6e9ff18e32d32c9611e3217"

### Step 31

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.831351564Z
- Evidence: `action-log`, `screen-step-000031-after`, `screen-step-000031-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "b901aa7ac5d4057265f4e7f7006d2f53501423c5b6e9ff18e32d32c9611e3217" → "576e27590371218428d0ab379f15f80535d789323080e33ab8d041df789dde3e"

### Step 32

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.849678784Z
- Evidence: `action-log`, `screen-step-000032-after`, `screen-step-000032-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "576e27590371218428d0ab379f15f80535d789323080e33ab8d041df789dde3e" → "85fda81cda1840f6e2dbdc652ea798b1a70d45a8bf9b012c496ca244a4a5c83b"

### Step 33

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.864792848Z
- Evidence: `action-log`, `screen-step-000033-after`, `screen-step-000033-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "85fda81cda1840f6e2dbdc652ea798b1a70d45a8bf9b012c496ca244a4a5c83b" → "72d3f666e66a07633ca2b55eea920a1afce57c2ac2c31d99dddce4d687f13093"

### Step 34

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.877185464Z
- Evidence: `action-log`, `screen-step-000034-after`, `screen-step-000034-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"

### Step 35

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.889966887Z
- Evidence: `action-log`, `screen-step-000035-after`, `screen-step-000035-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "72d3f666e66a07633ca2b55eea920a1afce57c2ac2c31d99dddce4d687f13093" → "cbc6ae962b03e4d91f98f6359f734b18e983e30c032ff39c3b08e8200c337e4d"

### Step 36

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.904880947Z
- Evidence: `action-log`, `screen-step-000036-after`, `screen-step-000036-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "cbc6ae962b03e4d91f98f6359f734b18e983e30c032ff39c3b08e8200c337e4d" → "d135b0b7f0a4117bbbca196d9c5fb427153972298e9eceebc310f59370ccdcf2"

### Step 37

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.916489949Z
- Evidence: `action-log`, `screen-step-000037-after`, `screen-step-000037-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"
- State `text`: "d135b0b7f0a4117bbbca196d9c5fb427153972298e9eceebc310f59370ccdcf2" → "90b7f939a6df187ec8ddfcd464cd5b7a359ca4a9004403c718d586c4de1e0477"

### Step 38

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.927983149Z
- Evidence: `action-log`, `screen-step-000038-after`, `screen-step-000038-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "90b7f939a6df187ec8ddfcd464cd5b7a359ca4a9004403c718d586c4de1e0477" → "2cdae65db688fd16d4bc21ee34c2ed4dc4fd231642bd830f5e30a4ac7a028e4f"

### Step 39

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.941659888Z
- Evidence: `action-log`, `screen-step-000039-after`, `screen-step-000039-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"
- State `text`: "2cdae65db688fd16d4bc21ee34c2ed4dc4fd231642bd830f5e30a4ac7a028e4f" → "5e30b127291cfe13aaee98a23e1bbb047c7277a99fa4bef9cbdde34f65970ec2"

### Step 40

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.958269878Z
- Evidence: `action-log`, `screen-step-000040-after`, `screen-step-000040-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "5e30b127291cfe13aaee98a23e1bbb047c7277a99fa4bef9cbdde34f65970ec2" → "c967e4eaa598f646d16e7c60af288ee55572d697cfddc04ba6ecd434bd532f68"

### Step 41

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.972902533Z
- Evidence: `action-log`, `screen-step-000041-after`, `screen-step-000041-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "c967e4eaa598f646d16e7c60af288ee55572d697cfddc04ba6ecd434bd532f68" → "8d9d2adc2f63360eea3d9d53b41a84b965192f8de50fbec666993b54549981d6"

### Step 42

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T20:32:32.98879821Z
- Evidence: `action-log`, `screen-step-000042-after`, `screen-step-000042-before`
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "8d9d2adc2f63360eea3d9d53b41a84b965192f8de50fbec666993b54549981d6" → "03836a37c47f3d2fcee7798de71e57361a9b48e0aeb0bbf9aa953bc147ddf6e5"

### Step 43

- Expectation: Filter candidates to Removable dependency
- Action: text "Removable dependency"
- Timestamp: 2026-12-30T20:32:33.05874373Z
- Evidence: `action-log`, `screen-step-000043-after`, `screen-step-000043-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":29,\"y\":1,\"visible\":true}"
- State `text`: "03836a37c47f3d2fcee7798de71e57361a9b48e0aeb0bbf9aa953bc147ddf6e5" → "f71237bc390022b49f6baed63590e3b0ecf3a15411b3accf4106428365c1d4b8"

### Step 44

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-30T20:32:33.07364779Z
- Evidence: `action-log`, `screen-step-000044-after`, `screen-step-000044-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":29,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "dependencies.candidates"
- State `status.text`: " Tab switch focus · Enter select · Esc close " → " Tab switch focus · Backtab switch focus · Enter select · Esc close "
- State `text`: "f71237bc390022b49f6baed63590e3b0ecf3a15411b3accf4106428365c1d4b8" → "5db92defa870d74e77854a636343997813e9df78bbbde705ad03a563787aa797"

### Step 45

- Expectation: The r shortcut removes the highlighted Removable dependency
- Action: key `r`
- Timestamp: 2026-12-30T20:32:33.109686518Z
- Evidence: `action-log`, `screen-step-000045-after`, `screen-step-000045-before`

### Step 46

- Expectation: The editor closes back to the main page
- Action: key `Escape`
- Timestamp: 2026-12-30T20:32:33.148025287Z
- Evidence: `action-log`, `screen-step-000046-after`, `screen-step-000046-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `focus_control_id`: "dependencies.candidates" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `status.text`: " Tab switch focus · Backtab switch focus · Enter select · Esc close " → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys "
- State `text`: "5db92defa870d74e77854a636343997813e9df78bbbde705ad03a563787aa797" → "e114b89a3cddc7ce718fe86486e5100f3e32bce6bce6ba37c3fec44eafe905d4"

### Step 47

- Expectation: The dependency editor reopens with relations intact
- Action: key `D`
- Timestamp: 2026-12-30T20:32:33.1717288Z
- Evidence: `action-log`, `screen-step-000047-after`, `screen-step-000047-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → " Tab switch focus · Enter select · Esc close "
- State `text`: "e114b89a3cddc7ce718fe86486e5100f3e32bce6bce6ba37c3fec44eafe905d4" → "03836a37c47f3d2fcee7798de71e57361a9b48e0aeb0bbf9aa953bc147ddf6e5"

### Step 48

- Expectation: The editor closes again without changes
- Action: key `Escape`
- Timestamp: 2026-12-30T20:32:33.193290876Z
- Evidence: `action-log`, `screen-step-000048-after`, `screen-step-000048-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `status.text`: " Tab switch focus · Enter select · Esc close " → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys "
- State `text`: "03836a37c47f3d2fcee7798de71e57361a9b48e0aeb0bbf9aa953bc147ddf6e5" → "e114b89a3cddc7ce718fe86486e5100f3e32bce6bce6ba37c3fec44eafe905d4"

### Step 49

- Expectation: d dependency jump 1 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-30T20:32:33.238855571Z
- Evidence: `action-log`, `screen-step-000049-after`, `screen-step-000049-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB4AF1ZA482W4J2BHPX9ZXRE [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB4AF1ZA482W4J2BHPX9ZXRE" → "BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4"
- State `text`: "e114b89a3cddc7ce718fe86486e5100f3e32bce6bce6ba37c3fec44eafe905d4" → "ea21cfd9540cce33f891e46e9ffa2a67bd1ccb79fad7fdecf8dc0afcdd6dd578"

### Step 50

- Expectation: d dependency jump 2 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-30T20:32:33.264500718Z
- Evidence: `action-log`, `screen-step-000050-after`, `screen-step-000050-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB4AF1ZA482W4J2BHPX9ZXRE [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB4AF1ZA482W4J2BHPX9ZXRE [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZBCN8P4SWT0AM44Z13\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZBCN8P4SWT0AM44Z13\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4" → "TSK-01MB4AF1ZBCN8P4SWT0AM44Z13"
- State `text`: "ea21cfd9540cce33f891e46e9ffa2a67bd1ccb79fad7fdecf8dc0afcdd6dd578" → "75a749e906d4b4e9d38a0195f7275de9fefd284b8397a431c22b2c01da5590b0"

### Step 51

- Expectation: d dependency jump 3 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-30T20:32:33.288389735Z
- Evidence: `action-log`, `screen-step-000051-after`, `screen-step-000051-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB4AF1ZA482W4J2BHPX9ZXRE [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZBCN8P4SWT0AM44Z13\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZBCN8P4SWT0AM44Z13\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB4AF1ZA482W4J2BHPX9ZXRE [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Removable dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB4AF1ZBCN8P4SWT0AM44Z13" → "TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7"
- State `text`: "75a749e906d4b4e9d38a0195f7275de9fefd284b8397a431c22b2c01da5590b0" → "99010c732848cd002891c979b8212301061023c0e66cf6b1b8d5e733ce9e9860"

### Step 52

- Expectation: b returns to the blocking Work task
- Action: key `b`
- Timestamp: 2026-12-30T20:32:33.304907123Z
- Evidence: `action-log`, `screen-step-000052-after`, `screen-step-000052-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB4AF1ZA482W4J2BHPX9ZXRE [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Removable dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB4AF1ZG7G5G1CBAMDWMBXB4 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZBCN8P4SWT0AM44Z13 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB4AF1ZEY2M6NZYSCBHCPRDF [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4AF1ZA482W4J2BHPX9ZXRE\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB4AF1ZC7JHHS2EZC8RW5TE7" → "TSK-01MB4AF1ZA482W4J2BHPX9ZXRE"
- State `text`: "99010c732848cd002891c979b8212301061023c0e66cf6b1b8d5e733ce9e9860" → "e114b89a3cddc7ce718fe86486e5100f3e32bce6bce6ba37c3fec44eafe905d4"

## Findings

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
- `service-events` (events): `events.jsonl`
