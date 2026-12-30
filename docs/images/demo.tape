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
Type "unset NO_COLOR" Enter
Type "rm -rf /tmp/tasking-demo /tmp/tasking-demo-state /tmp/tasking-demo-config /tmp/tasking-demo-config-system && mkdir -p /tmp/tasking-demo && tasking init --root /tmp/tasking-demo" Enter
Type "printf 'schema_version: 1\ntheme: catppuccin-macchiato\n' > /tmp/tasking-demo/.tasking/config.yaml" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: EPI-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: epic' 'title: Tasking' 'priority: 10' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo project' > /tmp/tasking-demo/.tasking/entities/EPI-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: STO-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: story' 'title: Projects' 'priority: 20' 'parent: EPI-01MACY2QCT8EDCNTD46XC9PNN5' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo story' > /tmp/tasking-demo/.tasking/entities/STO-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: TSK-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: task' 'title: Record the demo with a three-column entity tree' 'priority: 30' 'parent: STO-01MACY2QCT8EDCNTD46XC9PNN5' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo task' > /tmp/tasking-demo/.tasking/entities/TSK-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "clear" Enter
Show

Type "tasking --root /tmp/tasking-demo --locale en-US" Enter
Sleep 14s

Type "n"
Sleep 4s
Type "n"
Sleep 4s
Type "u"
Sleep 4s
Type "Space"
Sleep 4s
Type "Space"
Sleep 4s

Insert
Sleep 2s
Tab
Sleep 1s
Type "Write the quick-start guide"
Sleep 1s
Tab
Sleep 1s
Type "Draft the first-run section"
Sleep 1s
Tab
Sleep 800ms
Tab
Sleep 800ms
Tab
Sleep 1s
Enter
Sleep 3s

Type "r"
Sleep 10s
Escape
Sleep 2s

Type "q"
Sleep 4s
