# UX report RPT-01MB4E46D5R9MGMNS794B9JA4M

- Scenario: `dependencies-edit` (version 1)
- Persona: `newcomer`
- Fixture version: 1
- Rules version: 1
- Locale: en-US
- Started: 2026-12-30T21:36:30.632483845Z
- Finished: 2026-12-30T21:36:31.531004565Z
- Goal achieved: true
- End reason: finished

## Summary

Fresh interactive dependencies-edit run on deterministic UX config base (default theme, nerdfont=never)

## Success criteria

- `blocked_jump`: achieved=true; actual: [::b][#00ffff]Work task[-][::-]

[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M
[#808080]Kind:[-] [#ffffff]task[-]
[#808080]Priority:[-] 20
[#808080]State:[-] [#ffff00]blocked[-]

; evidence: `screen-final`
- `blocked_state_visible`: achieved=true; actual: [::b][#00ffff]Work task[-][::-]

[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M
[#808080]Kind:[-] [#ffffff]task[-]
[#808080]Priority:[-] 20
[#808080]State:[-] [#ffff00]blocked[-]

; evidence: `screen-final`
- `close_preserves_relations`: achieved=true; actual: [::b][#ffff00]Depends on[-][::-]
- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]
- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]
- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]
- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]

[::b][#ffff00]Blocks[-][::-]
; evidence: `screen-final`
- `dependency_jump`: achieved=true; actual: [::b][#00ffff]Existing dependency[-][::-]

[#808080]ID:[-] TSK-01MB4E46CX85YQ7MVEN5R7XBBM
[#808080]Kind:[-] [#ffffff]task[-]
[#808080]Priority:[-] 20
[#808080]State:[-] [#ffff00]open[-]

; evidence: `screen-step-000050-after`
- `editor_opens`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `enter_candidate_added`: achieved=true; actual: [::b][#ffff00]Depends on[-][::-]
- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]
- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]
- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]
- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]

[::b][#ffff00]Blocks[-][::-]
; evidence: `screen-final`
- `enter_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `entity_count_preserved`: achieved=true; actual: main; evidence: `screen-final`
- `existing_dependency_preserved`: achieved=true; actual: [::b][#ffff00]Depends on[-][::-]
- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]
- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]
- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]
- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]

[::b][#ffff00]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_added`: achieved=true; actual: [::b][#ffff00]Depends on[-][::-]
- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]
- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]
- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]
- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]

[::b][#ffff00]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`

## Steps

### Step 1

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-30T21:36:30.646942606Z
- Evidence: `action-log`, `screen-step-000001-after`, `screen-step-000001-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Dependencies epic[-][::-]\\n\\n[#808080]ID:[-] EPI-01MB4E46CWJSG7WVFD2RHNTAHV\\n[#808080]Kind:[-] [#00ffff]epic[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E46CWJSG7WVFD2RHNTAHV\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Dependencies story[-][::-]\\n\\n[#808080]ID:[-] STO-01MB4E46CWJSG7WVFD2TPMFWK8\\n[#808080]Kind:[-] [#ffffff]story[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MB4E46CWJSG7WVFD2TPMFWK8\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "EPI-01MB4E46CWJSG7WVFD2RHNTAHV" → "STO-01MB4E46CWJSG7WVFD2TPMFWK8"
- State `text`: "fab7e8bc37ec164ce2f264afeb3d533a339c3d26cf7ea7beb41b2e3d8cd08738" → "646c6e9a886bddec61b1bb09e3e88b3bea97e87064323c5aa4abca7a9ff43718"

### Step 2

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-30T21:36:30.667231672Z
- Evidence: `action-log`, `screen-step-000002-after`, `screen-step-000002-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Dependencies story[-][::-]\\n\\n[#808080]ID:[-] STO-01MB4E46CWJSG7WVFD2TPMFWK8\\n[#808080]Kind:[-] [#ffffff]story[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MB4E46CWJSG7WVFD2TPMFWK8\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "STO-01MB4E46CWJSG7WVFD2TPMFWK8" → "TSK-01MB4E46CWJSG7WVFD2VYBNR6M"
- State `text`: "646c6e9a886bddec61b1bb09e3e88b3bea97e87064323c5aa4abca7a9ff43718" → "444d5afb941ad515c39ad4302d96a6ac156ee94df224960e59c98c51beeb56d4"

### Step 3

- Expectation: Dependency editor opens for Work task
- Action: key `D`
- Timestamp: 2026-12-30T21:36:30.694731168Z
- Evidence: `action-log`, `screen-step-000003-after`, `screen-step-000003-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\\ntask Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":7,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `status.text`: " q quit · v diagnostics · o documents · Insert create · Delete delete · D dependencies · Enter edit · m  … ? all keys " → " Tab switch focus · Enter select · Esc close "
- State `text`: "444d5afb941ad515c39ad4302d96a6ac156ee94df224960e59c98c51beeb56d4" → "782cb16259f25cf2fc6a77f2c060beeef18fd763990291dd4c473eb5b7adfa9f"

### Step 4

- Expectation: Filter candidates to Enter candidate
- Action: text "Enter candidate"
- Timestamp: 2026-12-30T21:36:30.757468501Z
- Evidence: `action-log`, `screen-step-000004-after`, `screen-step-000004-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\\ntask Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"task Enter candidate\",\"text\":\"task Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":7,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "782cb16259f25cf2fc6a77f2c060beeef18fd763990291dd4c473eb5b7adfa9f" → "b4819f8b872e3753542d0230b8e4c64d99bc6b58bb52812ed7bb3c98f0047186"

### Step 5

- Expectation: Enter adds Enter candidate to Depends on
- Action: key `Enter`
- Timestamp: 2026-12-30T21:36:30.770943944Z
- Evidence: `action-log`, `screen-step-000005-after`, `screen-step-000005-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"task Enter candidate\",\"text\":\"task Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "b4819f8b872e3753542d0230b8e4c64d99bc6b58bb52812ed7bb3c98f0047186" → "1159c0b23a04a0721781d9b592c3af8615d8a452012f866313b1cfea69b28271"

### Step 6

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.783004962Z
- Evidence: `action-log`, `screen-step-000006-after`, `screen-step-000006-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "1159c0b23a04a0721781d9b592c3af8615d8a452012f866313b1cfea69b28271" → "7d1829f3a7dc29ad3c55702bc90ed3df38aea71b0a9c4745c955a8de632f9ecb"

### Step 7

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.794453768Z
- Evidence: `action-log`, `screen-step-000007-after`, `screen-step-000007-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "7d1829f3a7dc29ad3c55702bc90ed3df38aea71b0a9c4745c955a8de632f9ecb" → "e1f2b0c92b6b56459d635eed747adfe75cae126de15f06291b360c9239610b3f"

### Step 8

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.806069378Z
- Evidence: `action-log`, `screen-step-000008-after`, `screen-step-000008-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "e1f2b0c92b6b56459d635eed747adfe75cae126de15f06291b360c9239610b3f" → "8552dd0f4e240ae1e8c5149f6894d3885a0ecbfdea871629177b44bfd5e62ff2"

### Step 9

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.817959893Z
- Evidence: `action-log`, `screen-step-000009-after`, `screen-step-000009-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "8552dd0f4e240ae1e8c5149f6894d3885a0ecbfdea871629177b44bfd5e62ff2" → "e5a17711b2d9c4548693efcb9aeb6698fdaa73f6099ae5b25de25cb8088cbe99"

### Step 10

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.829587703Z
- Evidence: `action-log`, `screen-step-000010-after`, `screen-step-000010-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"
- State `text`: "e5a17711b2d9c4548693efcb9aeb6698fdaa73f6099ae5b25de25cb8088cbe99" → "02deb5b7c5e78dcf2dbe5d8e2aa5eea3f23a944012c1ab8257f4c90351ada1f4"

### Step 11

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.841395016Z
- Evidence: `action-log`, `screen-step-000011-after`, `screen-step-000011-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "02deb5b7c5e78dcf2dbe5d8e2aa5eea3f23a944012c1ab8257f4c90351ada1f4" → "23be1ca72196159fbc85d2cc4c74b397e251eb23951dd8d9edb779b750fe2d97"

### Step 12

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.871823765Z
- Evidence: `action-log`, `screen-step-000012-after`, `screen-step-000012-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "23be1ca72196159fbc85d2cc4c74b397e251eb23951dd8d9edb779b750fe2d97" → "b0d3da3a00f15890f7e79a645bae2baca67a6a3acd6f2b8eb6b00faf60b52ad3"

### Step 13

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.889226279Z
- Evidence: `action-log`, `screen-step-000013-after`, `screen-step-000013-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"
- State `text`: "b0d3da3a00f15890f7e79a645bae2baca67a6a3acd6f2b8eb6b00faf60b52ad3" → "d8f5e441140a3d00905154c678f14e4be0c3219eae0e9826edeec1a08f51d6d4"

### Step 14

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.900809788Z
- Evidence: `action-log`, `screen-step-000014-after`, `screen-step-000014-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "d8f5e441140a3d00905154c678f14e4be0c3219eae0e9826edeec1a08f51d6d4" → "bd24dd7676527feb66181f5a8d25564f5e1e5e629099223d19aab52a989abff1"

### Step 15

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.913322614Z
- Evidence: `action-log`, `screen-step-000015-after`, `screen-step-000015-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"

### Step 16

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.924966324Z
- Evidence: `action-log`, `screen-step-000016-after`, `screen-step-000016-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "bd24dd7676527feb66181f5a8d25564f5e1e5e629099223d19aab52a989abff1" → "7a5d4d190cb61c2c1dc82ca010a520398a2647cdc0fcfee3a9843cc87b995962"

### Step 17

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.936579034Z
- Evidence: `action-log`, `screen-step-000017-after`, `screen-step-000017-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "7a5d4d190cb61c2c1dc82ca010a520398a2647cdc0fcfee3a9843cc87b995962" → "4a94ed18f5ddb934d26aa49a541d90d692ab1313920ff556daf5fbaaa60fcc95"

### Step 18

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.948197444Z
- Evidence: `action-log`, `screen-step-000018-after`, `screen-step-000018-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "4a94ed18f5ddb934d26aa49a541d90d692ab1313920ff556daf5fbaaa60fcc95" → "88dc6cfb7cf0a191800f53cb9237acce67a48b79cb32b95f640e3935c486ce36"

### Step 19

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.960394464Z
- Evidence: `action-log`, `screen-step-000019-after`, `screen-step-000019-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":8,\"y\":1,\"visible\":true}"
- State `text`: "88dc6cfb7cf0a191800f53cb9237acce67a48b79cb32b95f640e3935c486ce36" → "934913801d1d725ea504bc659951fe82d76d8412fe4a051d5942abd5cec91f19"

### Step 20

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:30.97568284Z
- Evidence: `action-log`, `screen-step-000020-after`, `screen-step-000020-before`
- State `cursor`: "{\"x\":8,\"y\":1,\"visible\":true}" → "{\"x\":7,\"y\":1,\"visible\":true}"
- State `text`: "934913801d1d725ea504bc659951fe82d76d8412fe4a051d5942abd5cec91f19" → "37e1efc77d7f4dd45675ee59d7a33c0b9f904bf1cdfeb5eb83969d00a3af7566"

### Step 21

- Expectation: Filter candidates to Shortcut candidate
- Action: text "Shortcut candidate"
- Timestamp: 2026-12-30T21:36:31.020739853Z
- Evidence: `action-log`, `screen-step-000021-after`, `screen-step-000021-before`
- State `cursor`: "{\"x\":7,\"y\":1,\"visible\":true}" → "{\"x\":25,\"y\":1,\"visible\":true}"
- State `text`: "37e1efc77d7f4dd45675ee59d7a33c0b9f904bf1cdfeb5eb83969d00a3af7566" → "4474787a50e505780723cb8672b47ed9734307fabf92ad283c858b26ed81a7f3"

### Step 22

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-30T21:36:31.045030192Z
- Evidence: `action-log`, `screen-step-000022-after`, `screen-step-000022-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":25,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "dependencies.candidates"
- State `status.text`: " Tab switch focus · Enter select · Esc close " → " Tab switch focus · Backtab switch focus · Enter select · a add · Esc close "
- State `text`: "4474787a50e505780723cb8672b47ed9734307fabf92ad283c858b26ed81a7f3" → "fdf46b4f11958f3e52d43a177345a731baf22676c78b49d762fa55e78a6a94df"

### Step 23

- Expectation: The a shortcut adds Shortcut candidate to Depends on
- Action: key `a`
- Timestamp: 2026-12-30T21:36:31.062290903Z
- Evidence: `action-log`, `screen-step-000023-after`, `screen-step-000023-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `status.text`: " Tab switch focus · Backtab switch focus · Enter select · a add · Esc close " → " Tab switch focus · Backtab switch focus · Enter select · Esc close "
- State `text`: "fdf46b4f11958f3e52d43a177345a731baf22676c78b49d762fa55e78a6a94df" → "5c5563827f1c82b887d1b561b7b220c99c5dfe712088dcecbddb4f017e2da1eb"

### Step 24

- Expectation: Focus moves back to the fuzzy input
- Action: key `Backtab`
- Timestamp: 2026-12-30T21:36:31.075540743Z
- Evidence: `action-log`, `screen-step-000024-after`, `screen-step-000024-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":25,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "dependencies.candidates" → ""
- State `status.text`: " Tab switch focus · Backtab switch focus · Enter select · Esc close " → " Tab switch focus · Enter select · Esc close "
- State `text`: "5c5563827f1c82b887d1b561b7b220c99c5dfe712088dcecbddb4f017e2da1eb" → "9fcbe4f0648beb9565b80d469af9a6e806cf975dc2a2ca43081a5c547d8be7e6"

### Step 25

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.089401393Z
- Evidence: `action-log`, `screen-step-000025-after`, `screen-step-000025-before`
- State `cursor`: "{\"x\":25,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "9fcbe4f0648beb9565b80d469af9a6e806cf975dc2a2ca43081a5c547d8be7e6" → "6bdb464d3880ab329eafb40760de7ae6553b63dee3d35e4dd76944bd24625959"

### Step 26

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.102064221Z
- Evidence: `action-log`, `screen-step-000026-after`, `screen-step-000026-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "6bdb464d3880ab329eafb40760de7ae6553b63dee3d35e4dd76944bd24625959" → "89e7114affc50af795958053cfccaa79908190a49392cdfe702b177a6d519ba5"

### Step 27

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.114023837Z
- Evidence: `action-log`, `screen-step-000027-after`, `screen-step-000027-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "89e7114affc50af795958053cfccaa79908190a49392cdfe702b177a6d519ba5" → "cfc4d729ff6c90e74787543f51b1f335c1930791785b1ed0e51d573a024d2782"

### Step 28

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.127062973Z
- Evidence: `action-log`, `screen-step-000028-after`, `screen-step-000028-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "cfc4d729ff6c90e74787543f51b1f335c1930791785b1ed0e51d573a024d2782" → "f30b0375b2b6485a3ea03f8816f59bdbf1d9951f7e37557e1143129b315edac9"

### Step 29

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.139243993Z
- Evidence: `action-log`, `screen-step-000029-after`, `screen-step-000029-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "f30b0375b2b6485a3ea03f8816f59bdbf1d9951f7e37557e1143129b315edac9" → "3c7fed394c0e1ad648b02ed51c2e40942003446cd2a76079992c423abac1127b"

### Step 30

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.157093615Z
- Evidence: `action-log`, `screen-step-000030-after`, `screen-step-000030-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "3c7fed394c0e1ad648b02ed51c2e40942003446cd2a76079992c423abac1127b" → "cc43b269ce28dfa441d5891675ce821b65f58d0ba70b7ae6165837d87702cd6d"

### Step 31

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.174210924Z
- Evidence: `action-log`, `screen-step-000031-after`, `screen-step-000031-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "cc43b269ce28dfa441d5891675ce821b65f58d0ba70b7ae6165837d87702cd6d" → "2ec5b2af28511960a07ae14664af346a132cd922764ef50ccec8d59ae8ceea95"

### Step 32

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.191006427Z
- Evidence: `action-log`, `screen-step-000032-after`, `screen-step-000032-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"
- State `text`: "2ec5b2af28511960a07ae14664af346a132cd922764ef50ccec8d59ae8ceea95" → "1e8deeb35ee28ba3d44d0a722dc74b02473c2d2f4cab3fbe7cd23c41a0b00f59"

### Step 33

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.204054763Z
- Evidence: `action-log`, `screen-step-000033-after`, `screen-step-000033-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "1e8deeb35ee28ba3d44d0a722dc74b02473c2d2f4cab3fbe7cd23c41a0b00f59" → "37f54b5db19f559371c1fc6e9046c581fc292d8b38a4808eef8149299d010a0e"

### Step 34

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.219656644Z
- Evidence: `action-log`, `screen-step-000034-after`, `screen-step-000034-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"

### Step 35

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.232389974Z
- Evidence: `action-log`, `screen-step-000035-after`, `screen-step-000035-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"
- State `text`: "37f54b5db19f559371c1fc6e9046c581fc292d8b38a4808eef8149299d010a0e" → "35490d2d350a3a49036a80a6aca99183a08cd4c3817469b448de9cf738a861ad"

### Step 36

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.243771379Z
- Evidence: `action-log`, `screen-step-000036-after`, `screen-step-000036-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "35490d2d350a3a49036a80a6aca99183a08cd4c3817469b448de9cf738a861ad" → "f984228a7c9a0bd7ee65f26795efb4adb0729d42a94f626f9b6ff07ac7a3a53f"

### Step 37

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.256380407Z
- Evidence: `action-log`, `screen-step-000037-after`, `screen-step-000037-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"
- State `text`: "f984228a7c9a0bd7ee65f26795efb4adb0729d42a94f626f9b6ff07ac7a3a53f" → "a8c4d3036e2c9e784c586b7bcbc4c6742e3ebf4dbaffa1d5f63b1646c4ee9b9d"

### Step 38

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.26871983Z
- Evidence: `action-log`, `screen-step-000038-after`, `screen-step-000038-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "a8c4d3036e2c9e784c586b7bcbc4c6742e3ebf4dbaffa1d5f63b1646c4ee9b9d" → "c3ca501515eb40d52add6609e4e096b3de660d665b39ff4c328b5284a1d28952"

### Step 39

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.281086153Z
- Evidence: `action-log`, `screen-step-000039-after`, `screen-step-000039-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "c3ca501515eb40d52add6609e4e096b3de660d665b39ff4c328b5284a1d28952" → "7a20539f17cbfcf3fa6a74192a1418000b8728ede5d256c2b27700a1803c0a9b"

### Step 40

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.293628479Z
- Evidence: `action-log`, `screen-step-000040-after`, `screen-step-000040-before`
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "7a20539f17cbfcf3fa6a74192a1418000b8728ede5d256c2b27700a1803c0a9b" → "b67e65ddb81ba5ef699eafe6d34fa3ff2c9727bd4f7899a9726876bd9836d352"

### Step 41

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.306066604Z
- Evidence: `action-log`, `screen-step-000041-after`, `screen-step-000041-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":8,\"y\":1,\"visible\":true}"
- State `text`: "b67e65ddb81ba5ef699eafe6d34fa3ff2c9727bd4f7899a9726876bd9836d352" → "640a70bf668479a2781212ad0b4e262c9c123cbe65abd73a1ef3993b09a56716"

### Step 42

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T21:36:31.326945081Z
- Evidence: `action-log`, `screen-step-000042-after`, `screen-step-000042-before`
- State `cursor`: "{\"x\":8,\"y\":1,\"visible\":true}" → "{\"x\":7,\"y\":1,\"visible\":true}"
- State `text`: "640a70bf668479a2781212ad0b4e262c9c123cbe65abd73a1ef3993b09a56716" → "a382f1545bb69854d02a48c9fcea673d0d62e7a79e1cad2b07a7d8f42992773f"

### Step 43

- Expectation: Filter candidates to Removable dependency
- Action: text "Removable dependency"
- Timestamp: 2026-12-30T21:36:31.37564836Z
- Evidence: `action-log`, `screen-step-000043-after`, `screen-step-000043-before`
- State `cursor`: "{\"x\":7,\"y\":1,\"visible\":true}" → "{\"x\":27,\"y\":1,\"visible\":true}"
- State `text`: "a382f1545bb69854d02a48c9fcea673d0d62e7a79e1cad2b07a7d8f42992773f" → "05cfc15739b51797fbfa250ce5e41e12cfd5ab6fb7f1c52767e35ba1e2c6e958"

### Step 44

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-30T21:36:31.38781738Z
- Evidence: `action-log`, `screen-step-000044-after`, `screen-step-000044-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":27,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "dependencies.candidates"
- State `status.text`: " Tab switch focus · Enter select · Esc close " → " Tab switch focus · Backtab switch focus · Enter select · Esc close "
- State `text`: "05cfc15739b51797fbfa250ce5e41e12cfd5ab6fb7f1c52767e35ba1e2c6e958" → "8e0c8bd611a1d593723dabf7b8d08044094d984616c82b08378129a63067e131"

### Step 45

- Expectation: The r shortcut removes the highlighted Removable dependency
- Action: key `r`
- Timestamp: 2026-12-30T21:36:31.400672012Z
- Evidence: `action-log`, `screen-step-000045-after`, `screen-step-000045-before`

### Step 46

- Expectation: The editor closes back to the main page
- Action: key `Escape`
- Timestamp: 2026-12-30T21:36:31.416177092Z
- Evidence: `action-log`, `screen-step-000046-after`, `screen-step-000046-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `focus_control_id`: "dependencies.candidates" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `status.text`: " Tab switch focus · Backtab switch focus · Enter select · Esc close " → " q quit · v diagnostics · o documents · Insert create · Delete delete · D dependencies · Enter edit · m  … ? all keys "
- State `text`: "8e0c8bd611a1d593723dabf7b8d08044094d984616c82b08378129a63067e131" → "1343da57355516f892d0ec77aea6e34c14a78ce2cf70cc9ec94bde4a2d06144d"

### Step 47

- Expectation: The dependency editor reopens with relations intact
- Action: key `D`
- Timestamp: 2026-12-30T21:36:31.429989341Z
- Evidence: `action-log`, `screen-step-000047-after`, `screen-step-000047-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":7,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `status.text`: " q quit · v diagnostics · o documents · Insert create · Delete delete · D dependencies · Enter edit · m  … ? all keys " → " Tab switch focus · Enter select · Esc close "
- State `text`: "1343da57355516f892d0ec77aea6e34c14a78ce2cf70cc9ec94bde4a2d06144d" → "a382f1545bb69854d02a48c9fcea673d0d62e7a79e1cad2b07a7d8f42992773f"

### Step 48

- Expectation: The editor closes again without changes
- Action: key `Escape`
- Timestamp: 2026-12-30T21:36:31.445017212Z
- Evidence: `action-log`, `screen-step-000048-after`, `screen-step-000048-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `cursor`: "{\"x\":7,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `status.text`: " Tab switch focus · Enter select · Esc close " → " q quit · v diagnostics · o documents · Insert create · Delete delete · D dependencies · Enter edit · m  … ? all keys "
- State `text`: "a382f1545bb69854d02a48c9fcea673d0d62e7a79e1cad2b07a7d8f42992773f" → "1343da57355516f892d0ec77aea6e34c14a78ce2cf70cc9ec94bde4a2d06144d"

### Step 49

- Expectation: d dependency jump 1 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-30T21:36:31.461993819Z
- Evidence: `action-log`, `screen-step-000049-after`, `screen-step-000049-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4E46CWJSG7WVFD2VYBNR6M [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Shortcut candidate[-][::-]\\n\\n[#808080]ID:[-] BUG-01MB4E46CZV5KYVQXXM6DG0B9N\\n[#808080]Kind:[-] [#ff0000]bug[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#00ffff]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MB4E46CZV5KYVQXXM6DG0B9N\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB4E46CWJSG7WVFD2VYBNR6M" → "BUG-01MB4E46CZV5KYVQXXM6DG0B9N"
- State `text`: "1343da57355516f892d0ec77aea6e34c14a78ce2cf70cc9ec94bde4a2d06144d" → "b7b16c02cb598950023483897f66d0ebb290f4f59a33ac64033b2d59fe498f6c"

### Step 50

- Expectation: d dependency jump 2 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-30T21:36:31.477404297Z
- Evidence: `action-log`, `screen-step-000050-after`, `screen-step-000050-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4E46CWJSG7WVFD2VYBNR6M [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Shortcut candidate[-][::-]\\n\\n[#808080]ID:[-] BUG-01MB4E46CZV5KYVQXXM6DG0B9N\\n[#808080]Kind:[-] [#ff0000]bug[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#00ffff]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MB4E46CZV5KYVQXXM6DG0B9N\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4E46CWJSG7WVFD2VYBNR6M [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Existing dependency[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CX85YQ7MVEN5R7XBBM\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CX85YQ7MVEN5R7XBBM\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "BUG-01MB4E46CZV5KYVQXXM6DG0B9N" → "TSK-01MB4E46CX85YQ7MVEN5R7XBBM"
- State `text`: "b7b16c02cb598950023483897f66d0ebb290f4f59a33ac64033b2d59fe498f6c" → "8eb9033c2a4a242873073923e78342e13e4d1bff40bcc5a4c78ecf3fb3183a7b"

### Step 51

- Expectation: d dependency jump 3 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-30T21:36:31.49474891Z
- Evidence: `action-log`, `screen-step-000051-after`, `screen-step-000051-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4E46CWJSG7WVFD2VYBNR6M [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Existing dependency[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CX85YQ7MVEN5R7XBBM\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CX85YQ7MVEN5R7XBBM\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4E46CWJSG7WVFD2VYBNR6M [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Removable dependency[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CY8P1C52YTGZTCANJX\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#00ffff]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CY8P1C52YTGZTCANJX\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB4E46CX85YQ7MVEN5R7XBBM" → "TSK-01MB4E46CY8P1C52YTGZTCANJX"
- State `text`: "8eb9033c2a4a242873073923e78342e13e4d1bff40bcc5a4c78ecf3fb3183a7b" → "27190be1c3fd9ab632f565286f6b726a7d8804797d4da6702b228081a59d81d2"

### Step 52

- Expectation: b returns to the blocking Work task
- Action: key `b`
- Timestamp: 2026-12-30T21:36:31.522097704Z
- Evidence: `action-log`, `screen-step-000052-after`, `screen-step-000052-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4E46CWJSG7WVFD2VYBNR6M [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Removable dependency[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CY8P1C52YTGZTCANJX\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#00ffff]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CY8P1C52YTGZTCANJX\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4E46CZV5KYVQXXM6DG0B9N [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CX85YQ7MVEN5R7XBBM [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4E46CY8P1C52YTGZTCANJX [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4E46CY8P1C52YTH2PRJA71 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4E46CWJSG7WVFD2VYBNR6M\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4E46CWJSG7WVFD2VYBNR6M\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB4E46CY8P1C52YTGZTCANJX" → "TSK-01MB4E46CWJSG7WVFD2VYBNR6M"
- State `text`: "27190be1c3fd9ab632f565286f6b726a7d8804797d4da6702b228081a59d81d2" → "1343da57355516f892d0ec77aea6e34c14a78ce2cf70cc9ec94bde4a2d06144d"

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
