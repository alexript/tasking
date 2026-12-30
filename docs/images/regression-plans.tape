Output "docs/images/regression-plans.gif"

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
Type "export XDG_STATE_HOME=/tmp/tasking-reg-state XDG_CONFIG_HOME=/tmp/tasking-reg-config XDG_CONFIG_DIRS=/tmp/tasking-reg-config-system" Enter
Type "unset NO_COLOR" Enter
Type "rm -rf /tmp/tasking-reg /tmp/tasking-reg-state /tmp/tasking-reg-config /tmp/tasking-reg-config-system && mkdir -p /tmp/tasking-reg && tasking init --root /tmp/tasking-reg" Enter
Type "printf 'schema_version: 1\ntheme: catppuccin-macchiato\n' > /tmp/tasking-reg/.tasking/config.yaml" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: EPI-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: epic' 'title: Tasking' 'priority: 10' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo project' > /tmp/tasking-reg/.tasking/entities/EPI-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: STO-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: story' 'title: Projects' 'priority: 20' 'parent: EPI-01MACY2QCT8EDCNTD46XC9PNN5' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo story' > /tmp/tasking-reg/.tasking/entities/STO-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: TSK-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: task' 'title: Record the demo with a three-column entity tree' 'priority: 30' 'parent: STO-01MACY2QCT8EDCNTD46XC9PNN5' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo task' > /tmp/tasking-reg/.tasking/entities/TSK-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "mkdir -p /tmp/tasking-reg/.tasking/ux/personas /tmp/tasking-reg/.tasking/ux/scenarios /tmp/tasking-reg/.agents/skills/ux-researcher" Enter
Type "printf '%s\n' 'id: researcher' 'version: 1' 'name: Researcher' 'description: Studies the interface through observable behavior' 'experience: Expert usability researcher' 'goals:' '  - Verify the checkout flow' > /tmp/tasking-reg/.tasking/ux/personas/researcher.yaml" Enter
Type "printf '%s\n' 'id: checkout' 'version: 1' 'goal: Finish the checkout flow' 'fixture:' '  version: 1' '  entities: []' 'success_criteria:' '  - id: c1' '    description: The order is confirmed' 'max_steps: 12' > /tmp/tasking-reg/.tasking/ux/scenarios/checkout.yaml" Enter
Type "printf '# Session loop\n\nStart, act, observe, finish.\n' > /tmp/tasking-reg/.agents/skills/ux-researcher/loop.md" Enter
Type "clear" Enter
Show

Type "tasking --root /tmp/tasking-reg --locale en-US" Enter
Sleep 12s

Type "n"
Sleep 1500ms
Type "n"
Sleep 1500ms
Type "g"
Sleep 2000ms
Insert
Sleep 1500ms
Type "Checkout regression"
Sleep 600ms
Tab
Sleep 400ms
Type "Release checks"
Sleep 600ms
Tab
Sleep 400ms
Tab
Sleep 400ms
Tab
Sleep 600ms
Type "n"
Sleep 1200ms
Ctrl+D
Sleep 1200ms
Ctrl+Up
Sleep 1500ms
Ctrl+P
Sleep 2000ms
Escape
Sleep 1000ms
Tab
Sleep 400ms
Tab
Sleep 400ms
Tab
Sleep 600ms
Enter
Sleep 2000ms
Enter
Sleep 1500ms
Type "r"
Sleep 1500ms
Type "n"
Sleep 1800ms
Ctrl+S
Sleep 2000ms
Type "h"
Sleep 1800ms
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
Sleep 4000ms
