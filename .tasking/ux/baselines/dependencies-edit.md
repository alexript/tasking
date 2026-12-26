# UX report RPT-01MARTCAEWXP7P6VX5A7T3HD69

- Scenario: `dependencies-edit` (version 1)
- Persona: `newcomer`
- Fixture version: 1
- Rules version: 1
- Locale: en-US
- Started: 2026-12-26T09:19:46.65753676Z
- Finished: 2026-12-26T09:19:47.635703351Z
- Goal achieved: true
- End reason: finished

## Summary

Fresh dependencies-edit run on the fixed mouse-selection editor. Deterministic keyboard flow: add Enter candidate with Enter, add Shortcut candidate with a, remove Removable dependency by filtering it and pressing r on the highlighted candidate (order-independent), close/reopen, three d jumps visit every dependency, b returns to Work task.

## Success criteria

- `blocked_jump`: achieved=true; actual: [::b][#800080]Work task[-][::-]

[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#008080]blocked[-]

; evidence: `screen-final`
- `blocked_state_visible`: achieved=true; actual: [::b][#800080]Work task[-][::-]

[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#008080]blocked[-]

; evidence: `screen-final`
- `close_preserves_relations`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `dependency_jump`: achieved=true; actual: [::b][#800080]Existing dependency[-][::-]

[#696969]ID:[-] TSK-01MARTCAEE2M4AJ71MJ11P3DR9
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#696969]open[-]

; evidence: `screen-step-000050-after`
- `editor_opens`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `enter_candidate_added`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `enter_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `entity_count_preserved`: achieved=true; actual: main; evidence: `screen-final`
- `existing_dependency_preserved`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_added`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`

## Steps

### Step 1

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-26T09:19:46.679662533Z
- Evidence: `action-log`, `screen-step-000001-after`, `screen-step-000001-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies epic[-][::-]\\n\\n[#696969]ID:[-] EPI-01MARTCAECE5RRXZ8R4GCVQH4H\\n[#696969]Kind:[-] [#800080]epic[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MARTCAECE5RRXZ8R4GCVQH4H\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies story[-][::-]\\n\\n[#696969]ID:[-] STO-01MARTCAEDRQCPXR7GT3PKC9JG\\n[#696969]Kind:[-] [#008b8b]story[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MARTCAEDRQCPXR7GT3PKC9JG\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "EPI-01MARTCAECE5RRXZ8R4GCVQH4H" → "STO-01MARTCAEDRQCPXR7GT3PKC9JG"
- State `text`: "fe7a38404880c8205aee90de795e650559fec29d10538d00ccbe4fbd70fe4bd6" → "78551255d1a262eff47de330c32ea5ac1e44ef0cdbac1e6cdf293a4f501c74a4"

### Step 2

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-26T09:19:46.701933308Z
- Evidence: `action-log`, `screen-step-000002-after`, `screen-step-000002-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies story[-][::-]\\n\\n[#696969]ID:[-] STO-01MARTCAEDRQCPXR7GT3PKC9JG\\n[#696969]Kind:[-] [#008b8b]story[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MARTCAEDRQCPXR7GT3PKC9JG\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEEQ75FZS2TGD942ATZ [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "STO-01MARTCAEDRQCPXR7GT3PKC9JG" → "TSK-01MARTCAEDHFZKBYAXK1NQQSNV"
- State `text`: "78551255d1a262eff47de330c32ea5ac1e44ef0cdbac1e6cdf293a4f501c74a4" → "2e54741ff58949152f4b76737b693f2ff40b4020d4dbe51e054876851376875f"

### Step 3

- Expectation: Dependency editor opens for Work task
- Action: key `D`
- Timestamp: 2026-12-26T09:19:46.729443872Z
- Evidence: `action-log`, `screen-step-000003-after`, `screen-step-000003-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEEQ75FZS2TGD942ATZ [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEEQ75FZS2TGD942ATZ [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `text`: "2e54741ff58949152f4b76737b693f2ff40b4020d4dbe51e054876851376875f" → "eaf830e3f531be3e888d6acfe8ed921c920f5371f5eccf405d5dcb6b6bc369df"

### Step 4

- Expectation: Filter candidates to Enter candidate
- Action: text "Enter candidate"
- Timestamp: 2026-12-26T09:19:46.785850923Z
- Evidence: `action-log`, `screen-step-000004-after`, `screen-step-000004-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "eaf830e3f531be3e888d6acfe8ed921c920f5371f5eccf405d5dcb6b6bc369df" → "c8e41f805832b749f9dd7c4119170f9d6fff52cb81be7f87cc04a236305d69fa"

### Step 5

- Expectation: Enter adds Enter candidate to Depends on
- Action: key `Enter`
- Timestamp: 2026-12-26T09:19:46.802632906Z
- Evidence: `action-log`, `screen-step-000005-after`, `screen-step-000005-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEEQ75FZS2TGD942ATZ [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEEQ75FZS2TGD942ATZ [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "c8e41f805832b749f9dd7c4119170f9d6fff52cb81be7f87cc04a236305d69fa" → "187249aafb7ea68621fd878892b743521a5fdfb6b12c1d0c7a125bd86b7bd826"

### Step 6

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.823791163Z
- Evidence: `action-log`, `screen-step-000006-after`, `screen-step-000006-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "187249aafb7ea68621fd878892b743521a5fdfb6b12c1d0c7a125bd86b7bd826" → "0e34a0a840fa77e9dac975c53eb54815970886387122928d079cb278bcf75a50"

### Step 7

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.839994736Z
- Evidence: `action-log`, `screen-step-000007-after`, `screen-step-000007-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "0e34a0a840fa77e9dac975c53eb54815970886387122928d079cb278bcf75a50" → "1859405bdaf3d5f9cb9b54b97c4ab7ee9df4b18ead0105e6df031c05452e47d2"

### Step 8

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.853032356Z
- Evidence: `action-log`, `screen-step-000008-after`, `screen-step-000008-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "1859405bdaf3d5f9cb9b54b97c4ab7ee9df4b18ead0105e6df031c05452e47d2" → "96ea9da489fc7b7bc15d8e80a40ae51e8692cb2948f45b5a686091f1c6d5c568"

### Step 9

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.86575897Z
- Evidence: `action-log`, `screen-step-000009-after`, `screen-step-000009-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "96ea9da489fc7b7bc15d8e80a40ae51e8692cb2948f45b5a686091f1c6d5c568" → "3aa47091143b15c92aba84c80e29740483a547ede0a86dc3b7fec2bbdd003057"

### Step 10

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.878409384Z
- Evidence: `action-log`, `screen-step-000010-after`, `screen-step-000010-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "3aa47091143b15c92aba84c80e29740483a547ede0a86dc3b7fec2bbdd003057" → "e0e173ada130737a1a12eea345c006f16da2a13701c6aa7bc0a63f2779d61170"

### Step 11

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.895508172Z
- Evidence: `action-log`, `screen-step-000011-after`, `screen-step-000011-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "e0e173ada130737a1a12eea345c006f16da2a13701c6aa7bc0a63f2779d61170" → "16b5bd592e862f955249026ae2130be860a956d0db3e4acbe8e5ef9286fb9938"

### Step 12

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.90728707Z
- Evidence: `action-log`, `screen-step-000012-after`, `screen-step-000012-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"
- State `text`: "16b5bd592e862f955249026ae2130be860a956d0db3e4acbe8e5ef9286fb9938" → "fc7c167c84129b0cecc9affca83a94b9b2c72c9986663faadd988281a4918d2c"

### Step 13

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.920613195Z
- Evidence: `action-log`, `screen-step-000013-after`, `screen-step-000013-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "fc7c167c84129b0cecc9affca83a94b9b2c72c9986663faadd988281a4918d2c" → "2714efb93fb23c5003af1c658dd79a87961a2edc4549eac900ac2b04d30b422e"

### Step 14

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.932659398Z
- Evidence: `action-log`, `screen-step-000014-after`, `screen-step-000014-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "2714efb93fb23c5003af1c658dd79a87961a2edc4549eac900ac2b04d30b422e" → "a87b166383dce6884eb3a92f1e886e031eae3e4e66e44ab9517d6a8e24e53d3d"

### Step 15

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.953229745Z
- Evidence: `action-log`, `screen-step-000015-after`, `screen-step-000015-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"

### Step 16

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.979766692Z
- Evidence: `action-log`, `screen-step-000016-after`, `screen-step-000016-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "a87b166383dce6884eb3a92f1e886e031eae3e4e66e44ab9517d6a8e24e53d3d" → "6797f155d4e8aac952d09e1dd0dc8a9c5ef27b49482c1d90b5c48895e60f357e"

### Step 17

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:46.992547308Z
- Evidence: `action-log`, `screen-step-000017-after`, `screen-step-000017-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"
- State `text`: "6797f155d4e8aac952d09e1dd0dc8a9c5ef27b49482c1d90b5c48895e60f357e" → "f0d73be01f177a4faacbc5df23a8ef869111475ea9caa968915ee3928139492b"

### Step 18

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.008804282Z
- Evidence: `action-log`, `screen-step-000018-after`, `screen-step-000018-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "f0d73be01f177a4faacbc5df23a8ef869111475ea9caa968915ee3928139492b" → "12b6b00d911bbeae073f431a4ad8d85ce153fd1dc6af4a61f5a9a685b2cd1b86"

### Step 19

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.0335958Z
- Evidence: `action-log`, `screen-step-000019-after`, `screen-step-000019-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "12b6b00d911bbeae073f431a4ad8d85ce153fd1dc6af4a61f5a9a685b2cd1b86" → "f31f84223e327eb8927523dbea81589bed5c317f10d6ce346dbb3159555d63af"

### Step 20

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.049126662Z
- Evidence: `action-log`, `screen-step-000020-after`, `screen-step-000020-before`
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "f31f84223e327eb8927523dbea81589bed5c317f10d6ce346dbb3159555d63af" → "5aec4ec25178e23c502c7a40b47468a2afdfa277e22df4bd19a3829cc8908a06"

### Step 21

- Expectation: Filter candidates to Shortcut candidate
- Action: text "Shortcut candidate"
- Timestamp: 2026-12-26T09:19:47.10302437Z
- Evidence: `action-log`, `screen-step-000021-after`, `screen-step-000021-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":27,\"y\":1,\"visible\":true}"
- State `text`: "5aec4ec25178e23c502c7a40b47468a2afdfa277e22df4bd19a3829cc8908a06" → "abd3b36438451f5a959563d87b7dea10d70e74399d7384cf587f6676d140ea4c"

### Step 22

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-26T09:19:47.116457597Z
- Evidence: `action-log`, `screen-step-000022-after`, `screen-step-000022-before`
- State `cursor`: "{\"x\":27,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `text`: "abd3b36438451f5a959563d87b7dea10d70e74399d7384cf587f6676d140ea4c" → "e3156d5b154e25932d79f6a755e5a27a3dfaa6bf565d8f2f24d273d9037ff813"

### Step 23

- Expectation: The a shortcut adds Shortcut candidate to Depends on
- Action: key `a`
- Timestamp: 2026-12-26T09:19:47.133436183Z
- Evidence: `action-log`, `screen-step-000023-after`, `screen-step-000023-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEEQ75FZS2TGD942ATZ [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEEQ75FZS2TGD942ATZ [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "e3156d5b154e25932d79f6a755e5a27a3dfaa6bf565d8f2f24d273d9037ff813" → "bcd55d7fb194a1f74d9e0e7d996c8a8c61a8b633aa82649e9c5bd915eb14917e"

### Step 24

- Expectation: Focus moves back to the fuzzy input
- Action: key `Backtab`
- Timestamp: 2026-12-26T09:19:47.146677406Z
- Evidence: `action-log`, `screen-step-000024-after`, `screen-step-000024-before`
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":27,\"y\":1,\"visible\":true}"
- State `text`: "bcd55d7fb194a1f74d9e0e7d996c8a8c61a8b633aa82649e9c5bd915eb14917e" → "07a34597c8c825e6f7109f9c65f028c8d348ded4bbee53172d43bc6f7c6e7da6"

### Step 25

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.160057632Z
- Evidence: `action-log`, `screen-step-000025-after`, `screen-step-000025-before`
- State `cursor`: "{\"x\":27,\"y\":1,\"visible\":true}" → "{\"x\":26,\"y\":1,\"visible\":true}"
- State `text`: "07a34597c8c825e6f7109f9c65f028c8d348ded4bbee53172d43bc6f7c6e7da6" → "04363c31b4d2f73d846977cd36fc2f5f3ef433a3aefe10dd105418460543efcc"

### Step 26

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.174402474Z
- Evidence: `action-log`, `screen-step-000026-after`, `screen-step-000026-before`
- State `cursor`: "{\"x\":26,\"y\":1,\"visible\":true}" → "{\"x\":25,\"y\":1,\"visible\":true}"
- State `text`: "04363c31b4d2f73d846977cd36fc2f5f3ef433a3aefe10dd105418460543efcc" → "f98f9db3e75dcb862d91c44c4ec20d5567d3035bbdc58adb5e458ebce20a7250"

### Step 27

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.187300791Z
- Evidence: `action-log`, `screen-step-000027-after`, `screen-step-000027-before`
- State `cursor`: "{\"x\":25,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "f98f9db3e75dcb862d91c44c4ec20d5567d3035bbdc58adb5e458ebce20a7250" → "891bfb86473077e370f149af260042a0d317c19b3cf6b4b3ee08044e20bff661"

### Step 28

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.20679982Z
- Evidence: `action-log`, `screen-step-000028-after`, `screen-step-000028-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "891bfb86473077e370f149af260042a0d317c19b3cf6b4b3ee08044e20bff661" → "170beac26f55b89ce000e0be5aaa7cc3e669849704068e5ab5f0bd6cea173e97"

### Step 29

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.219063627Z
- Evidence: `action-log`, `screen-step-000029-after`, `screen-step-000029-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "170beac26f55b89ce000e0be5aaa7cc3e669849704068e5ab5f0bd6cea173e97" → "6d004882d1dc23e492a2a61c2cdca5d5b8f26234efaf3639a29fc1afa31614d7"

### Step 30

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.231209431Z
- Evidence: `action-log`, `screen-step-000030-after`, `screen-step-000030-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "6d004882d1dc23e492a2a61c2cdca5d5b8f26234efaf3639a29fc1afa31614d7" → "79b7321a839b45840d07ef480f197a068173cab9a6c4df5f62aa72c5810d9200"

### Step 31

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.243226534Z
- Evidence: `action-log`, `screen-step-000031-after`, `screen-step-000031-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "79b7321a839b45840d07ef480f197a068173cab9a6c4df5f62aa72c5810d9200" → "4507aa8151517c693d274a984cc76b102712705c4152899ca8aeeaa6b1333a8d"

### Step 32

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.266257622Z
- Evidence: `action-log`, `screen-step-000032-after`, `screen-step-000032-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "4507aa8151517c693d274a984cc76b102712705c4152899ca8aeeaa6b1333a8d" → "f0166a2d68a20b8a1bd696a234bb2981b56d156ac43ba2466b083bda0b6e1787"

### Step 33

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.282345094Z
- Evidence: `action-log`, `screen-step-000033-after`, `screen-step-000033-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "f0166a2d68a20b8a1bd696a234bb2981b56d156ac43ba2466b083bda0b6e1787" → "909f1a81e31e00de0b46480432985d32abb890a1e81332d5d61c7c0aa36ef051"

### Step 34

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.299892489Z
- Evidence: `action-log`, `screen-step-000034-after`, `screen-step-000034-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"

### Step 35

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.32009073Z
- Evidence: `action-log`, `screen-step-000035-after`, `screen-step-000035-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "909f1a81e31e00de0b46480432985d32abb890a1e81332d5d61c7c0aa36ef051" → "e68963eb5fc70836870bbabea79d30d80bfd56564682c598f9b40670a84bba7f"

### Step 36

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.338597642Z
- Evidence: `action-log`, `screen-step-000036-after`, `screen-step-000036-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "e68963eb5fc70836870bbabea79d30d80bfd56564682c598f9b40670a84bba7f" → "8847353ddd73ffcc700159997aedf9d1c0e6e10b17cdc0c7a9dcb4afc8a7c90e"

### Step 37

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.358251173Z
- Evidence: `action-log`, `screen-step-000037-after`, `screen-step-000037-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"
- State `text`: "8847353ddd73ffcc700159997aedf9d1c0e6e10b17cdc0c7a9dcb4afc8a7c90e" → "72a116aa775ebd6b0a3d55305d0a31cfb80b425ff85677fee70dff7246366cf7"

### Step 38

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.370916187Z
- Evidence: `action-log`, `screen-step-000038-after`, `screen-step-000038-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "72a116aa775ebd6b0a3d55305d0a31cfb80b425ff85677fee70dff7246366cf7" → "709664a54a061a93cb7db1aaca1a159e79a0241a5d87bd3f2f3e19bd25f0d7e7"

### Step 39

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.383908606Z
- Evidence: `action-log`, `screen-step-000039-after`, `screen-step-000039-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"
- State `text`: "709664a54a061a93cb7db1aaca1a159e79a0241a5d87bd3f2f3e19bd25f0d7e7" → "ecb1ab5e9fbbfa16a0649b916648d7bcca73cf7068886d079c50c02e76cd8c06"

### Step 40

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.396843524Z
- Evidence: `action-log`, `screen-step-000040-after`, `screen-step-000040-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "ecb1ab5e9fbbfa16a0649b916648d7bcca73cf7068886d079c50c02e76cd8c06" → "f4173199ee2df28c8a74cc7bb17591ba8ce092ab9c89ee154cb71e4ef0874f28"

### Step 41

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.411249167Z
- Evidence: `action-log`, `screen-step-000041-after`, `screen-step-000041-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "f4173199ee2df28c8a74cc7bb17591ba8ce092ab9c89ee154cb71e4ef0874f28" → "0af2e2f734357a8d6814bfe38c2d48aec646880ad68e71d6180240aa0d973e3a"

### Step 42

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:19:47.430057584Z
- Evidence: `action-log`, `screen-step-000042-after`, `screen-step-000042-before`
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "0af2e2f734357a8d6814bfe38c2d48aec646880ad68e71d6180240aa0d973e3a" → "2bfe5e21e7d5767ff2af72a680c0573fce60fb5ec5a9728a252989f8ee1d1d21"

### Step 43

- Expectation: Filter candidates to Removable dependency
- Action: text "Removable dependency"
- Timestamp: 2026-12-26T09:19:47.48974389Z
- Evidence: `action-log`, `screen-step-000043-after`, `screen-step-000043-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":29,\"y\":1,\"visible\":true}"
- State `text`: "2bfe5e21e7d5767ff2af72a680c0573fce60fb5ec5a9728a252989f8ee1d1d21" → "b098cc9093105b25082c51d163711eb63d61b009f5548a5a6928addaaea6bee1"

### Step 44

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-26T09:19:47.502278701Z
- Evidence: `action-log`, `screen-step-000044-after`, `screen-step-000044-before`
- State `cursor`: "{\"x\":29,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `text`: "b098cc9093105b25082c51d163711eb63d61b009f5548a5a6928addaaea6bee1" → "728211ea6c8696da21b112744835718c02080bbfbac8671e48d6a2ca39750bfe"

### Step 45

- Expectation: The r shortcut removes the highlighted Removable dependency
- Action: key `r`
- Timestamp: 2026-12-26T09:19:47.515529525Z
- Evidence: `action-log`, `screen-step-000045-after`, `screen-step-000045-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEEQ75FZS2TGD942ATZ [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "728211ea6c8696da21b112744835718c02080bbfbac8671e48d6a2ca39750bfe" → "4bfc013fcaec77ea83286d40cacc629690832f90e1dd2e6e809251ca489343cc"

### Step 46

- Expectation: The editor closes back to the main page
- Action: key `Escape`
- Timestamp: 2026-12-26T09:19:47.535846267Z
- Evidence: `action-log`, `screen-step-000046-after`, `screen-step-000046-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `text`: "4bfc013fcaec77ea83286d40cacc629690832f90e1dd2e6e809251ca489343cc" → "5522c5aa8c11e8ae349fb3a5f5959488f0b1786bf60fba563c39c1cb1a027a04"

### Step 47

- Expectation: The dependency editor reopens with relations intact
- Action: key `D`
- Timestamp: 2026-12-26T09:19:47.549897604Z
- Evidence: `action-log`, `screen-step-000047-after`, `screen-step-000047-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `text`: "5522c5aa8c11e8ae349fb3a5f5959488f0b1786bf60fba563c39c1cb1a027a04" → "6370c8551e421b3b7884c19c1d4a3830e998dfa78dcfece6fcaf1166d3444141"

### Step 48

- Expectation: The editor closes again without changes
- Action: key `Escape`
- Timestamp: 2026-12-26T09:19:47.564933658Z
- Evidence: `action-log`, `screen-step-000048-after`, `screen-step-000048-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `text`: "6370c8551e421b3b7884c19c1d4a3830e998dfa78dcfece6fcaf1166d3444141" → "5522c5aa8c11e8ae349fb3a5f5959488f0b1786bf60fba563c39c1cb1a027a04"

### Step 49

- Expectation: d dependency jump 1 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-26T09:19:47.580065513Z
- Evidence: `action-log`, `screen-step-000049-after`, `screen-step-000049-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARTCAEDHFZKBYAXK1NQQSNV [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARTCAEFGW75VN44TFC49RZS\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARTCAEFGW75VN44TFC49RZS\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MARTCAEDHFZKBYAXK1NQQSNV" → "BUG-01MARTCAEFGW75VN44TFC49RZS"
- State `text`: "5522c5aa8c11e8ae349fb3a5f5959488f0b1786bf60fba563c39c1cb1a027a04" → "14a04d8c00602e09427a815a00b3c07bc616c00994496823fb0073507d361a2a"

### Step 50

- Expectation: d dependency jump 2 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-26T09:19:47.594420055Z
- Evidence: `action-log`, `screen-step-000050-after`, `screen-step-000050-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARTCAEDHFZKBYAXK1NQQSNV [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARTCAEFGW75VN44TFC49RZS\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARTCAEFGW75VN44TFC49RZS\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARTCAEDHFZKBYAXK1NQQSNV [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEE2M4AJ71MJ11P3DR9\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEE2M4AJ71MJ11P3DR9\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "BUG-01MARTCAEFGW75VN44TFC49RZS" → "TSK-01MARTCAEE2M4AJ71MJ11P3DR9"
- State `text`: "14a04d8c00602e09427a815a00b3c07bc616c00994496823fb0073507d361a2a" → "754fd84b659d3c01b4a70cc730a6c6f6fab52e8c3ed99457c0dd04dbf4b20ee4"

### Step 51

- Expectation: d dependency jump 3 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-26T09:19:47.614667596Z
- Evidence: `action-log`, `screen-step-000051-after`, `screen-step-000051-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARTCAEDHFZKBYAXK1NQQSNV [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEE2M4AJ71MJ11P3DR9\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEE2M4AJ71MJ11P3DR9\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARTCAEDHFZKBYAXK1NQQSNV [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Enter candidate[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEF0QXENY6J17ANATY6\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEF0QXENY6J17ANATY6\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MARTCAEE2M4AJ71MJ11P3DR9" → "TSK-01MARTCAEF0QXENY6J17ANATY6"
- State `text`: "754fd84b659d3c01b4a70cc730a6c6f6fab52e8c3ed99457c0dd04dbf4b20ee4" → "df1f79d2e4b95f25c0cce595b628ae1c823c98a580f10013c4b2d65082f34ee7"

### Step 52

- Expectation: b returns to the blocking Work task
- Action: key `b`
- Timestamp: 2026-12-26T09:19:47.629321343Z
- Evidence: `action-log`, `screen-step-000052-after`, `screen-step-000052-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARTCAEDHFZKBYAXK1NQQSNV [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Enter candidate[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEF0QXENY6J17ANATY6\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEF0QXENY6J17ANATY6\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARTCAEFGW75VN44TFC49RZS [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARTCAEE2M4AJ71MJ11P3DR9 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARTCAEF0QXENY6J17ANATY6 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARTCAEDHFZKBYAXK1NQQSNV\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARTCAEDHFZKBYAXK1NQQSNV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MARTCAEF0QXENY6J17ANATY6" → "TSK-01MARTCAEDHFZKBYAXK1NQQSNV"
- State `text`: "df1f79d2e4b95f25c0cce595b628ae1c823c98a580f10013c4b2d65082f34ee7" → "5522c5aa8c11e8ae349fb3a5f5959488f0b1786bf60fba563c39c1cb1a027a04"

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
