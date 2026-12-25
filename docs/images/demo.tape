Output "docs/images/demo.gif"

Set Shell bash
Set FontSize 20
Set Width 1400
Set Height 940
Set LineHeight 1.2
Set Padding 24
Set TypingSpeed 30ms
Set CursorBlink false
Set PlaybackSpeed 2

Hide
Type "export XDG_STATE_HOME=/tmp/tasking-demo-state XDG_CONFIG_HOME=/tmp/tasking-demo-config XDG_CONFIG_DIRS=/tmp/tasking-demo-config-system" Enter
Type "rm -rf /tmp/tasking-demo /tmp/tasking-demo-state /tmp/tasking-demo-config /tmp/tasking-demo-config-system && mkdir -p /tmp/tasking-demo && tasking init --root /tmp/tasking-demo" Enter
Type "printf 'schema_version: 1\ntheme: catppuccin-macchiato\n' > /tmp/tasking-demo/.tasking/config.yaml" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: EPI-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: epic' 'title: Tasking' 'priority: 10' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo project' > /tmp/tasking-demo/.tasking/entities/EPI-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: STO-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: story' 'title: Projects' 'priority: 20' 'parent: EPI-01MACY2QCT8EDCNTD46XC9PNN5' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo story' > /tmp/tasking-demo/.tasking/entities/STO-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: TSK-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: task' 'title: Record the demo with a three-column entity tree' 'priority: 30' 'parent: STO-01MACY2QCT8EDCNTD46XC9PNN5' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo task' > /tmp/tasking-demo/.tasking/entities/TSK-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "clear" Enter
Show

Type "tasking --root /tmp/tasking-demo --locale en-US" Enter
Sleep 5s
Type "n"
Sleep 800ms
Type "n"
Sleep 1500ms
Type "u"
Sleep 500ms
Ctrl+Left
Sleep 1000ms
Ctrl+Right
Sleep 1000ms

Type "G"
Sleep 800ms
Type "Research"
Sleep 500ms
Tab
Enter
Sleep 1200ms
Type "R"
Sleep 800ms
Ctrl+U
Type "Delivery"
Sleep 500ms
Tab
Enter
Sleep 1200ms
Delete
Sleep 1200ms
Enter
Sleep 1200ms
Type "T"
Sleep 1200ms
Type "r"
Sleep 1000ms
Escape
Sleep 1000ms

Type "u"
Sleep 500ms
Type "M"
Sleep 800ms
Down
Sleep 800ms
Enter
Tab
Enter
Sleep 1500ms
Type "M"
Sleep 800ms
Up
Sleep 800ms
Enter
Tab
Enter
Sleep 1500ms

Type "r"
Sleep 2000ms
Escape
Sleep 1000ms

Type "/"
Sleep 1000ms
Type "Record"
Sleep 1000ms
Tab
Sleep 1000ms
Escape
Sleep 1000ms

Type "q"
Sleep 1500ms

Hide
Type "mkdir -p /tmp/tasking-demo/.tasking/ux/personas /tmp/tasking-demo/.tasking/ux/scenarios /tmp/tasking-demo/.agents/skills/ux-researcher" Enter
Type "printf '%s\n' 'id: researcher' 'version: 1' 'name: Researcher' 'description: Studies the interface through observable behavior' 'experience: Expert usability researcher' 'goals:' '  - Verify the checkout flow' > /tmp/tasking-demo/.tasking/ux/personas/researcher.yaml" Enter
Type "printf '%s\n' 'id: checkout' 'version: 1' 'goal: Finish the checkout flow' 'fixture:' '  version: 1' '  entities: []' 'success_criteria:' '  - id: c1' '    description: The order is confirmed' 'max_steps: 12' > /tmp/tasking-demo/.tasking/ux/scenarios/checkout.yaml" Enter
Type "printf '# Session loop\n\nStart, act, observe, finish.\n' > /tmp/tasking-demo/.agents/skills/ux-researcher/loop.md" Enter
Type "clear" Enter
Show

Type "tasking --root /tmp/tasking-demo --locale en-US" Enter
Sleep 3s

Type "U"
Sleep 2000ms
Type "checkout"
Sleep 1200ms
Backspace
Backspace
Backspace
Backspace
Backspace
Backspace
Backspace
Backspace
Sleep 1200ms
Enter
Sleep 2000ms
Ctrl+P
Sleep 2000ms
Escape
Sleep 1200ms
Escape
Sleep 1200ms
Escape
Sleep 1000ms

Type "s"
Sleep 2500ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Tab
Sleep 100ms
Sleep 1500ms
Shift+Tab
Sleep 200ms
Shift+Tab
Sleep 200ms
Enter
Sleep 500ms
Enter
Sleep 1500ms
Escape
Sleep 500ms
Escape
Sleep 1000ms

Type "?"
Sleep 2000ms
Type "q"
Sleep 1500ms

Hide
Type "clear" Enter
Show
Type "tasking --root /tmp/tasking-demo --locale en-US" Enter
Sleep 3s
Type "n"
Sleep 500ms
Type "n"
Sleep 500ms
Type "g"
Sleep 1200ms
Insert
Sleep 1200ms
Type "Checkout regression"
Sleep 500ms
Tab
Sleep 300ms
Type "Release checks"
Sleep 500ms
Tab
Sleep 300ms
Tab
Sleep 300ms
Tab
Sleep 800ms
Type "n"
Sleep 1000ms
Ctrl+D
Sleep 1000ms
Ctrl+Up
Sleep 1500ms
Ctrl+P
Sleep 1800ms
Escape
Sleep 800ms
Tab
Sleep 300ms
Tab
Sleep 300ms
Tab
Sleep 300ms
Enter
Sleep 1800ms
Enter
Sleep 1000ms
Type "r"
Sleep 1200ms
Type "n"
Sleep 1500ms
Ctrl+S
Sleep 1800ms
Type "h"
Sleep 1500ms
Enter
Sleep 2000ms
Escape
Sleep 800ms
Escape
Sleep 800ms
Escape
Sleep 800ms
Escape
Sleep 800ms
Type "q"
Sleep 1200ms
