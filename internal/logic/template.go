package logic

import "strings"

// HookTemplate renders a starter logic source with one stub per hook point,
// generated from the hook point manifest. Every stub is commented out: the
// file loads as a no-op catalog, and the user uncommentes the rule to
// override — an active stub would already replace the built-in rule. The
// output is deterministic (stable manifest name order) and safe to version.
func HookTemplate() string {
	var b strings.Builder
	b.WriteString("// Logic rules starter: one stub per hook point, generated from the host reference.\n")
	b.WriteString("// Uncomment the rule you want to override; a hook defined here replaces the\n")
	b.WriteString("// built-in Go rule until it is removed again. Permitted results are listed\n")
	b.WriteString("// above each stub.\n\n")
	for _, hook := range HostHookPoints() {
		b.WriteString("// " + hook.Signature() + "\n")
		if len(hook.Allowed) > 0 {
			b.WriteString("// Permitted results: " + quoteList(hook.Allowed) + ".\n")
		}
		b.WriteString(commentLines(hook.Example))
		b.WriteString("\n")
	}
	return b.String()
}

// commentLines prefixes every line of the given source with the dialect's
// comment marker so the rendered stub stays inert until uncommented.
func commentLines(source string) string {
	lines := strings.Split(strings.TrimRight(source, "\n"), "\n")
	for index, line := range lines {
		if strings.TrimSpace(line) == "" {
			lines[index] = "//"
			continue
		}
		lines[index] = "// " + line
	}
	return strings.Join(lines, "\n") + "\n"
}
