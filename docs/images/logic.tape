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
Type "unset NO_COLOR" Enter
Type "rm -rf /tmp/tasking-logic /tmp/tasking-logic-state /tmp/tasking-logic-config /tmp/tasking-logic-config-system && mkdir -p /tmp/tasking-logic && tasking init --root /tmp/tasking-logic" Enter
Type "printf 'schema_version: 1\ntheme: catppuccin-macchiato\n' > /tmp/tasking-logic/.tasking/config.yaml" Enter
Type "mkdir -p /tmp/tasking-logic/.tasking/logic /tmp/tasking-logic-config/tasking/logic" Enter
Type "printf '286465666e2072656164696e65737352756c65205b69645d202272656164792229202f2f206163746976652070726f6a65637420686f6f6b0a' | xxd -r -p > /tmp/tasking-logic/.tasking/logic/rules.lisp" Enter
Type "printf '286465666e2062726f6b656e205b69645d0a' | xxd -r -p > /tmp/tasking-logic/.tasking/logic/broken.lisp" Enter
Type "printf '286465666e2072656164696e65737352756c65205b69645d20226f70656e22290a' | xxd -r -p > /tmp/tasking-logic-config/tasking/logic/mine.lisp" Enter
Type "printf '286465666e207363726174636852756c65205b69645d2022726561647922290a' | xxd -r -p > /tmp/tasking-logic-config/tasking/logic/scratch.lisp" Enter
Type "clear" Enter
Show

Type "tasking --root /tmp/tasking-logic --locale en-US" Enter
Sleep 12s

Type "l"
Sleep 2s

Down
Down
Down
Down
Down
Down
Down
Down
Sleep 1s
Type "R"
Sleep 2s
Ctrl+U
Sleep 1s
Type "renamed-rule"
Sleep 1.5s
Enter
Sleep 1s
Enter
Sleep 2s
Tab
Sleep 1s
Enter
Sleep 3s

Type "D"
Sleep 2s
Escape
Sleep 1.5s
Type "D"
Sleep 2s
Tab
Sleep 1s
Enter
Sleep 3s

Escape
Sleep 1.5s
Type "l"
Sleep 2s
Enter
Sleep 3s
Type "p"
Sleep 2s
Ctrl+Alt+Left
Sleep 1.5s
Ctrl+Alt+Right
Sleep 1.5s
Escape
Sleep 1s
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
Type "C"
Sleep 2s
Escape
Sleep 1s
Escape
Sleep 2s

Down
Down
Down
Down
Down
Down
Down
Down
Down
Down
Down
Down
Sleep 1s
Enter
Sleep 3s
Ctrl+E
Ctrl+G
Sleep 1.5s
Type "1"
Sleep 1s
Enter
Sleep 1.5s
Ctrl+E
Type " // demo"
Sleep 2s
Ctrl+Z
Sleep 1.5s
Ctrl+Y
Sleep 1.5s
Ctrl+S
Sleep 4s
Type " // save all"
Sleep 1.5s
Ctrl+Shift+S
Sleep 4s
Tab
Sleep 1s
Shift+Tab
Sleep 1s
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
