package logic

import "fmt"

func ValidateHookResult(point HookPoint, value Value) error {
	switch point.Result {
	case TypeString:
		text, ok := value.String()
		if !ok {
			return fmt.Errorf("%s: expected string result, got %s", point.Name, value.StringForm())
		}
		return validateAllowedHookValue(point, text)
	case TypeStringList:
		items, ok := value.Strings()
		if !ok {
			return fmt.Errorf("%s: expected list<string> result, got %s", point.Name, value.StringForm())
		}
		for _, item := range items {
			if err := validateAllowedHookValue(point, item); err != nil {
				return err
			}
		}
		return nil
	case TypeInt:
		if _, ok := value.Int(); !ok {
			return fmt.Errorf("%s: expected int result, got %s", point.Name, value.StringForm())
		}
	case TypeBool:
		if _, ok := value.Bool(); !ok {
			return fmt.Errorf("%s: expected bool result, got %s", point.Name, value.StringForm())
		}
	}
	return nil
}

func validateAllowedHookValue(point HookPoint, value string) error {
	if len(point.Allowed) == 0 {
		return nil
	}
	for _, allowed := range point.Allowed {
		if value == allowed {
			return nil
		}
	}
	return fmt.Errorf("%s: unexpected result %q", point.Name, value)
}

func HookValidationArgs(point HookPoint) []Value {
	args := make([]Value, len(point.Args))
	for index, arg := range point.Args {
		switch arg.Type {
		case TypeString:
			value := "TSK-1"
			switch arg.Name {
			case "parentID":
				value = "STO-1"
			case "dependencyID", "relatedID":
				value = "TSK-2"
			case "childKind":
				value = "task"
			case "title":
				value = "Title"
			}
			args[index] = Str(value)
		case TypeInt:
			args[index] = Int(1)
		case TypeBool:
			args[index] = Bool(true)
		case TypeStringList:
			args[index] = Strings()
		}
	}
	return args
}

func HookValidationEntities() map[string]HostEntity {
	return map[string]HostEntity{
		"EPI-1": {ID: "EPI-1", Kind: "epic", Children: []string{"STO-1"}},
		"STO-1": {ID: "STO-1", Kind: "story", ParentID: "EPI-1", Children: []string{"TSK-1", "TSK-2"}},
		"TSK-1": {ID: "TSK-1", Kind: "task", ParentID: "STO-1"},
		"TSK-2": {ID: "TSK-2", Kind: "task", ParentID: "STO-1"},
	}
}
