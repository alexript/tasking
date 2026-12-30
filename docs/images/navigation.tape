Output "docs/images/navigation.gif"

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
Type "export XDG_STATE_HOME=/tmp/tasking-nav-state XDG_CONFIG_HOME=/tmp/tasking-nav-config XDG_CONFIG_DIRS=/tmp/tasking-nav-config-system" Enter
Type "unset NO_COLOR" Enter
Type "rm -rf /tmp/tasking-nav /tmp/tasking-nav-state /tmp/tasking-nav-config /tmp/tasking-nav-config-system && mkdir -p /tmp/tasking-nav && tasking init --root /tmp/tasking-nav" Enter
Type "printf 'schema_version: 1\ntheme: catppuccin-macchiato\n' > /tmp/tasking-nav/.tasking/config.yaml" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: EPI-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: epic' 'title: Tasking' 'priority: 10' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo project' > /tmp/tasking-nav/.tasking/entities/EPI-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: STO-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: story' 'title: Projects' 'priority: 20' 'parent: EPI-01MACY2QCT8EDCNTD46XC9PNN5' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo story' > /tmp/tasking-nav/.tasking/entities/STO-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: TSK-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: task' 'title: Record the demo with a three-column entity tree' 'priority: 30' 'parent: STO-01MACY2QCT8EDCNTD46XC9PNN5' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo task' > /tmp/tasking-nav/.tasking/entities/TSK-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "clear" Enter
Show

Type "tasking --root /tmp/tasking-nav --locale en-US" Enter
Sleep 12s

Type "n"
Sleep 3s
Type "n"
Sleep 3s
Type "u"
Sleep 3s
Type "Space"
Sleep 3s
Type "Space"
Sleep 3s
Ctrl+Left
Sleep 2.5s
Ctrl+Right
Sleep 2.5s

Type "r"
Sleep 8s
Tab
Sleep 4s
Shift+Tab
Sleep 3s
Escape
Sleep 2s

Type "?"
Sleep 8s
Type "q"
Sleep 2s

Type "q"
Sleep 3s
