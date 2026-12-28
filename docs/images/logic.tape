Output "docs/images/logic.gif"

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
Type "export XDG_STATE_HOME=/tmp/tasking-logic-state XDG_CONFIG_HOME=/tmp/tasking-logic-config XDG_CONFIG_DIRS=/tmp/tasking-logic-config-system" Enter
Type "rm -rf /tmp/tasking-logic /tmp/tasking-logic-state /tmp/tasking-logic-config /tmp/tasking-logic-config-system && mkdir -p /tmp/tasking-logic && tasking init --root /tmp/tasking-logic" Enter
Type "printf 'schema_version: 1\ntheme: catppuccin-macchiato\n' > /tmp/tasking-logic/.tasking/config.yaml" Enter
Type "mkdir -p /tmp/tasking-logic/.tasking/logic /tmp/tasking-logic-config/tasking/logic" Enter
Type "printf '(defn readinessRule [id] \"ready\") ; active project hook\n' > /tmp/tasking-logic/.tasking/logic/rules.lisp" Enter
Type "printf '(defn broken [id]\n' > /tmp/tasking-logic/.tasking/logic/broken.lisp" Enter
Type "printf '(defn readinessRule [id] \"open\")\n' > /tmp/tasking-logic-config/tasking/logic/mine.lisp" Enter
Type "clear" Enter
Show

Type "tasking --root /tmp/tasking-logic --locale en-US" Enter
Sleep 12s

Type "l"
Sleep 2s
Enter
Sleep 3s
Type "o"
Sleep 2s
Enter
Sleep 2s
Escape
Sleep 1s
Type "x"
Sleep 2s
Type "p"
Sleep 1s
Type "d"
Sleep 1s
Type "n"
Sleep 1s
Type "N"
Sleep 1s
Escape
Sleep 1s
Escape
Sleep 2s

End
Sleep 1s
Enter
Sleep 3s
End
Ctrl+G
Sleep 1.5s
Type "1"
Sleep 1s
Enter
Sleep 1.5s
End
Type "g"
Sleep 2s
End
Type " // demo"
Sleep 2s
Ctrl+Z
Sleep 1.5s
Ctrl+Y
Sleep 1.5s
Ctrl+S
Sleep 4s
Ctrl+P
Sleep 1.5s
Type "rules"
Sleep 1.5s
Enter
Sleep 1s
Enter
Sleep 2s
Escape
Sleep 2s

Type "d"
Sleep 3s
Type "f"
Sleep 1.5s
Type "f"
Sleep 1.5s
Type "f"
Sleep 2s
Type "r"
Sleep 4s
Enter
Sleep 2s
Escape
Sleep 2s

Type "p"
Sleep 2s
Type "readinessRule"
Sleep 2s
Enter
Sleep 1s
Enter
Sleep 3s
Escape
Sleep 2s

Type "q"
Sleep 3s
