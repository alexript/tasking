# UX report RPT-01MB0PHYX4WSK97EFTEFXRSE8Q

- Scenario: `dependencies-edit` (version 1)
- Persona: `newcomer`
- Fixture version: 1
- Rules version: 1
- Locale: en-US
- Started: 2026-12-29T10:46:52.583893152Z
- Finished: 2026-12-29T10:46:53.23064504Z
- Goal achieved: true
- End reason: finished
- Replay of: `RPT-01MB0P7NBK0MP8VQ73BXS0DCA2`

## Summary

Replay of RPT-01MB0P7NBK0MP8VQ73BXS0DCA2

## Success criteria

- `blocked_jump`: achieved=true; actual: [::b][#800080]Work task[-][::-]

[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#008080]blocked[-]

; evidence: `screen-final`
- `blocked_state_visible`: achieved=true; actual: [::b][#800080]Work task[-][::-]

[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#008080]blocked[-]

; evidence: `screen-final`
- `close_preserves_relations`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `dependency_jump`: achieved=true; actual: [::b][#800080]Existing dependency[-][::-]

[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46F3G0EFB
[#696969]Kind:[-] [#000000]task[-]
[#696969]Priority:[-] 20
[#696969]State:[-] [#696969]open[-]

; evidence: `screen-step-000050-after`
- `editor_opens`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `enter_candidate_added`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `enter_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`
- `entity_count_preserved`: achieved=true; actual: main; evidence: `screen-final`
- `existing_dependency_preserved`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_added`: achieved=true; actual: [::b][#008080]Depends on[-][::-]
- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]
- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]
- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]

[::b][#008080]Blocks[-][::-]
; evidence: `screen-final`
- `shortcut_candidate_filtered`: achieved=true; actual: dependencies; evidence: `screen-step-000003-after`

## Steps

### Step 1

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-29T10:46:52.595258963Z
- Evidence: `action-log`, `screen-step-000001-after`, `screen-step-000001-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies epic[-][::-]\\n\\n[#696969]ID:[-] EPI-01MB0PHYWVGPTPJ76R4Y31X88T\\n[#696969]Kind:[-] [#800080]epic[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB0PHYWVGPTPJ76R4Y31X88T\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies story[-][::-]\\n\\n[#696969]ID:[-] STO-01MB0PHYWW8B1JMTA469VDHFRW\\n[#696969]Kind:[-] [#008b8b]story[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MB0PHYWW8B1JMTA469VDHFRW\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "EPI-01MB0PHYWVGPTPJ76R4Y31X88T" → "STO-01MB0PHYWW8B1JMTA469VDHFRW"
- State `text`: "dbfc118fd4bbb8e6c2ef241f153e9a765abd9a24628ff9bfe8bb7c3dcb6b78ec" → "50e513cac7948c9b617091404a8071f3b7cc3b8fe05448d26247e821724df234"

### Step 2

- Expectation: Move selection towards Work task
- Action: key `Down`
- Timestamp: 2026-12-29T10:46:52.606659374Z
- Evidence: `action-log`, `screen-step-000002-after`, `screen-step-000002-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Dependencies story[-][::-]\\n\\n[#696969]ID:[-] STO-01MB0PHYWW8B1JMTA469VDHFRW\\n[#696969]Kind:[-] [#008b8b]story[-]\\n[#696969]Priority:[-] 0\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"STO-01MB0PHYWW8B1JMTA469VDHFRW\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWX7ZBY0274FVMQBSTK [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "STO-01MB0PHYWW8B1JMTA469VDHFRW" → "TSK-01MB0PHYWW8B1JMTA46CC1F3EZ"
- State `text`: "50e513cac7948c9b617091404a8071f3b7cc3b8fe05448d26247e821724df234" → "c1dd42392a576f448ca8d97e74d45a88feff9c0b3b839180fba8d53de937fbda"

### Step 3

- Expectation: Dependency editor opens for Work task
- Action: key `D`
- Timestamp: 2026-12-29T10:46:52.616628459Z
- Evidence: `action-log`, `screen-step-000003-after`, `screen-step-000003-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWX7ZBY0274FVMQBSTK [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWX7ZBY0274FVMQBSTK [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → "  "
- State `text`: "c1dd42392a576f448ca8d97e74d45a88feff9c0b3b839180fba8d53de937fbda" → "89f40b225395325d5b5e150a0abfd336b525764a9ef7bfc25c022cabb253e758"

### Step 4

- Expectation: Filter candidates to Enter candidate
- Action: text "Enter candidate"
- Timestamp: 2026-12-29T10:46:52.654128154Z
- Evidence: `action-log`, `screen-step-000004-after`, `screen-step-000004-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "89f40b225395325d5b5e150a0abfd336b525764a9ef7bfc25c022cabb253e758" → "50d8e135c19e7cc2c10db871c686af56f61783aa6bba5f5634f122d802cec625"

### Step 5

- Expectation: Enter adds Enter candidate to Depends on
- Action: key `Enter`
- Timestamp: 2026-12-29T10:46:52.664539547Z
- Evidence: `action-log`, `screen-step-000005-after`, `screen-step-000005-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWX7ZBY0274FVMQBSTK [#000000]Removable dependency[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWX7ZBY0274FVMQBSTK [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "50d8e135c19e7cc2c10db871c686af56f61783aa6bba5f5634f122d802cec625" → "1e8203cc9ad41250077e3b591c91ca2684333b1b3df0fa73d7974394d366510f"

### Step 6

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.673198307Z
- Evidence: `action-log`, `screen-step-000006-after`, `screen-step-000006-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "1e8203cc9ad41250077e3b591c91ca2684333b1b3df0fa73d7974394d366510f" → "99a828b4846d85a76446312ee519a1d72d44789b760d8b59c004a4540ea1bebc"

### Step 7

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.681886868Z
- Evidence: `action-log`, `screen-step-000007-after`, `screen-step-000007-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "99a828b4846d85a76446312ee519a1d72d44789b760d8b59c004a4540ea1bebc" → "422f7fb29d10a7ff217f49b97aa1262a622074f03cc8e02f62fdcda7c25e07c6"

### Step 8

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.690686131Z
- Evidence: `action-log`, `screen-step-000008-after`, `screen-step-000008-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "422f7fb29d10a7ff217f49b97aa1262a622074f03cc8e02f62fdcda7c25e07c6" → "d68fd98e7d4983224e7203586720d8b95438a5dafab81f92d3006f36ce8ac496"

### Step 9

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.699455294Z
- Evidence: `action-log`, `screen-step-000009-after`, `screen-step-000009-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "d68fd98e7d4983224e7203586720d8b95438a5dafab81f92d3006f36ce8ac496" → "d249d6075b4b05cf34cb2cf199bb5a846c0f69e5f171d69f744945130ffc84c7"

### Step 10

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.708038153Z
- Evidence: `action-log`, `screen-step-000010-after`, `screen-step-000010-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "d249d6075b4b05cf34cb2cf199bb5a846c0f69e5f171d69f744945130ffc84c7" → "ec34fdfabd4d624c68da39760d75e15619b6a4c34d930588ffa3f975c2f9e339"

### Step 11

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.717755033Z
- Evidence: `action-log`, `screen-step-000011-after`, `screen-step-000011-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "ec34fdfabd4d624c68da39760d75e15619b6a4c34d930588ffa3f975c2f9e339" → "5b4f28d2ef3ed7bf201ac8435bf8e1d98d72860affe894ed32d86d97b6930012"

### Step 12

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.730857376Z
- Evidence: `action-log`, `screen-step-000012-after`, `screen-step-000012-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"
- State `text`: "5b4f28d2ef3ed7bf201ac8435bf8e1d98d72860affe894ed32d86d97b6930012" → "00fd9227061d59ef4d176c75c048c34a3577467ae52893073cf41c51cdca90cb"

### Step 13

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.741120366Z
- Evidence: `action-log`, `screen-step-000013-after`, `screen-step-000013-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "00fd9227061d59ef4d176c75c048c34a3577467ae52893073cf41c51cdca90cb" → "a255f279c6c153a588aedda5e24118189724b85d500bb67260dac55cb4880945"

### Step 14

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.749795827Z
- Evidence: `action-log`, `screen-step-000014-after`, `screen-step-000014-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "a255f279c6c153a588aedda5e24118189724b85d500bb67260dac55cb4880945" → "327135637977d8e088e3600cb7b902d875bff6fd7a5b10fda32a4701f812a30c"

### Step 15

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.758624191Z
- Evidence: `action-log`, `screen-step-000015-after`, `screen-step-000015-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"

### Step 16

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.767397853Z
- Evidence: `action-log`, `screen-step-000016-after`, `screen-step-000016-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "327135637977d8e088e3600cb7b902d875bff6fd7a5b10fda32a4701f812a30c" → "e9c292fd0e04c137784dc97291d5dc6e15805261bf2771a2251d4f28ca03e611"

### Step 17

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.776082114Z
- Evidence: `action-log`, `screen-step-000017-after`, `screen-step-000017-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"
- State `text`: "e9c292fd0e04c137784dc97291d5dc6e15805261bf2771a2251d4f28ca03e611" → "03851b001db4f590af6c96691c76a9c530abcc8263a403a1385ce7dfa42649c0"

### Step 18

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.785105581Z
- Evidence: `action-log`, `screen-step-000018-after`, `screen-step-000018-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "03851b001db4f590af6c96691c76a9c530abcc8263a403a1385ce7dfa42649c0" → "3d783c13cdb76b4c066d1e4e1d63a82ee32fb09415737163c4216bc2209cce1b"

### Step 19

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.794144049Z
- Evidence: `action-log`, `screen-step-000019-after`, `screen-step-000019-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "3d783c13cdb76b4c066d1e4e1d63a82ee32fb09415737163c4216bc2209cce1b" → "3170945737e38a173645984aced770c98dfee1411ccb6bce9a0c14b06823a11b"

### Step 20

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.803508023Z
- Evidence: `action-log`, `screen-step-000020-after`, `screen-step-000020-before`
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "3170945737e38a173645984aced770c98dfee1411ccb6bce9a0c14b06823a11b" → "4f65523f181626571d8c7b631e38d0a193550cd3cf79dcb7ce438bbabdd83364"

### Step 21

- Expectation: Filter candidates to Shortcut candidate
- Action: text "Shortcut candidate"
- Timestamp: 2026-12-29T10:46:52.84385307Z
- Evidence: `action-log`, `screen-step-000021-after`, `screen-step-000021-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":27,\"y\":1,\"visible\":true}"
- State `text`: "4f65523f181626571d8c7b631e38d0a193550cd3cf79dcb7ce438bbabdd83364" → "a42642e89042a56feba197d74e2b37ee074a1f2fdc6be83f8eac84a0cfecaf7f"

### Step 22

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-29T10:46:52.854201262Z
- Evidence: `action-log`, `screen-step-000022-after`, `screen-step-000022-before`
- State `cursor`: "{\"x\":27,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `text`: "a42642e89042a56feba197d74e2b37ee074a1f2fdc6be83f8eac84a0cfecaf7f" → "64d0ad9fb440044abf3f4eb261d43b7d5ab0ec5a4f6d49b5c5113682510f466d"

### Step 23

- Expectation: The a shortcut adds Shortcut candidate to Depends on
- Action: key `a`
- Timestamp: 2026-12-29T10:46:52.864550054Z
- Evidence: `action-log`, `screen-step-000023-after`, `screen-step-000023-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWX7ZBY0274FVMQBSTK [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWX7ZBY0274FVMQBSTK [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "64d0ad9fb440044abf3f4eb261d43b7d5ab0ec5a4f6d49b5c5113682510f466d" → "2456b7ff3fde80a3d87a75a407e4064c660c9e24a0d85fcad6563d5ce1c06feb"

### Step 24

- Expectation: Focus moves back to the fuzzy input
- Action: key `Backtab`
- Timestamp: 2026-12-29T10:46:52.873543821Z
- Evidence: `action-log`, `screen-step-000024-after`, `screen-step-000024-before`
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":27,\"y\":1,\"visible\":true}"
- State `text`: "2456b7ff3fde80a3d87a75a407e4064c660c9e24a0d85fcad6563d5ce1c06feb" → "18192dff34d680832fc5a1822ccb543219bdcacd7dea3d380d3d924b3684bdb5"

### Step 25

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.882553388Z
- Evidence: `action-log`, `screen-step-000025-after`, `screen-step-000025-before`
- State `cursor`: "{\"x\":27,\"y\":1,\"visible\":true}" → "{\"x\":26,\"y\":1,\"visible\":true}"
- State `text`: "18192dff34d680832fc5a1822ccb543219bdcacd7dea3d380d3d924b3684bdb5" → "2b35953b68fe8ecdc09eeb2d106749a67486c733f01f6e960ce2d7320095df19"

### Step 26

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.891479553Z
- Evidence: `action-log`, `screen-step-000026-after`, `screen-step-000026-before`
- State `cursor`: "{\"x\":26,\"y\":1,\"visible\":true}" → "{\"x\":25,\"y\":1,\"visible\":true}"
- State `text`: "2b35953b68fe8ecdc09eeb2d106749a67486c733f01f6e960ce2d7320095df19" → "bb7f3412133744db41d17d7e6227dc2f6065ddb36008a6f698a58897080a241f"

### Step 27

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.907992559Z
- Evidence: `action-log`, `screen-step-000027-after`, `screen-step-000027-before`
- State `cursor`: "{\"x\":25,\"y\":1,\"visible\":true}" → "{\"x\":24,\"y\":1,\"visible\":true}"
- State `text`: "bb7f3412133744db41d17d7e6227dc2f6065ddb36008a6f698a58897080a241f" → "c32eb53c397dcf8393b0c955375d3eb39457f9aa8f88b80c75cf6c274433530f"

### Step 28

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.919475572Z
- Evidence: `action-log`, `screen-step-000028-after`, `screen-step-000028-before`
- State `cursor`: "{\"x\":24,\"y\":1,\"visible\":true}" → "{\"x\":23,\"y\":1,\"visible\":true}"
- State `text`: "c32eb53c397dcf8393b0c955375d3eb39457f9aa8f88b80c75cf6c274433530f" → "fc8b8ad95708626202c9cce20b2ca179ba629408a2a251836e5276089e77d394"

### Step 29

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.930871483Z
- Evidence: `action-log`, `screen-step-000029-after`, `screen-step-000029-before`
- State `cursor`: "{\"x\":23,\"y\":1,\"visible\":true}" → "{\"x\":22,\"y\":1,\"visible\":true}"
- State `text`: "fc8b8ad95708626202c9cce20b2ca179ba629408a2a251836e5276089e77d394" → "d56621512af8e598283d08860bd972e0c63c18dc8e8e1df51b7df5bb4811c94d"

### Step 30

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.942125992Z
- Evidence: `action-log`, `screen-step-000030-after`, `screen-step-000030-before`
- State `cursor`: "{\"x\":22,\"y\":1,\"visible\":true}" → "{\"x\":21,\"y\":1,\"visible\":true}"
- State `text`: "d56621512af8e598283d08860bd972e0c63c18dc8e8e1df51b7df5bb4811c94d" → "39c5391bab96c6acb70ea6e85516e7988d7959f7f41bdf27edbfc64ddf28afda"

### Step 31

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.955957148Z
- Evidence: `action-log`, `screen-step-000031-after`, `screen-step-000031-before`
- State `cursor`: "{\"x\":21,\"y\":1,\"visible\":true}" → "{\"x\":20,\"y\":1,\"visible\":true}"
- State `text`: "39c5391bab96c6acb70ea6e85516e7988d7959f7f41bdf27edbfc64ddf28afda" → "5eeaf80b6de6e97c31b37dd1d6b2c22ce7eb5a5115d66ae48ae761a23f733a43"

### Step 32

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.965614427Z
- Evidence: `action-log`, `screen-step-000032-after`, `screen-step-000032-before`
- State `cursor`: "{\"x\":20,\"y\":1,\"visible\":true}" → "{\"x\":19,\"y\":1,\"visible\":true}"
- State `text`: "5eeaf80b6de6e97c31b37dd1d6b2c22ce7eb5a5115d66ae48ae761a23f733a43" → "ce2bcdeeba141dafc611c792903bb1b57df2d4c0216c518335dcde0fb06a480d"

### Step 33

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.974546793Z
- Evidence: `action-log`, `screen-step-000033-after`, `screen-step-000033-before`
- State `cursor`: "{\"x\":19,\"y\":1,\"visible\":true}" → "{\"x\":18,\"y\":1,\"visible\":true}"
- State `text`: "ce2bcdeeba141dafc611c792903bb1b57df2d4c0216c518335dcde0fb06a480d" → "c20e2c0335b6ff578021db0b1c345c9e3d05666b2907ad6cac667359a8046e99"

### Step 34

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.98357576Z
- Evidence: `action-log`, `screen-step-000034-after`, `screen-step-000034-before`
- State `cursor`: "{\"x\":18,\"y\":1,\"visible\":true}" → "{\"x\":17,\"y\":1,\"visible\":true}"

### Step 35

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:52.992877233Z
- Evidence: `action-log`, `screen-step-000035-after`, `screen-step-000035-before`
- State `cursor`: "{\"x\":17,\"y\":1,\"visible\":true}" → "{\"x\":16,\"y\":1,\"visible\":true}"
- State `text`: "c20e2c0335b6ff578021db0b1c345c9e3d05666b2907ad6cac667359a8046e99" → "4a365fc92e1ed8f509d491ab919104602699b7223f7b23cc1dbfbbeda6e7caff"

### Step 36

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:53.002085403Z
- Evidence: `action-log`, `screen-step-000036-after`, `screen-step-000036-before`
- State `cursor`: "{\"x\":16,\"y\":1,\"visible\":true}" → "{\"x\":15,\"y\":1,\"visible\":true}"
- State `text`: "4a365fc92e1ed8f509d491ab919104602699b7223f7b23cc1dbfbbeda6e7caff" → "f85de136c45ec0a7b2178ba9edabc6aef5fcbd95228b48458024ccc4d0609fb1"

### Step 37

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:53.016185065Z
- Evidence: `action-log`, `screen-step-000037-after`, `screen-step-000037-before`
- State `cursor`: "{\"x\":15,\"y\":1,\"visible\":true}" → "{\"x\":14,\"y\":1,\"visible\":true}"
- State `text`: "f85de136c45ec0a7b2178ba9edabc6aef5fcbd95228b48458024ccc4d0609fb1" → "23522dd79d3a4fd1301b9978b44cc52b419b372e2175809fdf0d67acf5051d02"

### Step 38

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:53.025223332Z
- Evidence: `action-log`, `screen-step-000038-after`, `screen-step-000038-before`
- State `cursor`: "{\"x\":14,\"y\":1,\"visible\":true}" → "{\"x\":13,\"y\":1,\"visible\":true}"
- State `text`: "23522dd79d3a4fd1301b9978b44cc52b419b372e2175809fdf0d67acf5051d02" → "017cfee0dd4b923e38917b176f060d972f02efabc2058aa5a61a2e39d4eec46a"

### Step 39

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:53.034685107Z
- Evidence: `action-log`, `screen-step-000039-after`, `screen-step-000039-before`
- State `cursor`: "{\"x\":13,\"y\":1,\"visible\":true}" → "{\"x\":12,\"y\":1,\"visible\":true}"
- State `text`: "017cfee0dd4b923e38917b176f060d972f02efabc2058aa5a61a2e39d4eec46a" → "6a41be1df38dcf438b158d7408ce7723150560401f64352c4279ce29e6851df4"

### Step 40

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:53.043945579Z
- Evidence: `action-log`, `screen-step-000040-after`, `screen-step-000040-before`
- State `cursor`: "{\"x\":12,\"y\":1,\"visible\":true}" → "{\"x\":11,\"y\":1,\"visible\":true}"
- State `text`: "6a41be1df38dcf438b158d7408ce7723150560401f64352c4279ce29e6851df4" → "83f9c49fbbb7fc128b98dba7767fa617d53710eac40b1476a878dadf1b0e5804"

### Step 41

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:53.053387254Z
- Evidence: `action-log`, `screen-step-000041-after`, `screen-step-000041-before`
- State `cursor`: "{\"x\":11,\"y\":1,\"visible\":true}" → "{\"x\":10,\"y\":1,\"visible\":true}"
- State `text`: "83f9c49fbbb7fc128b98dba7767fa617d53710eac40b1476a878dadf1b0e5804" → "e2698f762f90979b0e74e4abfbd0fdcdec80e1c3dd1ed11da0900122c1d2aa7b"

### Step 42

- Expectation: Backspace clears one filter character
- Action: key `Backspace`
- Timestamp: 2026-12-29T10:46:53.06988256Z
- Evidence: `action-log`, `screen-step-000042-after`, `screen-step-000042-before`
- State `cursor`: "{\"x\":10,\"y\":1,\"visible\":true}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `text`: "e2698f762f90979b0e74e4abfbd0fdcdec80e1c3dd1ed11da0900122c1d2aa7b" → "c8d3cc99d81d042be10667e7a6728b9e04adde63e29deeff0dffb3143828eb77"

### Step 43

- Expectation: Filter candidates to Removable dependency
- Action: text "Removable dependency"
- Timestamp: 2026-12-29T10:46:53.117738347Z
- Evidence: `action-log`, `screen-step-000043-after`, `screen-step-000043-before`
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":29,\"y\":1,\"visible\":true}"
- State `text`: "c8d3cc99d81d042be10667e7a6728b9e04adde63e29deeff0dffb3143828eb77" → "47170bb28f52e4c32d49b48c1acdd0e78f13fe5230135da32543552e40cf7358"

### Step 44

- Expectation: Focus moves to the Candidates list
- Action: key `Down`
- Timestamp: 2026-12-29T10:46:53.127705232Z
- Evidence: `action-log`, `screen-step-000044-after`, `screen-step-000044-before`
- State `cursor`: "{\"x\":29,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `text`: "47170bb28f52e4c32d49b48c1acdd0e78f13fe5230135da32543552e40cf7358" → "4ba4cc929b1d6f85fbbff02c29132d2cdb8f994127cbd26b092847d4d9eaad07"

### Step 45

- Expectation: The r shortcut removes the highlighted Removable dependency
- Action: key `r`
- Timestamp: 2026-12-29T10:46:53.138077224Z
- Evidence: `action-log`, `screen-step-000045-after`, `screen-step-000045-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWX7ZBY0274FVMQBSTK [#000000]Removable dependency[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `text`: "4ba4cc929b1d6f85fbbff02c29132d2cdb8f994127cbd26b092847d4d9eaad07" → "56b90cf2ebd943d6fbbfe79c0e2bd857dea4f9f3f356dc93c6721d0c099e8d84"

### Step 46

- Expectation: The editor closes back to the main page
- Action: key `Escape`
- Timestamp: 2026-12-29T10:46:53.149939844Z
- Evidence: `action-log`, `screen-step-000046-after`, `screen-step-000046-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `status.text`: "  " → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys "
- State `text`: "56b90cf2ebd943d6fbbfe79c0e2bd857dea4f9f3f356dc93c6721d0c099e8d84" → "ee218a5c03d8c843a342aa2ccdef7118aaaaf21b67853c56cbdaba647b6aef6c"

### Step 47

- Expectation: The dependency editor reopens with relations intact
- Action: key `D`
- Timestamp: 2026-12-29T10:46:53.159918829Z
- Evidence: `action-log`, `screen-step-000047-after`, `screen-step-000047-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":1,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "dependencies"
- State `state.mode`: "main" → "dependencies"
- State `status.text`: " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys " → "  "
- State `text`: "ee218a5c03d8c843a342aa2ccdef7118aaaaf21b67853c56cbdaba647b6aef6c" → "6b7132eae0e9a8abb13d6d521e64c2207e6b89809bf92474635b1eda3c3cf405"

### Step 48

- Expectation: The editor closes again without changes
- Action: key `Escape`
- Timestamp: 2026-12-29T10:46:53.170939433Z
- Evidence: `action-log`, `screen-step-000048-after`, `screen-step-000048-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":true},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":true},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":true},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `cursor`: "{\"x\":9,\"y\":1,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "dependencies" → "main"
- State `state.mode`: "dependencies" → "main"
- State `status.text`: "  " → " A \U000f06a9 agent for entity · W \U000f0431 agent for recommended work · P \U000f06a9 agent for project · q \U000f0206 quit · v \U000f00e4 diagnost … ? all keys "
- State `text`: "6b7132eae0e9a8abb13d6d521e64c2207e6b89809bf92474635b1eda3c3cf405" → "ee218a5c03d8c843a342aa2ccdef7118aaaaf21b67853c56cbdaba647b6aef6c"

### Step 49

- Expectation: d dependency jump 1 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-29T10:46:53.182462247Z
- Evidence: `action-log`, `screen-step-000049-after`, `screen-step-000049-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46CC1F3EZ [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MB0PHYWY60M3AMAY36ZY8A6R\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MB0PHYWY60M3AMAY36ZY8A6R\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB0PHYWW8B1JMTA46CC1F3EZ" → "BUG-01MB0PHYWY60M3AMAY36ZY8A6R"
- State `text`: "ee218a5c03d8c843a342aa2ccdef7118aaaaf21b67853c56cbdaba647b6aef6c" → "261584c119c864bef99d56eab891afe95918dda1601f5eeb22246453ce5cff4a"

### Step 50

- Expectation: d dependency jump 2 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-29T10:46:53.194177964Z
- Evidence: `action-log`, `screen-step-000050-after`, `screen-step-000050-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46CC1F3EZ [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Shortcut candidate[-][::-]\\n\\n[#696969]ID:[-] BUG-01MB0PHYWY60M3AMAY36ZY8A6R\\n[#696969]Kind:[-] [#8b0000]bug[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"BUG-01MB0PHYWY60M3AMAY36ZY8A6R\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46CC1F3EZ [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46F3G0EFB\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46F3G0EFB\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "BUG-01MB0PHYWY60M3AMAY36ZY8A6R" → "TSK-01MB0PHYWW8B1JMTA46F3G0EFB"
- State `text`: "261584c119c864bef99d56eab891afe95918dda1601f5eeb22246453ce5cff4a" → "d405b8f466d35090524c04e847cc342b601c414a85837ff6e673bf9804e8a7a8"

### Step 51

- Expectation: d dependency jump 3 of 3 visits the next dependency
- Action: key `d`
- Timestamp: 2026-12-29T10:46:53.213767527Z
- Evidence: `action-log`, `screen-step-000051-after`, `screen-step-000051-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46CC1F3EZ [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Existing dependency[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46F3G0EFB\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#696969]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46F3G0EFB\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46CC1F3EZ [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Enter candidate[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWY60M3AMAY33JH9REK\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWY60M3AMAY33JH9REK\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB0PHYWW8B1JMTA46F3G0EFB" → "TSK-01MB0PHYWY60M3AMAY33JH9REK"
- State `text`: "d405b8f466d35090524c04e847cc342b601c414a85837ff6e673bf9804e8a7a8" → "12e3a57cad8f525fc50b0ce3bb336880845ac50e969b282aacd02f257f7d45bd"

### Step 52

- Expectation: b returns to the blocking Work task
- Action: key `b`
- Timestamp: 2026-12-29T10:46:53.226260358Z
- Evidence: `action-log`, `screen-step-000052-after`, `screen-step-000052-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n\\n[::b][#008080]Blocks[-][::-]\\n- TSK-01MB0PHYWW8B1JMTA46CC1F3EZ [#000000]Work task[-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Enter candidate[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWY60M3AMAY33JH9REK\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#800080]ready[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWY60M3AMAY33JH9REK\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#008080]Depends on[-][::-]\\n- BUG-01MB0PHYWY60M3AMAY36ZY8A6R [#8b0000]Shortcut candidate[-] [#800080][ready[][-]\\n- TSK-01MB0PHYWW8B1JMTA46F3G0EFB [#000000]Existing dependency[-] [#696969][open[][-]\\n- TSK-01MB0PHYWY60M3AMAY33JH9REK [#000000]Enter candidate[-] [#800080][ready[][-]\\n\\n[::b][#008080]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#800080]Work task[-][::-]\\n\\n[#696969]ID:[-] TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\\n[#696969]Kind:[-] [#000000]task[-]\\n[#696969]Priority:[-] 20\\n[#696969]State:[-] [#008080]blocked[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"TSK-01MB0PHYWW8B1JMTA46CC1F3EZ\",\"text\":\"tasking\\n[#800080]Research renamed renamed renamed[-][#696969] · [-][#696969]0[-]\\n[#800080]Research[-][#696969] · [-][#696969]0[-]\\n[#696969]Ungrouped[-][#696969] · [-][#696969]1[-]\\n[#000000]Dependencies epic[-]\\n[#000000]Dependencies story[-]\\n[#000000]Work task[-]\\n[#000000]Existing dependency[-]\\n[#000000]Shortcut candidate[-]\\n[#000000]Removable dependency[-]\\n[#000000]Enter candidate[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `state.selected_entity_id`: "TSK-01MB0PHYWY60M3AMAY33JH9REK" → "TSK-01MB0PHYWW8B1JMTA46CC1F3EZ"
- State `text`: "12e3a57cad8f525fc50b0ce3bb336880845ac50e969b282aacd02f257f7d45bd" → "ee218a5c03d8c843a342aa2ccdef7118aaaaf21b67853c56cbdaba647b6aef6c"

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
