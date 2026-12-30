# UX report RPT-01MB4E53FJXK2600NY8FYH0KTW

- Scenario: `grouping-newcomer` (version 1)
- Persona: `newcomer`
- Fixture version: 1
- Rules version: 1
- Locale: en-US
- Started: 2026-12-30T21:37:00.406007613Z
- Finished: 2026-12-30T21:37:00.814362384Z
- Goal achieved: true
- End reason: finished

## Summary

Fresh interactive grouping-newcomer run on deterministic UX config base (default theme, nerdfont=never)

## Success criteria

- `default_ungrouped`: achieved=true; actual: main; evidence: `screen-step-000001-before`
- `empty_group`: achieved=true; actual: group-form; evidence: `screen-final`
- `entity_count_preserved`: achieved=true; actual: group-form; evidence: `screen-final`
- `grouped_epic`: achieved=true; actual: main; evidence: `screen-step-000001-before`
- `renamed_group`: achieved=true; actual: group-form; evidence: `screen-final`
- `selected_task`: achieved=true; actual: main; evidence: `screen-step-000001-before`
- `ungrouped_epic`: achieved=true; actual: main; evidence: `screen-step-000001-before`

## Steps

### Step 1

- Expectation: A group creation form opens asking for the group name
- Action: key `G`
- Timestamp: 2026-12-30T21:37:00.417441919Z
- Evidence: `action-log`, `screen-step-000001-after`, `screen-step-000001-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]First project grouped epic[-][::-]\\n\\n[#808080]ID:[-] EPI-01MB4E53FCXTXAY29SCFPWV9B7\\n[#808080]Kind:[-] [#00ffff]epic[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]First project grouped epic[-][::-]\\n\\n[#808080]ID:[-] EPI-01MB4E53FCXTXAY29SCFPWV9B7\\n[#808080]Kind:[-] [#00ffff]epic[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":9,\"y\":3,\"visible\":true}"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "group-form"
- State `state.mode`: "main" → "group-form"
- State `status.text`: " q quit · v diagnostics · o documents · Insert create · Delete delete · D dependencies · Enter edit · m  … ? all keys " → " Tab/Backtab switch focus · Enter activate · Esc cancel "
- State `text`: "27aa56396d01facf86fdb7045d98dadfc0a13ea673276384bc71a995868fb2c0" → "8fff4aca875ab54e8021fed66c39d9349227dda95fd387e5ac787d9e3559fa51"

### Step 2

- Expectation: The text Research appears in the Name field
- Action: text "Research"
- Timestamp: 2026-12-30T21:37:00.440795641Z
- Evidence: `action-log`, `screen-step-000002-after`, `screen-step-000002-before`
- State `cursor`: "{\"x\":9,\"y\":3,\"visible\":true}" → "{\"x\":17,\"y\":3,\"visible\":true}"
- State `text`: "8fff4aca875ab54e8021fed66c39d9349227dda95fd387e5ac787d9e3559fa51" → "38ff70f5134c43058f32d55443234f27156a584075978955e410c953eca74a66"

### Step 3

- Expectation: Focus moves from the Name field to the Save button
- Action: key `Tab`
- Timestamp: 2026-12-30T21:37:00.451123627Z
- Evidence: `action-log`, `screen-step-000003-after`, `screen-step-000003-before`
- State `cursor`: "{\"x\":17,\"y\":3,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `text`: "38ff70f5134c43058f32d55443234f27156a584075978955e410c953eca74a66" → "be23a41bc1503a5f3af4645b66d8f94d6eef8f0f0a3f67f9ed873b0eeb4a3ad1"

### Step 4

- Expectation: The group is created and the main tree shows the Research group with zero epics
- Action: key `Enter`
- Timestamp: 2026-12-30T21:37:00.46126831Z
- Evidence: `action-log`, `screen-step-000004-after`, `screen-step-000004-before`
- State `status.level`: "info" → "error"
- State `status.text`: " Tab/Backtab switch focus · Enter activate · Esc cancel " → "Error: group name already exists: Research"
- State `text`: "be23a41bc1503a5f3af4645b66d8f94d6eef8f0f0a3f67f9ed873b0eeb4a3ad1" → "74818ecf88154fd121c14eb707718d2078531d7844781faed6ab5228ff74b2f3"

### Step 5

- Expectation: A group assignment form opens for the selected epic
- Action: key `M`
- Timestamp: 2026-12-30T21:37:00.471619397Z
- Evidence: `action-log`, `screen-step-000005-after`, `screen-step-000005-before`
- State `status.level`: "error" → "info"
- State `status.text`: "Error: group name already exists: Research" → " Tab/Backtab switch focus · Enter activate · Esc cancel "
- State `text`: "74818ecf88154fd121c14eb707718d2078531d7844781faed6ab5228ff74b2f3" → "be23a41bc1503a5f3af4645b66d8f94d6eef8f0f0a3f67f9ed873b0eeb4a3ad1"

### Step 6

- Expectation: Tree focus moves down from the Research group row
- Action: key `Down`
- Timestamp: 2026-12-30T21:37:00.481846882Z
- Evidence: `action-log`, `screen-step-000006-after`, `screen-step-000006-before`

### Step 7

- Expectation: Tree focus moves to the First project grouped epic node and group.assign becomes available
- Action: key `Down`
- Timestamp: 2026-12-30T21:37:00.491227451Z
- Evidence: `action-log`, `screen-step-000007-after`, `screen-step-000007-before`

### Step 8

- Expectation: The epic group assignment form opens with group options
- Action: key `M`
- Timestamp: 2026-12-30T21:37:00.501516937Z
- Evidence: `action-log`, `screen-step-000008-after`, `screen-step-000008-before`

### Step 9

- Expectation: The group dropdown opens showing Ungrouped and Research options
- Action: key `Enter`
- Timestamp: 2026-12-30T21:37:00.512288931Z
- Evidence: `action-log`, `screen-step-000009-after`, `screen-step-000009-before`
- State `status.level`: "info" → "error"
- State `status.text`: " Tab/Backtab switch focus · Enter activate · Esc cancel " → "Error: group name already exists: Research"
- State `text`: "be23a41bc1503a5f3af4645b66d8f94d6eef8f0f0a3f67f9ed873b0eeb4a3ad1" → "74818ecf88154fd121c14eb707718d2078531d7844781faed6ab5228ff74b2f3"

### Step 10

- Expectation: The dropdown highlight moves to Research
- Action: key `Down`
- Timestamp: 2026-12-30T21:37:00.524871859Z
- Evidence: `action-log`, `screen-step-000010-after`, `screen-step-000010-before`
- State `status.level`: "error" → "info"
- State `status.text`: "Error: group name already exists: Research" → " Tab/Backtab switch focus · Enter activate · Esc cancel "
- State `text`: "74818ecf88154fd121c14eb707718d2078531d7844781faed6ab5228ff74b2f3" → "be23a41bc1503a5f3af4645b66d8f94d6eef8f0f0a3f67f9ed873b0eeb4a3ad1"

### Step 11

- Expectation: The dropdown closes and the Group field shows Research
- Action: key `Enter`
- Timestamp: 2026-12-30T21:37:00.536950777Z
- Evidence: `action-log`, `screen-step-000011-after`, `screen-step-000011-before`
- State `status.level`: "info" → "error"
- State `status.text`: " Tab/Backtab switch focus · Enter activate · Esc cancel " → "Error: group name already exists: Research"
- State `text`: "be23a41bc1503a5f3af4645b66d8f94d6eef8f0f0a3f67f9ed873b0eeb4a3ad1" → "74818ecf88154fd121c14eb707718d2078531d7844781faed6ab5228ff74b2f3"

### Step 12

- Expectation: The terminal resizes to 80x24 with the assignment form still active
- Action: resize 80x24
- Timestamp: 2026-12-30T21:37:00.545712735Z
- Evidence: `action-log`, `screen-step-000012-after`, `screen-step-000012-before`
- State `height`: "40" → "24"
- State `text`: "74818ecf88154fd121c14eb707718d2078531d7844781faed6ab5228ff74b2f3" → "d82814cfdcf79e67c358f741292f253d8786b52e6d7b6ed46d9ff640907a0080"
- State `width`: "120" → "80"

### Step 13

- Expectation: Focus moves from the group selector to the Save button
- Action: key `Tab`
- Timestamp: 2026-12-30T21:37:00.556177924Z
- Evidence: `action-log`, `screen-step-000013-after`, `screen-step-000013-before`
- State `status.level`: "error" → "info"
- State `status.text`: "Error: group name already exists: Research" → " Tab/Backtab switch focus · Enter activate · Esc cancel "
- State `text`: "d82814cfdcf79e67c358f741292f253d8786b52e6d7b6ed46d9ff640907a0080" → "f78a4bd95804176b09b4f3cafbe76805e0c5ec60456beef276401af4019c8f17"

### Step 14

- Expectation: The assignment is saved: the epic moves to the Research group in the tree
- Action: key `Enter`
- Timestamp: 2026-12-30T21:37:00.587700293Z
- Evidence: `action-log`, `screen-step-000014-after`, `screen-step-000014-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":80,\"y\":13,\"width\":40,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]First project grouped epic[-][::-]\\n\\n[#808080]ID:[-] EPI-01MB4E53FCXTXAY29SCFPWV9B7\\n[#808080]Kind:[-] [#00ffff]epic[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":13,\"width\":80,\"height\":26},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":120,\"height\":12},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]First project grouped epic[-][::-]\\n\\n[#808080]ID:[-] EPI-01MB4E53FCXTXAY29SCFPWV9B7\\n[#808080]Kind:[-] [#00ffff]epic[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `focus_control_id`: "" → "main.entities"
- State `page`: "group-form" → "main"
- State `state.mode`: "group-form" → "main"
- State `status.text`: " Tab/Backtab switch focus · Enter activate · Esc cancel " → " q quit · v diagnostics · o documents · Insert create · Delete d … ? all keys "
- State `text`: "f78a4bd95804176b09b4f3cafbe76805e0c5ec60456beef276401af4019c8f17" → "e3a1a099c14d9abb0b5630e4f463bdcf9ae6f81d69983ad2d744b8448ebb13a0"

### Step 15

- Expectation: Tree focus moves to the Research group header row and group.rename becomes available
- Action: key `Up`
- Timestamp: 2026-12-30T21:37:00.613782464Z
- Evidence: `action-log`, `screen-step-000015-after`, `screen-step-000015-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":true},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]First project grouped epic[-][::-]\\n\\n[#808080]ID:[-] EPI-01MB4E53FCXTXAY29SCFPWV9B7\\n[#808080]Kind:[-] [#00ffff]epic[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Ungrouped[-][::-]\\n\\n\\n[::b][#ffff00]Epics[-][::-]\\n- EPI-01MB4E53FCXTXAY29SCFPWV9B7 [#00ffff]First project grouped epic[-] [#ffff00][open[][-]\\n- EPI-01MB4E53FD3D9AJN22CDDZ5890 [#00ffff]First project ungrouped epic[-] [#00ffff][ready[][-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `text`: "e3a1a099c14d9abb0b5630e4f463bdcf9ae6f81d69983ad2d744b8448ebb13a0" → "22df2a647f3de51613e6dc7dc32814abef5e5e7a52d4c07ae855dac81663d701"

### Step 16

- Expectation: A rename form opens for the Research group
- Action: key `R`
- Timestamp: 2026-12-30T21:37:00.643297396Z
- Evidence: `action-log`, `screen-step-000016-after`, `screen-step-000016-before`

### Step 17

- Expectation: The Research group row is selected and group.rename becomes enabled
- Action: key `Up`
- Timestamp: 2026-12-30T21:37:00.664146273Z
- Evidence: `action-log`, `screen-step-000017-after`, `screen-step-000017-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":true},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Ungrouped[-][::-]\\n\\n\\n[::b][#ffff00]Epics[-][::-]\\n- EPI-01MB4E53FCXTXAY29SCFPWV9B7 [#00ffff]First project grouped epic[-] [#ffff00][open[][-]\\n- EPI-01MB4E53FD3D9AJN22CDDZ5890 [#00ffff]First project ungrouped epic[-] [#00ffff][ready[][-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Research[-][::-]\\n\\n[#808080]ID:[-] GRP-01MAS78VT52E8TG9SCFS27Z589\\n\\n[::b][#ffff00]Epics[-][::-]\\n[#808080]No epics in this group yet[-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `text`: "22df2a647f3de51613e6dc7dc32814abef5e5e7a52d4c07ae855dac81663d701" → "365f8ff604a333e0a14b40d1cd08fcdb2170cd65edf725b8011f254e77573cfe"

### Step 18

- Expectation: The Research group node becomes the current tree node and group.rename becomes enabled
- Action: click `main.entities`
- Timestamp: 2026-12-30T21:37:00.69502133Z
- Evidence: `action-log`, `screen-step-000018-after`, `screen-step-000018-before`

### Step 19

- Expectation: The Research group node is selected and group.rename becomes enabled
- Action: click `main.entities`
- Timestamp: 2026-12-30T21:37:00.723378342Z
- Evidence: `action-log`, `screen-step-000019-after`, `screen-step-000019-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Research[-][::-]\\n\\n[#808080]ID:[-] GRP-01MAS78VT52E8TG9SCFS27Z589\\n\\n[::b][#ffff00]Epics[-][::-]\\n[#808080]No epics in this group yet[-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][::-]\\n\\n[#808080]ID:[-] GRP-01MAS6YP4FM6KBJ39FZM1GR9T1\\n\\n[::b][#ffff00]Epics[-][::-]\\n[#808080]No epics in this group yet[-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]"
- State `text`: "365f8ff604a333e0a14b40d1cd08fcdb2170cd65edf725b8011f254e77573cfe" → "48696f6f914ac293b02b8ac3622e295527275c6cb50e4fb07d608c49cf2f0b66"

### Step 20

- Expectation: The rename group form opens with the current name Research
- Action: key `R`
- Timestamp: 2026-12-30T21:37:00.74211918Z
- Evidence: `action-log`, `screen-step-000020-after`, `screen-step-000020-before`
- State `bindings`: "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":true},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":true},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":true},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":true},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":true},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":true},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":true},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":true},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":true},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":true},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":true},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":true},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":true},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":true},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":true},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":true},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":true},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":true},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":true},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":true},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":true},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":true},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":true},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":true},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":true},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":true},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":true},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":true}]" → "[{\"id\":\"agent.open\",\"key\":\"A\",\"description\":\"agent for entity\",\"enabled\":false},{\"id\":\"agent.pick-work\",\"key\":\"W\",\"description\":\"agent for recommended work\",\"enabled\":false},{\"id\":\"agent.project\",\"key\":\"P\",\"description\":\"agent for project\",\"enabled\":false},{\"id\":\"application.quit\",\"key\":\"q\",\"description\":\"quit\",\"enabled\":false},{\"id\":\"diagnostics.open\",\"key\":\"v\",\"description\":\"diagnostics\",\"enabled\":false},{\"id\":\"document.list\",\"key\":\"o\",\"description\":\"documents\",\"enabled\":false},{\"id\":\"entity.create\",\"key\":\"Insert\",\"description\":\"create\",\"enabled\":false},{\"id\":\"entity.delete\",\"key\":\"Delete\",\"description\":\"delete\",\"enabled\":false},{\"id\":\"entity.dependencies\",\"key\":\"D\",\"description\":\"dependencies\",\"enabled\":false},{\"id\":\"entity.edit\",\"key\":\"Enter\",\"description\":\"edit\",\"enabled\":false},{\"id\":\"entity.move\",\"key\":\"m\",\"description\":\"move\",\"enabled\":false},{\"id\":\"entity.toggle-complete\",\"key\":\"x\",\"description\":\"complete/reopen\",\"enabled\":false},{\"id\":\"entity.trash\",\"key\":\"t\",\"description\":\"trash\",\"enabled\":false},{\"id\":\"group.assign\",\"key\":\"M\",\"description\":\"assign group\",\"enabled\":false},{\"id\":\"group.create\",\"key\":\"G\",\"description\":\"create group\",\"enabled\":false},{\"id\":\"group.rename\",\"key\":\"R\",\"description\":\"rename group\",\"enabled\":false},{\"id\":\"group.trash\",\"key\":\"T\",\"description\":\"deleted groups\",\"enabled\":false},{\"id\":\"help.open\",\"key\":\"?\",\"description\":\"help\",\"enabled\":false},{\"id\":\"layout.tree-narrower\",\"key\":\"[\",\"description\":\"shorter tree\",\"enabled\":false},{\"id\":\"layout.tree-wider\",\"key\":\"]\",\"description\":\"taller tree\",\"enabled\":false},{\"id\":\"logic.sources\",\"key\":\"l\",\"description\":\"logic sources\",\"enabled\":false},{\"id\":\"navigation.blocked\",\"key\":\"b\",\"description\":\"blocked\",\"enabled\":false},{\"id\":\"navigation.child\",\"key\":\"n\",\"description\":\"child\",\"enabled\":false},{\"id\":\"navigation.collapse\",\"key\":\"-/Ctrl+Left\",\"description\":\"collapse\",\"enabled\":false},{\"id\":\"navigation.dependency\",\"key\":\"d\",\"description\":\"dependency\",\"enabled\":false},{\"id\":\"navigation.expand\",\"key\":\"+/Ctrl+Right\",\"description\":\"expand\",\"enabled\":false},{\"id\":\"navigation.parent\",\"key\":\"u\",\"description\":\"parent\",\"enabled\":false},{\"id\":\"regression.list\",\"key\":\"g\",\"description\":\"regression plans\",\"enabled\":false},{\"id\":\"search.open\",\"key\":\"/\",\"description\":\"search\",\"enabled\":false},{\"id\":\"settings.open\",\"key\":\"s\",\"description\":\"settings\",\"enabled\":false},{\"id\":\"ux.resources\",\"key\":\"U\",\"description\":\"UX resources\",\"enabled\":false},{\"id\":\"work.ready\",\"key\":\"r\",\"description\":\"ready work\",\"enabled\":false}]"
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][::-]\\n\\n[#808080]ID:[-] GRP-01MAS6YP4FM6KBJ39FZM1GR9T1\\n\\n[::b][#ffff00]Epics[-][::-]\\n[#808080]No epics in this group yet[-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":true,\"style\":{\"role\":\"tree\",\"reverse\":true}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][::-]\\n\\n[#808080]ID:[-] GRP-01MAS6YP4FM6KBJ39FZM1GR9T1\\n\\n[::b][#ffff00]Epics[-][::-]\\n[#808080]No epics in this group yet[-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"
- State `focus_control_id`: "main.entities" → ""
- State `page`: "main" → "group-form"
- State `state.mode`: "main" → "group-form"
- State `status.text`: " q quit · v diagnostics · o documents · Insert create · Delete d … ? all keys " → " Tab/Backtab switch focus · Enter activate · Esc cancel "
- State `text`: "48696f6f914ac293b02b8ac3622e295527275c6cb50e4fb07d608c49cf2f0b66" → "78308b49f7b768eb2f197c763f173f4c6f2e2a5f771981ae7976faf0cad0a895"

### Step 21

- Expectation: The Name field shows Research renamed
- Action: text " renamed"
- Timestamp: 2026-12-30T21:37:00.768282153Z
- Evidence: `action-log`, `screen-step-000021-after`, `screen-step-000021-before`
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":76,\"y\":3,\"visible\":true}"
- State `text`: "78308b49f7b768eb2f197c763f173f4c6f2e2a5f771981ae7976faf0cad0a895" → "eb1863fc9375dbd27c0370968113dc191bc6453a681ae6f0c7543afcac406b5d"

### Step 22

- Expectation: Focus moves to the Save button
- Action: key `Tab`
- Timestamp: 2026-12-30T21:37:00.774603967Z
- Evidence: `action-log`, `screen-step-000022-after`, `screen-step-000022-before`
- State `cursor`: "{\"x\":76,\"y\":3,\"visible\":true}" → "{\"x\":-1,\"y\":-1,\"visible\":false}"
- State `text`: "eb1863fc9375dbd27c0370968113dc191bc6453a681ae6f0c7543afcac406b5d" → "9a5fefcbfb759a5fb0547649ade8d98ae9a0cf810a6c46f16bd2a78502eecee7"

### Step 23

- Expectation: The rename is saved and the tree shows the Research renamed group at 80x24
- Action: key `Enter`
- Timestamp: 2026-12-30T21:37:00.780486473Z
- Evidence: `action-log`, `screen-step-000023-after`, `screen-step-000023-before`
- State `status.level`: "info" → "error"
- State `status.text`: " Tab/Backtab switch focus · Enter activate · Esc cancel " → "Error: invalid epic group name: name exceeds 100 runes"
- State `text`: "9a5fefcbfb759a5fb0547649ade8d98ae9a0cf810a6c46f16bd2a78502eecee7" → "bfefe32ecc915a212ab7b6a7ccecc67002bda848ebfb0989654e21d9896b2f0e"

### Step 24

- Expectation: The session restarts and restores selection, group expansion, and entity content
- Action: invalid action
- Timestamp: 2026-12-30T21:37:00.788265913Z
- Evidence: `action-log`, `screen-step-000024-after`, `screen-step-000024-before`
- State `controls`: "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][::-]\\n\\n[#808080]ID:[-] GRP-01MAS6YP4FM6KBJ39FZM1GR9T1\\n\\n[::b][#ffff00]Epics[-][::-]\\n[#808080]No epics in this group yet[-]\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]" → "[{\"control_id\":\"main.dependencies\",\"label\":\"Dependencies\",\"value\":\"[::b][#ffff00]Depends on[-][::-]\\n\\n[::b][#ffff00]Blocks[-][::-]\\n\",\"role\":\"dependencies\",\"bounds\":{\"x\":53,\"y\":8,\"width\":27,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"dependencies\"}},{\"control_id\":\"main.details\",\"label\":\"Details\",\"value\":\"[::b][#00ffff]First project grouped epic[-][::-]\\n\\n[#808080]ID:[-] EPI-01MB4E53FCXTXAY29SCFPWV9B7\\n[#808080]Kind:[-] [#00ffff]epic[-]\\n[#808080]Priority:[-] 0\\n[#808080]State:[-] [#ffff00]open[-]\\n\\n\",\"role\":\"details\",\"bounds\":{\"x\":0,\"y\":8,\"width\":53,\"height\":15},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"details\"}},{\"control_id\":\"main.entities\",\"label\":\"Entities\",\"value\":\"EPI-01MB4E53FCXTXAY29SCFPWV9B7\",\"text\":\"tasking\\n[#00ffff]Research renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed renamed[-][#808080] · [-][#808080]0[-]\\n[#00ffff]Research[-][#808080] · [-][#808080]0[-]\\n[#808080]Ungrouped[-][#808080] · [-][#808080]2[-]\\n[#ffffff]First project grouped epic[-]\\n[#ffffff]First project story[-]\\n[#ffffff]First project task[-]\\n[#ffffff]First project ungrouped epic[-]\",\"role\":\"tree\",\"bounds\":{\"x\":0,\"y\":1,\"width\":80,\"height\":7},\"enabled\":true,\"visible\":true,\"focused\":false,\"style\":{\"role\":\"tree\"}}]"

### Step 25

- Expectation: The Research renamed branch expands showing the epic, story, and task
- Action: click `main.entities`
- Timestamp: 2026-12-30T21:37:00.79473113Z
- Evidence: `action-log`, `screen-step-000025-after`, `screen-step-000025-before`

### Step 26

- Expectation: The epic branch expands showing the story and the task
- Action: click `main.entities`
- Timestamp: 2026-12-30T21:37:00.80858108Z
- Evidence: `action-log`, `screen-step-000026-after`, `screen-step-000026-before`
- State `cursor`: "{\"x\":-1,\"y\":-1,\"visible\":false}" → "{\"x\":25,\"y\":3,\"visible\":true}"
- State `text`: "bfefe32ecc915a212ab7b6a7ccecc67002bda848ebfb0989654e21d9896b2f0e" → "37df815545d849a1af591cf3e39a67c1557817c4d193758eb20d1e3e8790f3b4"

## Findings

### help_unavailable_at_narrow_width-055574b9cf28

- Origin: rule
- Rule: `help_unavailable_at_narrow_width` (version 1)
- Category: usability
- Severity: medium
- Screen: `group-form`
- Expected: Help remains discoverable at narrow width
- Actual: No help affordance is visible or active
- Impact: Users cannot discover available actions
- Fingerprint: `055574b9cf289de582d9eacb432e95c3fbe7f0ca5cc90a367f258aba18b2d60b`
<!-- tasking-ux:fingerprint=055574b9cf289de582d9eacb432e95c3fbe7f0ca5cc90a367f258aba18b2d60b -->
- Evidence: `action-log`, `screen-step-000012-after`, `screen-step-000012-before`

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
- `service-events` (events): `events.jsonl`
