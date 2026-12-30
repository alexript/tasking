Output "docs/images/entity-lifecycle.gif"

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
Type "export XDG_STATE_HOME=/tmp/tasking-lc-state XDG_CONFIG_HOME=/tmp/tasking-lc-config XDG_CONFIG_DIRS=/tmp/tasking-lc-config-system" Enter
Type "unset NO_COLOR" Enter
Type "rm -rf /tmp/tasking-lc /tmp/tasking-lc-state /tmp/tasking-lc-config /tmp/tasking-lc-config-system && mkdir -p /tmp/tasking-lc && tasking init --root /tmp/tasking-lc" Enter
Type "printf 'schema_version: 1\ntheme: catppuccin-macchiato\n' > /tmp/tasking-lc/.tasking/config.yaml" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: EPI-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: epic' 'title: Tasking' 'priority: 10' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo project' > /tmp/tasking-lc/.tasking/entities/EPI-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "printf '%s\n' '---' 'schema: 1' 'id: STO-01MACY2QCT8EDCNTD46XC9PNN5' 'kind: story' 'title: Projects' 'priority: 20' 'parent: EPI-01MACY2QCT8EDCNTD46XC9PNN5' 'created_at: 2026-01-01T00:00:00Z' 'updated_at: 2026-01-01T00:00:00Z' 'completed_at: null' 'reopened_at: null' 'deleted_at: null' '---' '' 'Demo story' > /tmp/tasking-lc/.tasking/entities/STO-01MACY2QCT8EDCNTD46XC9PNN5.md" Enter
Type "clear" Enter
Show

Type "tasking --root /tmp/tasking-lc --locale en-US" Enter
Sleep 12s

Insert
Sleep 2s
Down
Sleep 1.5s
Enter
Sleep 1s
Tab
Sleep 800ms
Type "Verify the checkout flow"
Sleep 800ms
Tab
Sleep 800ms
Type "Cover the payment paths"
Sleep 800ms
Tab
Sleep 600ms
Tab
Sleep 600ms
Tab
Sleep 800ms
Enter
Sleep 2.5s

Type "G"
Sleep 1.2s
Type "Research"
Sleep 600ms
Tab
Sleep 600ms
Enter
Sleep 1.8s

Type "R"
Sleep 1.2s
Ctrl+U
Type "Delivery"
Sleep 600ms
Tab
Sleep 600ms
Enter
Sleep 1.8s

Down
Sleep 900ms
Down
Sleep 900ms

Type "M"
Sleep 1.2s
Down
Sleep 900ms
Enter
Sleep 600ms
Tab
Sleep 600ms
Enter
Sleep 2s

Type "n"
Sleep 1s
Type "n"
Sleep 1s

Delete
Sleep 1.8s
Enter
Sleep 1.8s

Type "t"
Sleep 2.5s
Type "r"
Sleep 1.8s
Escape
Sleep 1.8s

Type "q"
Sleep 3s
