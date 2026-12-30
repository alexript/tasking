# UX report RPT-01MB4MR380MRH2STTS5RV7QVTC

- Scenario: `dependencies-edit` (version 1)
- Persona: `newcomer`
- Fixture version: 1
- Rules version: 1
- Locale: en-US
- Started: 2026-12-30T23:32:14.222271079Z
- Finished: 2026-12-30T23:32:18.012113017Z
- Goal achieved: true
- End reason: finished

## Summary

Fresh interactive dependencies-edit run on isolated epic group store

## Success criteria

- `blocked_jump`: achieved=true; actual: [::b][#00ffff]Work task[-][::-]

[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG
[#808080]Kind:[-] [#ffffff]task[-]
[#808080]Priority:[-] 20
[#808080]State:[-] [#ffff00]blocked[-]

; evidence: `screen-final`
- `blocked_state_visible`: achieved=true; actual: [::b][#00ffff]Work task[-][::-]

[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG
[#808080]Kind:[-] [#ffffff]task[-]
[#808080]Priority:[-] 20
[#808080]State:[-] [#ffff00]blocked[-]

; evidence: `screen-final`
- `close_preserves_relations`: achieved=true; actual: [::b][#ffff00]Depends on[-][::-]
- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]
- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]
- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]
- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]

[::b][#ffff00]Blocks[-][::-]
; evidence: `screen-final`
- `dependency_jump`: achieved=true; actual: [::b][#00ffff]Existing dependency[-][::-]

[#808080]ID:[-] TSK-01MB4MR37102EZGH56GN1WGWHK
[#808080]Kind:[-] [#ffffff]task[-]
[#808080]Priority:[-] 20
[#808080]State:[-] [#ffff00]open[-]

; evidence: `screen-step-000050-after`
- `editor_opens`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `enter_candidate_added`: achieved=true; actual: [::b][#ffff00]Depends on[-][::-]
- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]
- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]
- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]
- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]

[::b][#ffff00]Blocks[-][::-]
; evidence: `screen-final`
- `enter_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `entity_count_preserved`: achieved=true; actual: main; evidence: `screen-final`
- `existing_dependency_preserved`: achieved=true; actual: [::b][#ffff00]Depends on[-][::-]
- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]
- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]
- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]
- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]

[::b][#ffff00]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_added`: achieved=true; actual: [::b][#ffff00]Depends on[-][::-]
- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]
- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]
- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]
- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]

[::b][#ffff00]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`

## Steps

### Step 1

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-30T23:32:14.276985647Z
- Evidence: `action-log`, `screen-step-000001-after`, `screen-step-000001-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Dependencies epic[-][::-]\\n\\n[#808080]ID:[-] EPI-01MB4MR370EBSSGKBV3D515QE2\\n[#808080]Kind:[-] [#00ffff]epic[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4MR370EBSSGKBV3D515QE2\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Dependencies story[-][::-]\\n\\n[#808080]ID:[-] STO-01MB4MR370EBSSGKBV3E6X6Z3Z\\n[#808080]Kind:[-] [#ffffff]story[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MB4MR370EBSSGKBV3E6X6Z3Z\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "EPI-01MB4MR370EBSSGKBV3D515QE2" → "STO-01MB4MR370EBSSGKBV3E6X6Z3Z"
- State `text`: "c212a8f62ac470f043077bf77bb57c16ffc5e9d056783850c13ab4cca4c4db94" → "a19f64bc6f3dea9dd418d44ab7f39c69cf2c4bbe94ab6fa8cc1a53f87f501a9a"

### Step 2

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-30T23:32:14.35067645Z
- Evidence: `action-log`, `screen-step-000002-after`, `screen-step-000002-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Dependencies story[-][::-]\\n\\n[#808080]ID:[-] STO-01MB4MR370EBSSGKBV3E6X6Z3Z\\n[#808080]Kind:[-] [#ffffff]story[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MB4MR370EBSSGKBV3E6X6Z3Z\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "STO-01MB4MR370EBSSGKBV3E6X6Z3Z" → "TSK-01MB4MR37102EZGH56GJ21DPCG"
- State `text`: "a19f64bc6f3dea9dd418d44ab7f39c69cf2c4bbe94ab6fa8cc1a53f87f501a9a" → "1e0b9288ce5a0d0148ba26b630acb2c2556381cb46d3e4d9823091b98f4473d2"

### Step 3

- Expectation: Dependency editor opens for Work task
- Action: key `D`
- Timestamp: 2026-12-30T23:32:14.412177438Z
- Evidence: `action-log`, `screen-step-000003-after`, `screen-step-000003-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\\ntask Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":7,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `status.text`: " q quit · v diagnostics · o documents · Insert create · Delete delete · D dependencies · Enter edit · m  … ? all keys " → " Tab switch focus · Enter select · Esc close "
- State `text`: "1e0b9288ce5a0d0148ba26b630acb2c2556381cb46d3e4d9823091b98f4473d2" → "b2e2317fb85ce01a6be7006b245232d2cf302f7f9d4be68fb9027a46d6866c23"

### Step 4

- Expectation: Filter candidates to Enter candidate
- Action: text "Enter candidate"
- Timestamp: 2026-12-30T23:32:14.599014043Z
- Evidence: `action-log`, `screen-step-000004-after`, `screen-step-000004-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\\ntask Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"task Enter candidate\",\"text\":\"task Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":7,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "b2e2317fb85ce01a6be7006b245232d2cf302f7f9d4be68fb9027a46d6866c23" → "48d1c51328bff48337f7b71ff03bf1b0cf8ca5249b7ea3f0dbe259f853e2f78a"

### Step 5

- Expectation: Enter adds Enter candidate to Depends on
- Action: key `Enter`
- Timestamp: 2026-12-30T23:32:14.688831632Z
- Evidence: `action-log`, `screen-step-000005-after`, `screen-step-000005-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"task Enter candidate\",\"text\":\"task Enter candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "48d1c51328bff48337f7b71ff03bf1b0cf8ca5249b7ea3f0dbe259f853e2f78a" → "e3868d8b0b6e1106488c204142cdaf34aeb38e666da6aab6ca801d889200fc72"

### Step 6

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:14.739954636Z
- Evidence: `action-log`, `screen-step-000006-after`, `screen-step-000006-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "e3868d8b0b6e1106488c204142cdaf34aeb38e666da6aab6ca801d889200fc72" → "59d6d368e98a7fe18a9790fe5bb7f94e7abbefd0a43fe0d3b9a3e6ba858498de"

### Step 7

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:14.808279244Z
- Evidence: `action-log`, `screen-step-000007-after`, `screen-step-000007-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "59d6d368e98a7fe18a9790fe5bb7f94e7abbefd0a43fe0d3b9a3e6ba858498de" → "434eafa9c4fdbf8609cb2466f78d66249712d30adc08aeeaa20e42f2965692fd"

### Step 8

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:14.886697732Z
- Evidence: `action-log`, `screen-step-000008-after`, `screen-step-000008-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "434eafa9c4fdbf8609cb2466f78d66249712d30adc08aeeaa20e42f2965692fd" → "f2915c29f07b5cc267c288dd63f616b92c64f23e14ba1de5e912d5da6525920a"

### Step 9

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:14.949317839Z
- Evidence: `action-log`, `screen-step-000009-after`, `screen-step-000009-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "f2915c29f07b5cc267c288dd63f616b92c64f23e14ba1de5e912d5da6525920a" → "a04623a5c5db36ec63b0835541357d60a9b82386e66cf6024100d0781f47d248"

### Step 10

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.014450491Z
- Evidence: `action-log`, `screen-step-000010-after`, `screen-step-000010-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"
- State `text`: "a04623a5c5db36ec63b0835541357d60a9b82386e66cf6024100d0781f47d248" → "eb7d1b88b28b3dfe5243807c2d9f0cd3cf1406ecf15cf1ce2029898f1f97331b"

### Step 11

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.076645291Z
- Evidence: `action-log`, `screen-step-000011-after`, `screen-step-000011-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "eb7d1b88b28b3dfe5243807c2d9f0cd3cf1406ecf15cf1ce2029898f1f97331b" → "00b6fe1ec312e3342d10ac7909a030c2c09b833858de9da5af49b8ba17c69dde"

### Step 12

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.138839692Z
- Evidence: `action-log`, `screen-step-000012-after`, `screen-step-000012-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "00b6fe1ec312e3342d10ac7909a030c2c09b833858de9da5af49b8ba17c69dde" → "657486901700f112bad14dd7a7cdaf25e14d7d860ea80f6f5723fac73641eb33"

### Step 13

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.191856829Z
- Evidence: `action-log`, `screen-step-000013-after`, `screen-step-000013-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"
- State `text`: "657486901700f112bad14dd7a7cdaf25e14d7d860ea80f6f5723fac73641eb33" → "062eadf289d7fd949b0acdf95dd49cd42e56badf035336b8eef65281fac44740"

### Step 14

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.31232316Z
- Evidence: `action-log`, `screen-step-000014-after`, `screen-step-000014-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "062eadf289d7fd949b0acdf95dd49cd42e56badf035336b8eef65281fac44740" → "ddb7398a0714b62b27f79dde68a1540fcf3b15a289f683731631b328b15f8fef"

### Step 15

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.361593432Z
- Evidence: `action-log`, `screen-step-000015-after`, `screen-step-000015-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"

### Step 16

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.42252731Z
- Evidence: `action-log`, `screen-step-000016-after`, `screen-step-000016-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "ddb7398a0714b62b27f79dde68a1540fcf3b15a289f683731631b328b15f8fef" → "9ab3dc095af766c327f261b71bd3486f8f457826d00ebc9b7c9d3aa01893d1ba"

### Step 17

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.466395086Z
- Evidence: `action-log`, `screen-step-000017-after`, `screen-step-000017-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "9ab3dc095af766c327f261b71bd3486f8f457826d00ebc9b7c9d3aa01893d1ba" → "854ab38f4aaf6e8d838b2a613b174031e3e918c92ebecdc255be9c998c5e95fc"

### Step 18

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.556493479Z
- Evidence: `action-log`, `screen-step-000018-after`, `screen-step-000018-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "854ab38f4aaf6e8d838b2a613b174031e3e918c92ebecdc255be9c998c5e95fc" → "1e349fabc9b5a066f571b172cb91edb9c1fa0fbd1eb27d36ff823db79be3075c"

### Step 19

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.59441485Z
- Evidence: `action-log`, `screen-step-000019-after`, `screen-step-000019-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":8,\"y\":1,\"visible\":true}"
- State `text`: "1e349fabc9b5a066f571b172cb91edb9c1fa0fbd1eb27d36ff823db79be3075c" → "b13a33f77f5f2cd0ba7f32e05307d7d8208b0abb183faab621fa546c37e45b4e"

### Step 20

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:15.64585126Z
- Evidence: `action-log`, `screen-step-000020-after`, `screen-step-000020-before`
- State `cursor`: "{\"x\":8,\"y\":1,\"visible\":true}" → "{\"x\":7,\"y\":1,\"visible\":true}"
- State `text`: "b13a33f77f5f2cd0ba7f32e05307d7d8208b0abb183faab621fa546c37e45b4e" → "670cfd02a6648e7613b09a43b7e795f105e7ebca7f04ee8a87e46ef052476462"

### Step 21

- Expectation: Filter candidates to Shortcut candidate
- Action: text "Shortcut candidate"
- Timestamp: 2026-12-30T23:32:15.897383909Z
- Evidence: `action-log`, `screen-step-000021-after`, `screen-step-000021-before`
- State `cursor`: "{\"x\":7,\"y\":1,\"visible\":true}" → "{\"x\":25,\"y\":1,\"visible\":true}"
- State `text`: "670cfd02a6648e7613b09a43b7e795f105e7ebca7f04ee8a87e46ef052476462" → "33ec03cf87f927d4a361713fa07e09293fd6a3ca1d38b490c2084a999b4db8da"

### Step 22

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-30T23:32:15.939772859Z
- Evidence: `action-log`, `screen-step-000022-after`, `screen-step-000022-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":25,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "dependencies.candidates"
- State `status.text`: " Tab switch focus · Enter select · Esc close " → " Tab switch focus · Backtab switch focus · Enter select · a add · Esc close "
- State `text`: "33ec03cf87f927d4a361713fa07e09293fd6a3ca1d38b490c2084a999b4db8da" → "ea817adba5a59ce8abd6eb0a7ea87f91ed7418d499d9dbeaf42a5ffca3d1dd1e"

### Step 23

- Expectation: The a shortcut adds Shortcut candidate to Depends on
- Action: key `a`
- Timestamp: 2026-12-30T23:32:16.017094027Z
- Evidence: `action-log`, `screen-step-000023-after`, `screen-step-000023-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"bug Shortcut candidate\",\"text\":\"bug Shortcut candidate\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Existing dependency\",\"text\":\"Existing dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `status.text`: " Tab switch focus · Backtab switch focus · Enter select · a add · Esc close " → " Tab switch focus · Backtab switch focus · Enter select · Esc close "
- State `text`: "ea817adba5a59ce8abd6eb0a7ea87f91ed7418d499d9dbeaf42a5ffca3d1dd1e" → "6a0fabf8a54de061875830598bd6ee65d2ef8c756de5d2c3592aebff73b8b125"

### Step 24

- Expectation: Focus moves back to the fuzzy input
- Action: key `Backtab`
- Timestamp: 2026-12-30T23:32:16.075759065Z
- Evidence: `action-log`, `screen-step-000024-after`, `screen-step-000024-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":25,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "dependencies.candidates" → ""
- State `status.text`: " Tab switch focus · Backtab switch focus · Enter select · Esc close " → " Tab switch focus · Enter select · Esc close "
- State `text`: "6a0fabf8a54de061875830598bd6ee65d2ef8c756de5d2c3592aebff73b8b125" → "f7f3829ab0065ddc66f8b81a9915da1bcecfdcf4a164ec97472d5af514d61fed"

### Step 25

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.134966712Z
- Evidence: `action-log`, `screen-step-000025-after`, `screen-step-000025-before`
- State `cursor`: "{\"x\":25,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "f7f3829ab0065ddc66f8b81a9915da1bcecfdcf4a164ec97472d5af514d61fed" → "78cb5147098b69fa4cbe6acc132e246966319ae3cf1dc33557a0193093e89451"

### Step 26

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.18575531Z
- Evidence: `action-log`, `screen-step-000026-after`, `screen-step-000026-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "78cb5147098b69fa4cbe6acc132e246966319ae3cf1dc33557a0193093e89451" → "75799db2203af56571f626c93066d2f2f23076b94e15fb29c8becc9ba711f108"

### Step 27

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.238607645Z
- Evidence: `action-log`, `screen-step-000027-after`, `screen-step-000027-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "75799db2203af56571f626c93066d2f2f23076b94e15fb29c8becc9ba711f108" → "384fbbf56d7aa75f91ed14751c07a7e7c57d140e1edc7e4d1ad5baf2286dab27"

### Step 28

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.294074426Z
- Evidence: `action-log`, `screen-step-000028-after`, `screen-step-000028-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "384fbbf56d7aa75f91ed14751c07a7e7c57d140e1edc7e4d1ad5baf2286dab27" → "d14d8c5cff1d8b74d9c17ff60be26a5e2516b1ff55db2193de5d3c301abff37c"

### Step 29

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.356602332Z
- Evidence: `action-log`, `screen-step-000029-after`, `screen-step-000029-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "d14d8c5cff1d8b74d9c17ff60be26a5e2516b1ff55db2193de5d3c301abff37c" → "a43460f3118061fba9624182245574da86a5dbef7d3b02ef76e4461d7eb2e24b"

### Step 30

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.407773238Z
- Evidence: `action-log`, `screen-step-000030-after`, `screen-step-000030-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "a43460f3118061fba9624182245574da86a5dbef7d3b02ef76e4461d7eb2e24b" → "88bfd17df284d602dbb0251c5a83ff2a628f40c11d48ec1f2c50bc9b7767146b"

### Step 31

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.462527206Z
- Evidence: `action-log`, `screen-step-000031-after`, `screen-step-000031-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "88bfd17df284d602dbb0251c5a83ff2a628f40c11d48ec1f2c50bc9b7767146b" → "628c5aba2c705caa93c83eb87e0c7c6c3f2ce1205619eae5519ee18b7748d9c1"

### Step 32

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.565733232Z
- Evidence: `action-log`, `screen-step-000032-after`, `screen-step-000032-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"
- State `text`: "628c5aba2c705caa93c83eb87e0c7c6c3f2ce1205619eae5519ee18b7748d9c1" → "5e7f08042da32a51abed9e22a9ea99e3623e031801bdde665e643f734fbb6c23"

### Step 33

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.615142006Z
- Evidence: `action-log`, `screen-step-000033-after`, `screen-step-000033-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "5e7f08042da32a51abed9e22a9ea99e3623e031801bdde665e643f734fbb6c23" → "e20caa285045862c5cfb28d531b90af8b49d4ce0fc3c1d53baf4fd13941a0e31"

### Step 34

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.657436754Z
- Evidence: `action-log`, `screen-step-000034-after`, `screen-step-000034-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"

### Step 35

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.696904152Z
- Evidence: `action-log`, `screen-step-000035-after`, `screen-step-000035-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"
- State `text`: "e20caa285045862c5cfb28d531b90af8b49d4ce0fc3c1d53baf4fd13941a0e31" → "9932b9f4dda75353956e511883e9107f9bcd7593b9dbf22fe13a40135dab8c68"

### Step 36

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.77422692Z
- Evidence: `action-log`, `screen-step-000036-after`, `screen-step-000036-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "9932b9f4dda75353956e511883e9107f9bcd7593b9dbf22fe13a40135dab8c68" → "645c714488030b04c229aee66155cc810705aac1840ff52cbc16e5beef4aa83e"

### Step 37

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.825929434Z
- Evidence: `action-log`, `screen-step-000037-after`, `screen-step-000037-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"
- State `text`: "645c714488030b04c229aee66155cc810705aac1840ff52cbc16e5beef4aa83e" → "8a5ea99eae9df80d74f27b57f147c3ceb07c76fa0e498c73c2ebeb42e4bd233f"

### Step 38

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.885193883Z
- Evidence: `action-log`, `screen-step-000038-after`, `screen-step-000038-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "8a5ea99eae9df80d74f27b57f147c3ceb07c76fa0e498c73c2ebeb42e4bd233f" → "bc7b67c5c696e1faf2e79474f05ea14f08f6bae022385fcde8b47baee479dece"

### Step 39

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.927735435Z
- Evidence: `action-log`, `screen-step-000039-after`, `screen-step-000039-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "bc7b67c5c696e1faf2e79474f05ea14f08f6bae022385fcde8b47baee479dece" → "93117370f50fb4c86dd38780a69229668153b3e2d893faebe28e983644a7fabc"

### Step 40

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:16.969538775Z
- Evidence: `action-log`, `screen-step-000040-after`, `screen-step-000040-before`
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "93117370f50fb4c86dd38780a69229668153b3e2d893faebe28e983644a7fabc" → "ca7e7ea9378fa0dfc90a62fb36d6e54bcac3e82d58249ee74bdfc80277d0eae3"

### Step 41

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:17.047684957Z
- Evidence: `action-log`, `screen-step-000041-after`, `screen-step-000041-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":8,\"y\":1,\"visible\":true}"
- State `text`: "ca7e7ea9378fa0dfc90a62fb36d6e54bcac3e82d58249ee74bdfc80277d0eae3" → "4e841865c89ea6560883687db1ec58cdfbae677f3e1b1ba4e1e80696594c7f24"

### Step 42

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-30T23:32:17.091755037Z
- Evidence: `action-log`, `screen-step-000042-after`, `screen-step-000042-before`
- State `cursor`: "{\"x\":8,\"y\":1,\"visible\":true}" → "{\"x\":7,\"y\":1,\"visible\":true}"
- State `text`: "4e841865c89ea6560883687db1ec58cdfbae677f3e1b1ba4e1e80696594c7f24" → "4f8e9f6597cfc78a4c81bffa2be7f58f8d2df90cf56d3fa9fbef6c976ccd7039"

### Step 43

- Expectation: Filter candidates to Removable dependency
- Action: text "Removable dependency"
- Timestamp: 2026-12-30T23:32:17.30846747Z
- Evidence: `action-log`, `screen-step-000043-after`, `screen-step-000043-before`
- State `cursor`: "{\"x\":7,\"y\":1,\"visible\":true}" → "{\"x\":27,\"y\":1,\"visible\":true}"
- State `text`: "4f8e9f6597cfc78a4c81bffa2be7f58f8d2df90cf56d3fa9fbef6c976ccd7039" → "db5a0363004e57ec9e88b50284ee79ed66638af9e6d37dcef94e4736bebcc91b"

### Step 44

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-30T23:32:17.39835626Z
- Evidence: `action-log`, `screen-step-000044-after`, `screen-step-000044-before`
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":27,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "dependencies.candidates"
- State `status.text`: " Tab switch focus · Enter select · Esc close " → " Tab switch focus · Backtab switch focus · Enter select · Esc close "
- State `text`: "db5a0363004e57ec9e88b50284ee79ed66638af9e6d37dcef94e4736bebcc91b" → "38d23b89680d870b0904b2762ae1070eb543865f16b2ca5ee7aefe844256c675"

### Step 45

- Expectation: The r shortcut removes the highlighted Removable dependency
- Action: key `r`
- Timestamp: 2026-12-30T23:32:17.454008845Z
- Evidence: `action-log`, `screen-step-000045-after`, `screen-step-000045-before`

### Step 46

- Expectation: The editor closes back to the main page
- Action: key `Escape`
- Timestamp: 2026-12-30T23:32:17.524821997Z
- Evidence: `action-log`, `screen-step-000046-after`, `screen-step-000046-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"list\",\"reverse\":true}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `focus_control_id`: "dependencies.candidates" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `status.text`: " Tab switch focus · Backtab switch focus · Enter select · Esc close " → " q quit · v diagnostics · o documents · Insert create · Delete delete · D dependencies · Enter edit · m  … ? all keys "
- State `text`: "38d23b89680d870b0904b2762ae1070eb543865f16b2ca5ee7aefe844256c675" → "5b8bd98c8f388e3ac2072c2b1f8842761c034acad6ca151d4a89e1ada1eccf59"

### Step 47

- Expectation: The dependency editor reopens with relations intact
- Action: key `D`
- Timestamp: 2026-12-30T23:32:17.584698957Z
- Evidence: `action-log`, `screen-step-000047-after`, `screen-step-000047-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":7,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `status.text`: " q quit · v diagnostics · o documents · Insert create · Delete delete · D dependencies · Enter edit · m  … ? all keys " → " Tab switch focus · Enter select · Esc close "
- State `text`: "5b8bd98c8f388e3ac2072c2b1f8842761c034acad6ca151d4a89e1ada1eccf59" → "4f8e9f6597cfc78a4c81bffa2be7f58f8d2df90cf56d3fa9fbef6c976ccd7039"

### Step 48

- Expectation: The editor closes again without changes
- Action: key `Escape`
- Timestamp: 2026-12-30T23:32:17.661380613Z
- Evidence: `action-log`, `screen-step-000048-after`, `screen-step-000048-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"dependencies.candidates\",\"label\":\"Candidates (Enter adds)\",\"value\":\"\",\"role\":\"list\",\"bounds\":{\"x\":0,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"dependencies.current\",\"label\":\"Current dependencies (Enter removes)\",\"value\":\"Shortcut candidate\",\"text\":\"Shortcut candidate\\nExisting dependency\\nRemovable dependency\\nEnter candidate\",\"role\":\"list\",\"bounds\":{\"x\":60,\"y\":2,\"width\":60,\"height\":29},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"list\"}},{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `cursor`: "{\"x\":7,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `status.text`: " Tab switch focus · Enter select · Esc close " → " q quit · v diagnostics · o documents · Insert create · Delete delete · D dependencies · Enter edit · m  … ? all keys "
- State `text`: "4f8e9f6597cfc78a4c81bffa2be7f58f8d2df90cf56d3fa9fbef6c976ccd7039" → "5b8bd98c8f388e3ac2072c2b1f8842761c034acad6ca151d4a89e1ada1eccf59"

### Step 49

- Expectation: d dependency jump 1 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-30T23:32:17.766305569Z
- Evidence: `action-log`, `screen-step-000049-after`, `screen-step-000049-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4MR37102EZGH56GJ21DPCG [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Shortcut candidate[-][::-]\\n\\n[#808080]ID:[-] BUG-01MB4MR37B5J3ZD3KEDANQCNSB\\n[#808080]Kind:[-] [#ff0000]bug[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#00ffff]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MB4MR37B5J3ZD3KEDANQCNSB\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB4MR37102EZGH56GJ21DPCG" → "BUG-01MB4MR37B5J3ZD3KEDANQCNSB"
- State `text`: "5b8bd98c8f388e3ac2072c2b1f8842761c034acad6ca151d4a89e1ada1eccf59" → "4aa5994bc0da8d76b87c307265307d0e69d671b9c8c9f124ed6476d3396ed14c"

### Step 50

- Expectation: d dependency jump 2 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-30T23:32:17.8302413Z
- Evidence: `action-log`, `screen-step-000050-after`, `screen-step-000050-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4MR37102EZGH56GJ21DPCG [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Shortcut candidate[-][::-]\\n\\n[#808080]ID:[-] BUG-01MB4MR37B5J3ZD3KEDANQCNSB\\n[#808080]Kind:[-] [#ff0000]bug[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#00ffff]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MB4MR37B5J3ZD3KEDANQCNSB\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4MR37102EZGH56GJ21DPCG [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Existing dependency[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GN1WGWHK\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GN1WGWHK\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "BUG-01MB4MR37B5J3ZD3KEDANQCNSB" → "TSK-01MB4MR37102EZGH56GN1WGWHK"
- State `text`: "4aa5994bc0da8d76b87c307265307d0e69d671b9c8c9f124ed6476d3396ed14c" → "5356c03da6fb21ca7761acf134f755e45e9eef9d2c464b274c2fd1285b578af6"

### Step 51

- Expectation: d dependency jump 3 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-30T23:32:17.885396876Z
- Evidence: `action-log`, `screen-step-000051-after`, `screen-step-000051-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4MR37102EZGH56GJ21DPCG [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Existing dependency[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GN1WGWHK\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GN1WGWHK\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4MR37102EZGH56GJ21DPCG [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Removable dependency[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR379M8XYK8N4P22SM5R4\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#00ffff]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR379M8XYK8N4P22SM5R4\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB4MR37102EZGH56GN1WGWHK" → "TSK-01MB4MR379M8XYK8N4P22SM5R4"
- State `text`: "5356c03da6fb21ca7761acf134f755e45e9eef9d2c464b274c2fd1285b578af6" → "1320a4332cbc9321014f059f081f79793226b69981bfe8a94647f447162db247"

### Step 52

- Expectation: b returns to the blocking Work task
- Action: key `b`
- Timestamp: 2026-12-30T23:32:17.979064633Z
- Evidence: `action-log`, `screen-step-000052-after`, `screen-step-000052-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n- TSK-01MB4MR37102EZGH56GJ21DPCG [#ffffff]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Removable dependency[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR379M8XYK8N4P22SM5R4\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#00ffff]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR379M8XYK8N4P22SM5R4\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n- BUG-01MB4MR37B5J3ZD3KEDANQCNSB [#ff0000]Shortcut candidate[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37102EZGH56GN1WGWHK [#ffffff]Existing dependency[-] [#ffff00][open[][-]\\n- TSK-01MB4MR379M8XYK8N4P22SM5R4 [#ffffff]Removable dependency[-] [#00ffff][ready[][-]\\n- TSK-01MB4MR37B5J3ZD3KED8H6DW41 [#ffffff]Enter candidate[-] [#00ffff][ready[][-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Work task[-][::-]\\n\\n[#808080]ID:[-] TSK-01MB4MR37102EZGH56GJ21DPCG\\n[#808080]Kind:[-] [#ffffff]task[-]\\n[#808080]Priority:[-] 20\\n[#808080]State:[-] [#ffff00]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB4MR37102EZGH56GJ21DPCG\",\"text\":\"tasking\\n[#808080]Ungrouped[-][#808080] · [-][#808080]1[-]\\n[#ffffff]Dependencies epic[-]\\n[#ffffff]Dependencies story[-]\\n[#ffffff]Work task[-]\\n[#ffffff]Existing dependency[-]\\n[#ffffff]Shortcut candidate[-]\\n[#ffffff]Removable dependency[-]\\n[#ffffff]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB4MR379M8XYK8N4P22SM5R4" → "TSK-01MB4MR37102EZGH56GJ21DPCG"
- State `text`: "1320a4332cbc9321014f059f081f79793226b69981bfe8a94647f447162db247" → "5b8bd98c8f388e3ac2072c2b1f8842761c034acad6ca151d4a89e1ada1eccf59"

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
