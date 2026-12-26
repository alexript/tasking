# UX report RPT-01MARSWE8TFX8Q0YYCHB3AQANT

- Scenario: `dependencies-edit` (version 1)
- Persona: `newcomer`
- Fixture version: 1
- Rules version: 1
- Locale: en-US
- Started: 2026-12-26T09:11:06.278214452Z
- Finished: 2026-12-26T09:11:07.956387147Z
- Goal achieved: true
- End reason: finished

## Summary

Fresh dependencies-edit run on the fixed mouse-selection editor; keyboard-only flow: add Enter candidate with Enter, add Shortcut candidate with a, remove Removable dependency with r, close/reopen, jump d/b.

## Success criteria

- `blocked_jump`: achieved=true; actual: [::b][#800080]Work task[-][::-]

[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#008080]blocked[-]

; evidence: `screen-final`
- `blocked_state_visible`: achieved=true; actual: [::b][#800080]Work task[-][::-]

[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#008080]blocked[-]

; evidence: `screen-final`
- `close_preserves_relations`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `dependency_jump`: achieved=true; actual: [::b][#800080]Existing dependency[-][::-]

[#696969]ID:[-] TSK-01MARSWE81ZG71WDKVCH5B3V32
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#696969]open[-]

; evidence: `screen-step-000032-after`
- `editor_opens`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `enter_candidate_added`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `enter_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `entity_count_preserved`: achieved=true; actual: main; evidence: `screen-final`
- `existing_dependency_preserved`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_added`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`

## Steps

### Step 1

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-26T09:11:06.312557327Z
- Evidence: `action-log`, `screen-step-000001-after`, `screen-step-000001-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies epic[-][::-]\\n\\n[#696969]ID:[-] EPI-01MARSWE7Z7WJJ8YB7BBXB0CYV\\n[#696969]Kind:[-] [#800080]epic[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MARSWE7Z7WJJ8YB7BBXB0CYV\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies story[-][::-]\\n\\n[#696969]ID:[-] STO-01MARSWE8000FGHSE797CC1534\\n[#696969]Kind:[-] [#008b8b]story[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MARSWE8000FGHSE797CC1534\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "EPI-01MARSWE7Z7WJJ8YB7BBXB0CYV" → "STO-01MARSWE8000FGHSE797CC1534"
- State `text`: "34ac64eaf18ec86db6b8e9aff4d2c2c2f5d1cab2eaec81a9464642a6c1e3daff" → "4f6c39b5a05adabfbb13314d5b273c9b5ef2b040dfba59c492adaa7b74418bfb"

### Step 2

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-26T09:11:06.3527306Z
- Evidence: `action-log`, `screen-step-000002-after`, `screen-step-000002-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies story[-][::-]\\n\\n[#696969]ID:[-] STO-01MARSWE8000FGHSE797CC1534\\n[#696969]Kind:[-] [#008b8b]story[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MARSWE8000FGHSE797CC1534\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARSWE816TE4NMG0N9XZS7R8 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "STO-01MARSWE8000FGHSE797CC1534" → "TSK-01MARSWE802WFPDEAATQ8TRM0W"
- State `text`: "4f6c39b5a05adabfbb13314d5b273c9b5ef2b040dfba59c492adaa7b74418bfb" → "ca879b567cea99b64043500456b16d37f5a21bd9fbe101782499f4b8f250099c"

### Step 3

- Expectation: Dependency editor opens for Work task
- Action: key `D`
- Timestamp: 2026-12-26T09:11:06.400174294Z
- Evidence: `action-log`, `screen-step-000003-after`, `screen-step-000003-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARSWE816TE4NMG0N9XZS7R8 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARSWE816TE4NMG0N9XZS7R8 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `text`: "ca879b567cea99b64043500456b16d37f5a21bd9fbe101782499f4b8f250099c" → "1404b7784b44e3f809a034e6d551a0ba20f8e128492e96061b41e1b04a5a14bb"

### Step 4

- Expectation: Filter candidates to Enter candidate
- Action: text "Enter candidate"
- Timestamp: 2026-12-26T09:11:06.488896279Z
- Evidence: `action-log`, `screen-step-000004-after`, `screen-step-000004-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "1404b7784b44e3f809a034e6d551a0ba20f8e128492e96061b41e1b04a5a14bb" → "2c6b8b511e6eadb85ffd4e9dd661863c671ef1d7cde7b2babd02f023c03a5a8c"

### Step 5

- Expectation: Enter adds Enter candidate to Depends on
- Action: key `Enter`
- Timestamp: 2026-12-26T09:11:06.517274354Z
- Evidence: `action-log`, `screen-step-000005-after`, `screen-step-000005-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARSWE816TE4NMG0N9XZS7R8 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARSWE816TE4NMG0N9XZS7R8 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "2c6b8b511e6eadb85ffd4e9dd661863c671ef1d7cde7b2babd02f023c03a5a8c" → "7383bbcd006143bff5e9262b9cda0108db59b1f9f278fe310ff1d4eeab97fc36"

### Step 6

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.560783183Z
- Evidence: `action-log`, `screen-step-000006-after`, `screen-step-000006-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "7383bbcd006143bff5e9262b9cda0108db59b1f9f278fe310ff1d4eeab97fc36" → "e7888b91f9ec8abe3d9ec90709a8b83d02620405171c66820740bacbfa1bce6e"

### Step 7

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.60597924Z
- Evidence: `action-log`, `screen-step-000007-after`, `screen-step-000007-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "e7888b91f9ec8abe3d9ec90709a8b83d02620405171c66820740bacbfa1bce6e" → "d376abd131f61e4a736adf60665420acd3d31f177433dc39a7fc895a62f7fb61"

### Step 8

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.641890541Z
- Evidence: `action-log`, `screen-step-000008-after`, `screen-step-000008-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "d376abd131f61e4a736adf60665420acd3d31f177433dc39a7fc895a62f7fb61" → "4aee1be9a2f641fd2854199e232eee104be6fd7ad2ee544f146e09785b63ac72"

### Step 9

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.689204033Z
- Evidence: `action-log`, `screen-step-000009-after`, `screen-step-000009-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "4aee1be9a2f641fd2854199e232eee104be6fd7ad2ee544f146e09785b63ac72" → "48d39c1740b3b0a9b257d081183122d1d9623140987322e57f03cf782e7dee9e"

### Step 10

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.732841463Z
- Evidence: `action-log`, `screen-step-000010-after`, `screen-step-000010-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "48d39c1740b3b0a9b257d081183122d1d9623140987322e57f03cf782e7dee9e" → "b54693254d8134034e62125a1d2cd76250ad985a3c42ebba1a79bdf9c3288692"

### Step 11

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.78398462Z
- Evidence: `action-log`, `screen-step-000011-after`, `screen-step-000011-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "b54693254d8134034e62125a1d2cd76250ad985a3c42ebba1a79bdf9c3288692" → "46ac2edd5358a86fa3a3bf7eee399639b638168373ba8470b948068f0c5416e7"

### Step 12

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.802965037Z
- Evidence: `action-log`, `screen-step-000012-after`, `screen-step-000012-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"
- State `text`: "46ac2edd5358a86fa3a3bf7eee399639b638168373ba8470b948068f0c5416e7" → "e21314b89f7272b2aea8ff23ffc7e66232879e6564429843c5f05ec3f3d9c3a5"

### Step 13

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.821592249Z
- Evidence: `action-log`, `screen-step-000013-after`, `screen-step-000013-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "e21314b89f7272b2aea8ff23ffc7e66232879e6564429843c5f05ec3f3d9c3a5" → "73f01a1ddae414ee01b5896e33b15ead32b21bcecfec5ee5a0f63c4d266e5fcb"

### Step 14

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.843819621Z
- Evidence: `action-log`, `screen-step-000014-after`, `screen-step-000014-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "73f01a1ddae414ee01b5896e33b15ead32b21bcecfec5ee5a0f63c4d266e5fcb" → "550997153b8e7584372af27b9d20c671456aa5b3e8c107315709856d6bad032f"

### Step 15

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.894193665Z
- Evidence: `action-log`, `screen-step-000015-after`, `screen-step-000015-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"

### Step 16

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.941465056Z
- Evidence: `action-log`, `screen-step-000016-after`, `screen-step-000016-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "550997153b8e7584372af27b9d20c671456aa5b3e8c107315709856d6bad032f" → "db26fcddc898a4c4dca738d66437c658b45f2f4fcd156cfbf0a5c56ef61fb38e"

### Step 17

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:06.995232656Z
- Evidence: `action-log`, `screen-step-000017-after`, `screen-step-000017-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"
- State `text`: "db26fcddc898a4c4dca738d66437c658b45f2f4fcd156cfbf0a5c56ef61fb38e" → "32c51bff82c6a3562228bb1b46e4efa268b738d751d310fef5eb446818df3f6f"

### Step 18

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:07.057967206Z
- Evidence: `action-log`, `screen-step-000018-after`, `screen-step-000018-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "32c51bff82c6a3562228bb1b46e4efa268b738d751d310fef5eb446818df3f6f" → "95d8f521c6e5516e1a4a003dc4fd1ad3b3fccd0729a22300dbf0857da49e76b5"

### Step 19

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:07.113455035Z
- Evidence: `action-log`, `screen-step-000019-after`, `screen-step-000019-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "95d8f521c6e5516e1a4a003dc4fd1ad3b3fccd0729a22300dbf0857da49e76b5" → "16eb5b2422cafcadc7a973ccb0615fab3a2f3f9a31babe5a014c59a5526a97d0"

### Step 20

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:07.147650008Z
- Evidence: `action-log`, `screen-step-000020-after`, `screen-step-000020-before`
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "16eb5b2422cafcadc7a973ccb0615fab3a2f3f9a31babe5a014c59a5526a97d0" → "06a6ba86a4cb05cce125bc67014140bc994f03d5795c62f9d8998bd5eae1f127"

### Step 21

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-26T09:11:07.175175069Z
- Evidence: `action-log`, `screen-step-000021-after`, `screen-step-000021-before`

### Step 22

- Expectation: Filter candidates to Shortcut candidate
- Action: text "Shortcut candidate"
- Timestamp: 2026-12-26T09:11:07.351718324Z
- Evidence: `action-log`, `screen-step-000022-after`, `screen-step-000022-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":27,\"y\":1,\"visible\":true}"
- State `text`: "06a6ba86a4cb05cce125bc67014140bc994f03d5795c62f9d8998bd5eae1f127" → "6d1d71440617e11c4638a65ba77f71b94c25d9e255b2e85e40da87f2c8113ec9"

### Step 23

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-26T09:11:07.403810596Z
- Evidence: `action-log`, `screen-step-000023-after`, `screen-step-000023-before`
- State `cursor`: "{\"x\":27,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `text`: "6d1d71440617e11c4638a65ba77f71b94c25d9e255b2e85e40da87f2c8113ec9" → "1e7640e3cf05e57455067739538172a124b0f2fa7f1afb21ba5a64f23d4b466f"

### Step 24

- Expectation: The a shortcut adds Shortcut candidate to Depends on
- Action: key `a`
- Timestamp: 2026-12-26T09:11:07.459078522Z
- Evidence: `action-log`, `screen-step-000024-after`, `screen-step-000024-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MARSWE816TE4NMG0N9XZS7R8 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE816TE4NMG0N9XZS7R8 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "1e7640e3cf05e57455067739538172a124b0f2fa7f1afb21ba5a64f23d4b466f" → "7a90a89e81f26d3e5aa9ad47fb8c5afd84e37460f785fb8bae51f61bc4ceb6eb"

### Step 25

- Expectation: Focus moves to the Current dependencies list
- Action: key `Tab`
- Timestamp: 2026-12-26T09:11:07.52167787Z
- Evidence: `action-log`, `screen-step-000025-after`, `screen-step-000025-before`
- State `text`: "7a90a89e81f26d3e5aa9ad47fb8c5afd84e37460f785fb8bae51f61bc4ceb6eb" → "0e702c0cfdbd6d17b32806ebbff8a2547381305ebcae7b0a125235a8ad479ddf"

### Step 26

- Expectation: Highlight moves to Removable dependency
- Action: key `Down`
- Timestamp: 2026-12-26T09:11:07.564909493Z
- Evidence: `action-log`, `screen-step-000026-after`, `screen-step-000026-before`

### Step 27

- Expectation: The r shortcut removes Removable dependency
- Action: key `r`
- Timestamp: 2026-12-26T09:11:07.616388755Z
- Evidence: `action-log`, `screen-step-000027-after`, `screen-step-000027-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE816TE4NMG0N9XZS7R8 [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "0e702c0cfdbd6d17b32806ebbff8a2547381305ebcae7b0a125235a8ad479ddf" → "7dee7357233c94a6b1ec3ceed886de72a39ee42a80094b3e3dec844967bb37c4"

### Step 28

- Expectation: The editor closes back to the main page
- Action: key `Escape`
- Timestamp: 2026-12-26T09:11:07.654231089Z
- Evidence: `action-log`, `screen-step-000028-after`, `screen-step-000028-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `text`: "7dee7357233c94a6b1ec3ceed886de72a39ee42a80094b3e3dec844967bb37c4" → "0321d34e75a6f03c29016f3cbff95315e80e8fb63ec39218049fac76b5292d02"

### Step 29

- Expectation: The dependency editor reopens with relations intact
- Action: key `D`
- Timestamp: 2026-12-26T09:11:07.696396395Z
- Evidence: `action-log`, `screen-step-000029-after`, `screen-step-000029-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `text`: "0321d34e75a6f03c29016f3cbff95315e80e8fb63ec39218049fac76b5292d02" → "5139736b00d0cb651a9d3f911bddd711b7cb0aaf74aa7c3d6461b4b0af196030"

### Step 30

- Expectation: The editor closes again without changes
- Action: key `Escape`
- Timestamp: 2026-12-26T09:11:07.732339696Z
- Evidence: `action-log`, `screen-step-000030-after`, `screen-step-000030-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `text`: "5139736b00d0cb651a9d3f911bddd711b7cb0aaf74aa7c3d6461b4b0af196030" → "0321d34e75a6f03c29016f3cbff95315e80e8fb63ec39218049fac76b5292d02"

### Step 31

- Expectation: d jumps along the dependency list
- Action: key `d`
- Timestamp: 2026-12-26T09:11:07.79348542Z
- Evidence: `action-log`, `screen-step-000031-after`, `screen-step-000031-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARSWE802WFPDEAATQ8TRM0W [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARSWE876Y8DDWVFE9KE6C13\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARSWE876Y8DDWVFE9KE6C13\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MARSWE802WFPDEAATQ8TRM0W" → "BUG-01MARSWE876Y8DDWVFE9KE6C13"
- State `text`: "0321d34e75a6f03c29016f3cbff95315e80e8fb63ec39218049fac76b5292d02" → "02cc17417af536dc9d62f4dee31ac033c2517cbd29c10322ff8c395053b80b11"

### Step 32

- Expectation: d jumps along the dependency list
- Action: key `d`
- Timestamp: 2026-12-26T09:11:07.864423608Z
- Evidence: `action-log`, `screen-step-000032-after`, `screen-step-000032-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARSWE802WFPDEAATQ8TRM0W [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MARSWE876Y8DDWVFE9KE6C13\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MARSWE876Y8DDWVFE9KE6C13\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARSWE802WFPDEAATQ8TRM0W [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE81ZG71WDKVCH5B3V32\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE81ZG71WDKVCH5B3V32\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "BUG-01MARSWE876Y8DDWVFE9KE6C13" → "TSK-01MARSWE81ZG71WDKVCH5B3V32"
- State `text`: "02cc17417af536dc9d62f4dee31ac033c2517cbd29c10322ff8c395053b80b11" → "47aac6e7638309e89beddcb1841abe57e4ef77db1a3feb71eb599bcb11b28d76"

### Step 33

- Expectation: b returns to Work task
- Action: key `b`
- Timestamp: 2026-12-26T09:11:07.933419063Z
- Evidence: `action-log`, `screen-step-000033-after`, `screen-step-000033-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MARSWE802WFPDEAATQ8TRM0W [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE81ZG71WDKVCH5B3V32\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE81ZG71WDKVCH5B3V32\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MARSWE876Y8DDWVFE9KE6C13 [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MARSWE81ZG71WDKVCH5B3V32 [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MARSWE83E8GKFVWV442GE4D1 [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MARSWE802WFPDEAATQ8TRM0W\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MARSWE802WFPDEAATQ8TRM0W\",\"text\":\"tasking\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Removable dependency[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MARSWE81ZG71WDKVCH5B3V32" → "TSK-01MARSWE802WFPDEAATQ8TRM0W"
- State `text`: "47aac6e7638309e89beddcb1841abe57e4ef77db1a3feb71eb599bcb11b28d76" → "0321d34e75a6f03c29016f3cbff95315e80e8fb63ec39218049fac76b5292d02"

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
- `service-events` (events): `events.jsonl`
