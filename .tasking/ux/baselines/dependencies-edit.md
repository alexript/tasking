# UX report RPT-01MARS5VVGV25E92QQ09JB04FM

- Scenario: `dependencies-edit` (version 1)
- Persona: `newcomer`
- Fixture version: 1
- Rules version: 1
- Locale: en-US
- Started: 2026-12-26T08:58:46.516353511Z
- Finished: 2026-12-26T08:58:47.397318733Z
- Goal achieved: false
- End reason: finished
- Replay of: `RPT-01MAPR52Y522BYC026VVDT25D2`

## Summary

Replay of RPT-01MAPR52Y522BYC026VVDT25D2

## Success criteria

- `blocked_jump`: achieved=true; actual: [::b][#800080]Work task[-][::-]

[#696969]ID:[-] TSK-01MARS5VV6A6G8YJYB2MFCG0EC
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#008080]blocked[-]

; evidence: `screen-final`
- `blocked_state_visible`: achieved=true; actual: [::b][#800080]Work task[-][::-]

[#696969]ID:[-] TSK-01MARS5VV6A6G8YJYB2MFCG0EC
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#008080]blocked[-]

; evidence: `screen-final`
- `close_preserves_relations`: achieved=false; actual: [::b][#008080]Depends on[-][::-]
- TSK-01MARS5VV7AESV7V8JZ70RD1D7 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARS5VV858DEADZMESPDJE5W [#000000]Removable dependency[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `dependency_jump`: achieved=true; actual: [::b][#800080]Existing dependency[-][::-]

[#696969]ID:[-] TSK-01MARS5VV7AESV7V8JZ70RD1D7
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#696969]open[-]

; evidence: `screen-step-000003-after`
- `editor_opens`: achieved=true; actual: dependencies; evidence: `screen-step-000005-after`
- `enter_candidate_added`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- TSK-01MARS5VV9NG0VECRSEFSWWXK0 [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-step-000007-after`
- `enter_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000005-after`
- `entity_count_preserved`: achieved=true; actual: main; evidence: `screen-final`
- `existing_dependency_preserved`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- TSK-01MARS5VV7AESV7V8JZ70RD1D7 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARS5VV858DEADZMESPDJE5W [#000000]Removable dependency[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_added`: achieved=false; actual: [::b][#008080]Depends on[-][::-]
- TSK-01MARS5VV7AESV7V8JZ70RD1D7 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARS5VV858DEADZMESPDJE5W [#000000]Removable dependency[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000005-after`

## Steps

### Step 1

- Expectation: Selection moves to Dependencies story
- Action: key `Down`
- Timestamp: 2026-12-26T08:58:46.52744009Z
- Evidence: `action-log`, `screen-step-000001-after`, `screen-step-000001-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies epic[-][::-]\\n\\n[#696969]ID:[-] EPI-01MARS5VV1A5G0STXWERHP9CD1\\n[#696969]Kind:[-] [#800080]epic[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MARS5VV1A5G0STXWERHP9CD1\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies story[-][::-]\\n\\n[#696969]ID:[-] STO-01MARS5VV3C35E5WCR2V41K89W\\n[#696969]Kind:[-] [#008b8b]story[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MARS5VV3C35E5WCR2V41K89W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "EPI-01MARS5VV1A5G0STXWERHP9CD1" → "STO-01MARS5VV3C35E5WCR2V41K89W"
- State `text`: "bf2695d820d10054e1d55452a69dbd8e007406e68294e53f00b9f6ea4f55634d" → "1d090d2beb9cb2457c86c71806922918db53cb72c33b38995beb75438d2812a0"

### Step 2

- Expectation: Selection moves to Existing dependency
- Action: key `Down`
- Timestamp: 2026-12-26T08:58:46.538952876Z
- Evidence: `action-log`, `screen-step-000002-after`, `screen-step-000002-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies story[-][::-]\\n\\n[#696969]ID:[-] STO-01MARS5VV3C35E5WCR2V41K89W\\n[#696969]Kind:[-] [#008b8b]story[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MARS5VV3C35E5WCR2V41K89W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARS5VV7AESV7V8JZ70RD1D7 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARS5VV858DEADZMESPDJE5W [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARS5VV6A6G8YJYB2MFCG0EC\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARS5VV6A6G8YJYB2MFCG0EC\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "STO-01MARS5VV3C35E5WCR2V41K89W" → "TSK-01MARS5VV6A6G8YJYB2MFCG0EC"
- State `text`: "1d090d2beb9cb2457c86c71806922918db53cb72c33b38995beb75438d2812a0" → "60bc0eb12e82d0888929bbd7e6673b3aa91bbf897522c84b2717de66242cccb6"

### Step 3

- Expectation: Selection moves to Shortcut candidate
- Action: key `Down`
- Timestamp: 2026-12-26T08:58:46.550315359Z
- Evidence: `action-log`, `screen-step-000003-after`, `screen-step-000003-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARS5VV7AESV7V8JZ70RD1D7 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARS5VV858DEADZMESPDJE5W [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARS5VV6A6G8YJYB2MFCG0EC\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARS5VV6A6G8YJYB2MFCG0EC\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARS5VV6A6G8YJYB2MFCG0EC [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARS5VV7AESV7V8JZ70RD1D7\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARS5VV7AESV7V8JZ70RD1D7\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MARS5VV6A6G8YJYB2MFCG0EC" → "TSK-01MARS5VV7AESV7V8JZ70RD1D7"
- State `text`: "60bc0eb12e82d0888929bbd7e6673b3aa91bbf897522c84b2717de66242cccb6" → "5949e6b083fbb507f5f8e01c2b63653513e004b67cfa0507f82da35d805b456f"

### Step 4

- Expectation: Selection moves to Work task, whose details show the blocked state
- Action: key `Down`
- Timestamp: 2026-12-26T08:58:46.561710143Z
- Evidence: `action-log`, `screen-step-000004-after`, `screen-step-000004-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARS5VV6A6G8YJYB2MFCG0EC [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARS5VV7AESV7V8JZ70RD1D7\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARS5VV7AESV7V8JZ70RD1D7\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MARS5VV7AESV7V8JZ70RD1D7" → "BUG-01MARS5VVAH833CZAA7ZKY8XPA"
- State `text`: "5949e6b083fbb507f5f8e01c2b63653513e004b67cfa0507f82da35d805b456f" → "4e7132d2d17ee585849c24925690dcfdb674eaf8fa908999b6ec91dd267f9ffe"

### Step 5

- Expectation: The dependency editor opens showing Candidates and Current dependencies lists
- Action: key `D`
- Timestamp: 2026-12-26T08:58:46.572631319Z
- Evidence: `action-log`, `screen-step-000005-after`, `screen-step-000005-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `text`: "4e7132d2d17ee585849c24925690dcfdb674eaf8fa908999b6ec91dd267f9ffe" → "29e62406ad4758282c3d77ab6abcde8371b95f7d394fc7c06a6e8930e6c9ee23"

### Step 6

- Expectation: The Candidates list filters down to show Enter candidate
- Action: text "Enter candidate"
- Timestamp: 2026-12-26T08:58:46.615907918Z
- Evidence: `action-log`, `screen-step-000006-after`, `screen-step-000006-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "29e62406ad4758282c3d77ab6abcde8371b95f7d394fc7c06a6e8930e6c9ee23" → "c79adac9343c6c9ba1a2a50c293762a4dfb440e4b319b220b61eda4c3c874393"

### Step 7

- Expectation: Enter candidate is added to Depends on (Relations count becomes 3)
- Action: key `Enter`
- Timestamp: 2026-12-26T08:58:46.627419504Z
- Evidence: `action-log`, `screen-step-000007-after`, `screen-step-000007-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARS5VV9NG0VECRSEFSWWXK0 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "c79adac9343c6c9ba1a2a50c293762a4dfb440e4b319b220b61eda4c3c874393" → "20e55b97271cf29272576b5c51bf826eadc1e00f7f973347907751d2137c5bcf"

### Step 8

- Expectation: Focus moves from the fuzzy input into the Candidates list, highlighting Enter candidate
- Action: key `Down`
- Timestamp: 2026-12-26T08:58:46.636281747Z
- Evidence: `action-log`, `screen-step-000008-after`, `screen-step-000008-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `text`: "20e55b97271cf29272576b5c51bf826eadc1e00f7f973347907751d2137c5bcf" → "c14d654d56c823d0ce48c16570d86a788fbd1e887b06da090036ca4b154663a9"

### Step 9

- Expectation: Focus moves to the Candidates list
- Action: key `Tab`
- Timestamp: 2026-12-26T08:58:46.645505896Z
- Evidence: `action-log`, `screen-step-000009-after`, `screen-step-000009-before`
- State `text`: "c14d654d56c823d0ce48c16570d86a788fbd1e887b06da090036ca4b154663a9" → "b5b580cf8662258f87d6b9484f32e359473d275414987cdf8af482275f9b7e33"

### Step 10

- Expectation: The Enter candidate row in the Candidates list becomes highlighted/focused
- Action: click (15,3)
- Timestamp: 2026-12-26T08:58:46.660282434Z
- Evidence: `action-log`, `screen-step-000010-after`, `screen-step-000010-before`
- State `text`: "b5b580cf8662258f87d6b9484f32e359473d275414987cdf8af482275f9b7e33" → "c14d654d56c823d0ce48c16570d86a788fbd1e887b06da090036ca4b154663a9"

### Step 11

- Expectation: The fuzzy input regains focus with its cursor
- Action: click (25,1)
- Timestamp: 2026-12-26T08:58:46.67301574Z
- Evidence: `action-log`, `screen-step-000011-after`, `screen-step-000011-before`
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "c14d654d56c823d0ce48c16570d86a788fbd1e887b06da090036ca4b154663a9" → "20e55b97271cf29272576b5c51bf826eadc1e00f7f973347907751d2137c5bcf"

### Step 12

- Expectation: One character is deleted from the fuzzy filter
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.681758481Z
- Evidence: `action-log`, `screen-step-000012-after`, `screen-step-000012-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "20e55b97271cf29272576b5c51bf826eadc1e00f7f973347907751d2137c5bcf" → "ac12c2c42415a59d3faafc92e589f823819ea567fb23baefdb4447eea1c7a4c2"

### Step 13

- Expectation: Filter text shortens by one more character
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.690767826Z
- Evidence: `action-log`, `screen-step-000013-after`, `screen-step-000013-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "ac12c2c42415a59d3faafc92e589f823819ea567fb23baefdb4447eea1c7a4c2" → "6aa1cd11ae8af9271f6f040b8759b9da2a6f3fc439b7d47227ee4770354ed532"

### Step 14

- Expectation: Filter text shortens by one more character
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.699477467Z
- Evidence: `action-log`, `screen-step-000014-after`, `screen-step-000014-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "6aa1cd11ae8af9271f6f040b8759b9da2a6f3fc439b7d47227ee4770354ed532" → "db3c567f651ecfd66932b17193e11c16a6ec944c48f15e5b6119bf9299ecbcce"

### Step 15

- Expectation: Filter text shortens by one more character
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.70833631Z
- Evidence: `action-log`, `screen-step-000015-after`, `screen-step-000015-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "db3c567f651ecfd66932b17193e11c16a6ec944c48f15e5b6119bf9299ecbcce" → "d63e5807f0d08fa539389aec4d2168d91f32f79ba4136d4b493f469e6f37b51b"

### Step 16

- Expectation: Filter becomes "Enter cand" and the Candidates list may start showing additional matches
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.720481206Z
- Evidence: `action-log`, `screen-step-000016-after`, `screen-step-000016-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "d63e5807f0d08fa539389aec4d2168d91f32f79ba4136d4b493f469e6f37b51b" → "b5a3b431dcff425d2be11913cbd4f70291d591a6deb48da682def1b82efab4b5"

### Step 17

- Expectation: Filter becomes "Enter can"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.730103161Z
- Evidence: `action-log`, `screen-step-000017-after`, `screen-step-000017-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "b5a3b431dcff425d2be11913cbd4f70291d591a6deb48da682def1b82efab4b5" → "a1127fbc2e011f743f151da178173abb0834ee3f3129463f9baa392c7f7c0b2c"

### Step 18

- Expectation: Filter becomes "Enter ca" (cursor x=17)
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.739123707Z
- Evidence: `action-log`, `screen-step-000018-after`, `screen-step-000018-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"
- State `text`: "a1127fbc2e011f743f151da178173abb0834ee3f3129463f9baa392c7f7c0b2c" → "609a3e35320c265200c7286b3bd6a49ef8888f869b6ec99e599352de13ef92c8"

### Step 19

- Expectation: Filter becomes "Enter c" (cursor x=16)
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.748374156Z
- Evidence: `action-log`, `screen-step-000019-after`, `screen-step-000019-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "609a3e35320c265200c7286b3bd6a49ef8888f869b6ec99e599352de13ef92c8" → "d9214e9e5360a065ae8a034b7c5ce38b01e97ac752963ddbdd48f102f88421b7"

### Step 20

- Expectation: Filter becomes "Enter " (cursor x=15)
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.757386002Z
- Evidence: `action-log`, `screen-step-000020-after`, `screen-step-000020-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "d9214e9e5360a065ae8a034b7c5ce38b01e97ac752963ddbdd48f102f88421b7" → "9f8544deb3b4cef8633b3ea64320cba2a1d9641a1ed7d65131baf40eeffa6140"

### Step 21

- Expectation: Filter becomes "Enter" (cursor x=14)
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.766630651Z
- Evidence: `action-log`, `screen-step-000021-after`, `screen-step-000021-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"

### Step 22

- Expectation: Filter becomes "Ente" (cursor x=13)
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.779531959Z
- Evidence: `action-log`, `screen-step-000022-after`, `screen-step-000022-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "9f8544deb3b4cef8633b3ea64320cba2a1d9641a1ed7d65131baf40eeffa6140" → "93556cb1709af0e335fb572a37f2a4ccbc4954a1eea58e06ee999e294d91038b"

### Step 23

- Expectation: Filter becomes "Ent" (cursor x=12)
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.791271449Z
- Evidence: `action-log`, `screen-step-000023-after`, `screen-step-000023-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"
- State `text`: "93556cb1709af0e335fb572a37f2a4ccbc4954a1eea58e06ee999e294d91038b" → "3c81f759636708808d23d8226f1a57f27a73ac629d91552b7b7567d6ac613544"

### Step 24

- Expectation: Filter becomes "En" (cursor x=11)
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.801057807Z
- Evidence: `action-log`, `screen-step-000024-after`, `screen-step-000024-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "3c81f759636708808d23d8226f1a57f27a73ac629d91552b7b7567d6ac613544" → "73717c70c161f091014e04dea604d93453226e52d640130b43a417382635c7b7"

### Step 25

- Expectation: Filter becomes "E" (cursor x=10) and the Candidates list shows Shortcut candidate
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.810758263Z
- Evidence: `action-log`, `screen-step-000025-after`, `screen-step-000025-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "73717c70c161f091014e04dea604d93453226e52d640130b43a417382635c7b7" → "27bb94ca23761d6e9454a5ad8f2573d6649267f3fcac0253632f487a8c565408"

### Step 26

- Expectation: Filter becomes empty and all five candidates are shown
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.820298917Z
- Evidence: `action-log`, `screen-step-000026-after`, `screen-step-000026-before`
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "27bb94ca23761d6e9454a5ad8f2573d6649267f3fcac0253632f487a8c565408" → "0fb51fbc300b8b98ce9d29dad2ac308850643e6457b04ac9260f06fe169c3bd2"

### Step 27

- Expectation: The Candidates list filters to show only Shortcut candidate
- Action: text "Shortcut candidate"
- Timestamp: 2026-12-26T08:58:46.861181577Z
- Evidence: `action-log`, `screen-step-000027-after`, `screen-step-000027-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":27,\"y\":1,\"visible\":true}"
- State `text`: "0fb51fbc300b8b98ce9d29dad2ac308850643e6457b04ac9260f06fe169c3bd2" → "e840d35faff731e931a68671c060119006fced7f5d4b4c135ac9942432a3c221"

### Step 28

- Expectation: Filter becomes "Shotcut cndidt"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.877747745Z
- Evidence: `action-log`, `screen-step-000028-after`, `screen-step-000028-before`
- State `cursor`: "{\"x\":27,\"y\":1,\"visible\":true}" → "{\"x\":26,\"y\":1,\"visible\":true}"
- State `text`: "e840d35faff731e931a68671c060119006fced7f5d4b4c135ac9942432a3c221" → "60f8b4c06cde0482c7d376b3cc1cdbf191438422753c6d1b255a1f1dc02c3d90"

### Step 29

- Expectation: Filter becomes "Shotcut cndid"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.886948793Z
- Evidence: `action-log`, `screen-step-000029-after`, `screen-step-000029-before`
- State `cursor`: "{\"x\":26,\"y\":1,\"visible\":true}" → "{\"x\":25,\"y\":1,\"visible\":true}"
- State `text`: "60f8b4c06cde0482c7d376b3cc1cdbf191438422753c6d1b255a1f1dc02c3d90" → "2d30647bb66ab610f0daa9ed83545ca57eb6b5d1f6fe895eb98e022bac6efeae"

### Step 30

- Expectation: Filter becomes "Shotcut cndi"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.896194243Z
- Evidence: `action-log`, `screen-step-000030-after`, `screen-step-000030-before`
- State `cursor`: "{\"x\":25,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "2d30647bb66ab610f0daa9ed83545ca57eb6b5d1f6fe895eb98e022bac6efeae" → "c91a9e8ca01848ca4966722da9f56e7acd67854ada1aa189f4937c85a113dd81"

### Step 31

- Expectation: Filter becomes "Shotcut cnd"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.905100386Z
- Evidence: `action-log`, `screen-step-000031-after`, `screen-step-000031-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "c91a9e8ca01848ca4966722da9f56e7acd67854ada1aa189f4937c85a113dd81" → "e2de2aca6dd3c0a2c03decd365aee2f4e6758a3c711102d0f2fabe6394585819"

### Step 32

- Expectation: Filter becomes "Shotcut cn"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.913915829Z
- Evidence: `action-log`, `screen-step-000032-after`, `screen-step-000032-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "e2de2aca6dd3c0a2c03decd365aee2f4e6758a3c711102d0f2fabe6394585819" → "52dccc45c7dcb9756801d8ce62f905e23bb172c7bd914ffdf69e6d95cb499406"

### Step 33

- Expectation: Filter becomes "Shotcut c"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.922752871Z
- Evidence: `action-log`, `screen-step-000033-after`, `screen-step-000033-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "52dccc45c7dcb9756801d8ce62f905e23bb172c7bd914ffdf69e6d95cb499406" → "4bdc6f2b55de14f6f4dbe1b7497f157b7ffac8c1ba75376f5963a2082e0328b2"

### Step 34

- Expectation: Filter becomes "Shotcut "
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.931581314Z
- Evidence: `action-log`, `screen-step-000034-after`, `screen-step-000034-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "4bdc6f2b55de14f6f4dbe1b7497f157b7ffac8c1ba75376f5963a2082e0328b2" → "30e8cfd18147dd3f6f760a513857502b85e48ca383152430f3727b732fd12c02"

### Step 35

- Expectation: Filter becomes "Shotcu"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.947730374Z
- Evidence: `action-log`, `screen-step-000035-after`, `screen-step-000035-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "30e8cfd18147dd3f6f760a513857502b85e48ca383152430f3727b732fd12c02" → "d7a2e7f5c03b17a3a3e6f6c3433b53dc811e5f95a58b7b8e171400cda977d40a"

### Step 36

- Expectation: One more invisible/visible character is removed (cursor x=15)
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.960418079Z
- Evidence: `action-log`, `screen-step-000036-after`, `screen-step-000036-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "d7a2e7f5c03b17a3a3e6f6c3433b53dc811e5f95a58b7b8e171400cda977d40a" → "aff55dc63710cae729ef2e095cd44d693af15f709d513231e82f01cac9f406d1"

### Step 37

- Expectation: Filter becomes "Shotc"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.973775495Z
- Evidence: `action-log`, `screen-step-000037-after`, `screen-step-000037-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"

### Step 38

- Expectation: Filter becomes "Shot"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.983073145Z
- Evidence: `action-log`, `screen-step-000038-after`, `screen-step-000038-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "aff55dc63710cae729ef2e095cd44d693af15f709d513231e82f01cac9f406d1" → "8af5c7a30428b3ac2615c2a4b30b369c510b330a008ecbaab390e3e4447bd9ef"

### Step 39

- Expectation: Filter becomes "Sho"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:46.992320694Z
- Evidence: `action-log`, `screen-step-000039-after`, `screen-step-000039-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "8af5c7a30428b3ac2615c2a4b30b369c510b330a008ecbaab390e3e4447bd9ef" → "c5ed5a0872e3975b20efb3b43d7b17924fe5f03cabcf6b66b4a219604247a644"

### Step 40

- Expectation: Filter becomes "Sh"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:47.005127401Z
- Evidence: `action-log`, `screen-step-000040-after`, `screen-step-000040-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"
- State `text`: "c5ed5a0872e3975b20efb3b43d7b17924fe5f03cabcf6b66b4a219604247a644" → "3a4506b0a6d734ec896911235956372be0d5303c31a9b5642b5664bc04192d53"

### Step 41

- Expectation: Filter becomes "S"
- Action: key `Backspace`
- Timestamp: 2026-12-26T08:58:47.028681481Z
- Evidence: `action-log`, `screen-step-000041-after`, `screen-step-000041-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "3a4506b0a6d734ec896911235956372be0d5303c31a9b5642b5664bc04192d53" → "63e327989ae3851e42d9b8a964540fdfedf5945fc17260873ca68c3ecae6148c"

### Step 42

- Expectation: Existing dependency is added back to Depends on (Relations count becomes 4)
- Action: click (15,7)
- Timestamp: 2026-12-26T08:58:47.050405932Z
- Evidence: `action-log`, `screen-step-000042-after`, `screen-step-000042-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `text`: "63e327989ae3851e42d9b8a964540fdfedf5945fc17260873ca68c3ecae6148c" → "4419e9a5aa229cb59598b1cd4b2293601f524c30481dca895fe972e506bdc9f3"

### Step 43

- Expectation: The highlighted candidate (Shortcut candidate, first row) is added to Depends on, or nothing changes
- Action: key `Enter`
- Timestamp: 2026-12-26T08:58:47.076125847Z
- Evidence: `action-log`, `screen-step-000043-after`, `screen-step-000043-before`
- State `status.level`: "info" → "error"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → "Error: Shortcut candidate: dependency cycle: Shortcut candidate depends on itself"
- State `text`: "4419e9a5aa229cb59598b1cd4b2293601f524c30481dca895fe972e506bdc9f3" → "1b339ddb7d26a196b26c6620a4ce9ca5d7e138481e5a7f13697717091ad410c0"

### Step 44

- Expectation: Focus moves to the Current dependencies list with Removable dependency selected
- Action: click (100,7)
- Timestamp: 2026-12-26T08:58:47.089591165Z
- Evidence: `action-log`, `screen-step-000044-after`, `screen-step-000044-before`
- State `text`: "1b339ddb7d26a196b26c6620a4ce9ca5d7e138481e5a7f13697717091ad410c0" → "8603f5728a699192ca57eb2c982ffee899816dcb39510fd8eaf0629798604ef5"

### Step 45

- Expectation: The Candidates panel gains focus with Shortcut candidate selected (no add yet)
- Action: click (15,3)
- Timestamp: 2026-12-26T08:58:47.104530106Z
- Evidence: `action-log`, `screen-step-000045-after`, `screen-step-000045-before`
- State `text`: "8603f5728a699192ca57eb2c982ffee899816dcb39510fd8eaf0629798604ef5" → "1b339ddb7d26a196b26c6620a4ce9ca5d7e138481e5a7f13697717091ad410c0"

### Step 46

- Expectation: The Current panel gains focus; depending on activation semantics either Shortcut candidate (old selection) or Removable dependency (clicked row) is removed
- Action: click (100,7)
- Timestamp: 2026-12-26T08:58:47.118866237Z
- Evidence: `action-log`, `screen-step-000046-after`, `screen-step-000046-before`
- State `text`: "1b339ddb7d26a196b26c6620a4ce9ca5d7e138481e5a7f13697717091ad410c0" → "8603f5728a699192ca57eb2c982ffee899816dcb39510fd8eaf0629798604ef5"

### Step 47

- Expectation: Removable dependency is removed from Depends on (count becomes 2: Existing, Enter)
- Action: key `Enter`
- Timestamp: 2026-12-26T08:58:47.132432456Z
- Evidence: `action-log`, `screen-step-000047-after`, `screen-step-000047-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARS5VV9NG0VECRSEFSWWXK0 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `status.level`: "error" → "info"
- State `status.text`: "Error: Shortcut candidate: dependency cycle: Shortcut candidate depends on itself" → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys "
- State `text`: "8603f5728a699192ca57eb2c982ffee899816dcb39510fd8eaf0629798604ef5" → "57ade53b847d4b1519ff037ca82452ef188ea3a13dea5c27de021ab404ac757e"

### Step 48

- Expectation: Shortcut candidate is added back to Depends on (count becomes 3)
- Action: click (15,3)
- Timestamp: 2026-12-26T08:58:47.150179443Z
- Evidence: `action-log`, `screen-step-000048-after`, `screen-step-000048-before`
- State `status.level`: "info" → "error"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → "Error: Shortcut candidate: dependency cycle: Shortcut candidate depends on itself"
- State `text`: "57ade53b847d4b1519ff037ca82452ef188ea3a13dea5c27de021ab404ac757e" → "f5229df162402773a638c69350c930fe7f20b20eb75ecc2430ac8a973b8e2183"

### Step 49

- Expectation: Only the selection moves to Enter candidate; Depends on stays at 3 items
- Action: click (15,11)
- Timestamp: 2026-12-26T08:58:47.164898781Z
- Evidence: `action-log`, `screen-step-000049-after`, `screen-step-000049-before`

### Step 50

- Expectation: Enter candidate is added to Depends on (count becomes 4)
- Action: key `Enter`
- Timestamp: 2026-12-26T08:58:47.173904326Z
- Evidence: `action-log`, `screen-step-000050-after`, `screen-step-000050-before`

### Step 51

- Expectation: Focus moves to Current panel; Shortcut candidate (first row) is removed by the focus-switch activation
- Action: click (100,7)
- Timestamp: 2026-12-26T08:58:47.18778495Z
- Evidence: `action-log`, `screen-step-000051-after`, `screen-step-000051-before`
- State `text`: "f5229df162402773a638c69350c930fe7f20b20eb75ecc2430ac8a973b8e2183" → "e8d2805a8de1092362125fe55abccb4dd6a673956af558acd8d1c1a570b446d5"

### Step 52

- Expectation: Only selection moves to Removable dependency; Depends on stays at 3 items
- Action: click (100,5)
- Timestamp: 2026-12-26T08:58:47.198175018Z
- Evidence: `action-log`, `screen-step-000052-after`, `screen-step-000052-before`

### Step 53

- Expectation: Removable dependency is removed from Depends on (count becomes 1: Existing only), or another item changes / nothing happens
- Action: key `Enter`
- Timestamp: 2026-12-26T08:58:47.207524569Z
- Evidence: `action-log`, `screen-step-000053-after`, `screen-step-000053-before`
- State `status.level`: "error" → "info"
- State `status.text`: "Error: Shortcut candidate: dependency cycle: Shortcut candidate depends on itself" → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys "
- State `text`: "e8d2805a8de1092362125fe55abccb4dd6a673956af558acd8d1c1a570b446d5" → "57ade53b847d4b1519ff037ca82452ef188ea3a13dea5c27de021ab404ac757e"

### Step 54

- Expectation: Shortcut candidate is added back to Depends on (count becomes 2: Shortcut, Existing)
- Action: click (15,3)
- Timestamp: 2026-12-26T08:58:47.234300401Z
- Evidence: `action-log`, `screen-step-000054-after`, `screen-step-000054-before`
- State `status.level`: "info" → "error"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → "Error: Shortcut candidate: dependency cycle: Shortcut candidate depends on itself"
- State `text`: "57ade53b847d4b1519ff037ca82452ef188ea3a13dea5c27de021ab404ac757e" → "f5229df162402773a638c69350c930fe7f20b20eb75ecc2430ac8a973b8e2183"

### Step 55

- Expectation: Selection moves to Enter candidate without adding; Depends on stays at 2
- Action: click (15,11)
- Timestamp: 2026-12-26T08:58:47.265723308Z
- Evidence: `action-log`, `screen-step-000055-after`, `screen-step-000055-before`

### Step 56

- Expectation: Enter candidate is added to Depends on (count becomes 3: Shortcut, Existing, Enter)
- Action: key `Enter`
- Timestamp: 2026-12-26T08:58:47.289803297Z
- Evidence: `action-log`, `screen-step-000056-after`, `screen-step-000056-before`

### Step 57

- Expectation: The editor closes and the main screen shows Work task still blocked with the three dependencies in the Depends on panel
- Action: key `Escape`
- Timestamp: 2026-12-26T08:58:47.310033824Z
- Evidence: `action-log`, `screen-step-000057-after`, `screen-step-000057-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `status.level`: "error" → "info"
- State `status.text`: "Error: Shortcut candidate: dependency cycle: Shortcut candidate depends on itself" → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys "
- State `text`: "f5229df162402773a638c69350c930fe7f20b20eb75ecc2430ac8a973b8e2183" → "4e7132d2d17ee585849c24925690dcfdb674eaf8fa908999b6ec91dd267f9ffe"

### Step 58

- Expectation: The dependency editor reopens with all three relations intact in Current dependencies
- Action: key `D`
- Timestamp: 2026-12-26T08:58:47.320440492Z
- Evidence: `action-log`, `screen-step-000058-after`, `screen-step-000058-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `text`: "4e7132d2d17ee585849c24925690dcfdb674eaf8fa908999b6ec91dd267f9ffe" → "29e62406ad4758282c3d77ab6abcde8371b95f7d394fc7c06a6e8930e6c9ee23"

### Step 59

- Expectation: The editor closes; the main page still shows Work task blocked with Enter candidate in Depends on
- Action: key `Escape`
- Timestamp: 2026-12-26T08:58:47.331265066Z
- Evidence: `action-log`, `screen-step-000059-after`, `screen-step-000059-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `text`: "29e62406ad4758282c3d77ab6abcde8371b95f7d394fc7c06a6e8930e6c9ee23" → "4e7132d2d17ee585849c24925690dcfdb674eaf8fa908999b6ec91dd267f9ffe"

### Step 60

- Expectation: Selection jumps to Existing dependency and the Details panel shows it
- Action: key `d`
- Timestamp: 2026-12-26T08:58:47.346212208Z
- Evidence: `action-log`, `screen-step-000060-after`, `screen-step-000060-before`

### Step 61

- Expectation: Selection moves to the next dependency, Existing dependency, and Details shows it
- Action: key `d`
- Timestamp: 2026-12-26T08:58:47.358460506Z
- Evidence: `action-log`, `screen-step-000061-after`, `screen-step-000061-before`

### Step 62

- Expectation: Either the selection advances to another dependency or it stays on Shortcut candidate, confirming no cycle
- Action: key `d`
- Timestamp: 2026-12-26T08:58:47.369644286Z
- Evidence: `action-log`, `screen-step-000062-after`, `screen-step-000062-before`

### Step 63

- Expectation: Selection moves to Existing dependency and Details shows its name
- Action: key `Up`
- Timestamp: 2026-12-26T08:58:47.380870767Z
- Evidence: `action-log`, `screen-step-000063-after`, `screen-step-000063-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARS5VVAH833CZAA7ZKY8XPA\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARS5VVAH833CZAA7ZKY8XPA\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARS5VV6A6G8YJYB2MFCG0EC [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARS5VV7AESV7V8JZ70RD1D7\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARS5VV7AESV7V8JZ70RD1D7\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "BUG-01MARS5VVAH833CZAA7ZKY8XPA" → "TSK-01MARS5VV7AESV7V8JZ70RD1D7"
- State `text`: "4e7132d2d17ee585849c24925690dcfdb674eaf8fa908999b6ec91dd267f9ffe" → "5949e6b083fbb507f5f8e01c2b63653513e004b67cfa0507f82da35d805b456f"

### Step 64

- Expectation: Selection returns to Work task and Details shows Work task
- Action: key `b`
- Timestamp: 2026-12-26T08:58:47.392608457Z
- Evidence: `action-log`, `screen-step-000064-after`, `screen-step-000064-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARS5VV6A6G8YJYB2MFCG0EC [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARS5VV7AESV7V8JZ70RD1D7\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARS5VV7AESV7V8JZ70RD1D7\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARS5VV7AESV7V8JZ70RD1D7 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARS5VV858DEADZMESPDJE5W [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARS5VV6A6G8YJYB2MFCG0EC\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARS5VV6A6G8YJYB2MFCG0EC\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MARS5VV7AESV7V8JZ70RD1D7" → "TSK-01MARS5VV6A6G8YJYB2MFCG0EC"
- State `text`: "5949e6b083fbb507f5f8e01c2b63653513e004b67cfa0507f82da35d805b456f" → "60bc0eb12e82d0888929bbd7e6673b3aa91bbf897522c84b2717de66242cccb6"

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
- `screen-step-000060-after` (snapshot): `screens/step-000060-after.json`, step 60 — After step
- `screen-step-000060-before` (snapshot): `screens/step-000060-before.json`, step 60 — Before step
- `screen-step-000061-after` (snapshot): `screens/step-000061-after.json`, step 61 — After step
- `screen-step-000061-before` (snapshot): `screens/step-000061-before.json`, step 61 — Before step
- `screen-step-000062-after` (snapshot): `screens/step-000062-after.json`, step 62 — After step
- `screen-step-000062-before` (snapshot): `screens/step-000062-before.json`, step 62 — Before step
- `screen-step-000063-after` (snapshot): `screens/step-000063-after.json`, step 63 — After step
- `screen-step-000063-before` (snapshot): `screens/step-000063-before.json`, step 63 — Before step
- `screen-step-000064-after` (snapshot): `screens/step-000064-after.json`, step 64 — After step
- `screen-step-000064-before` (snapshot): `screens/step-000064-before.json`, step 64 — Before step
- `service-events` (events): `events.jsonl`
