package logic

// HookNames lists the rule hook functions the host recognizes, in stable
// name order. A hook takes part in rule evaluation when a loaded layer
// defines it; otherwise the built-in Go rule applies, so the behavior never
// depends on the presence of an override. The EntityView rule methods call
// exactly these names through Engine.HasFunction.
var HookNames = []string{
	"completionClassRule",
	"dependencyClassRule",
	"entityIssueCodesRule",
	"moveClassRule",
	"parentAvailabilityRule",
	"parentClassRule",
	"parentForCreationRule",
	"readinessRule",
	"relationClassRule",
	"renameRule",
	"reopenRule",
}

// ActiveHooks returns the hook names defined by the given sources, sorted.
// The result is the effective hook set: a hook appears when any loaded
// layer defines it, regardless of which layer wins the name.
func ActiveHooks(sources []LayeredSource) []string {
	defined := make(map[string]bool)
	for _, source := range sources {
		for _, definition := range ScanDefinitions(source.Content) {
			defined[definition.Name] = true
		}
	}
	var active []string
	for _, name := range HookNames {
		if defined[name] {
			active = append(active, name)
		}
	}
	return active
}
