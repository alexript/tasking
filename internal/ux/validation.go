package ux

import (
	"fmt"
	"strings"
)

// requiredString reports whether a trimmed string is empty.
func requiredString(value string) bool {
	return strings.TrimSpace(value) == ""
}

// requiredError returns "<name> is required" when value is blank.
func requiredError(name, value string) error {
	if !requiredString(value) {
		return nil
	}
	return fmt.Errorf("%s is required", name)
}

// positiveError returns "<name> must be positive" for non-positive values.
func positiveError(name string, value int) error {
	if value > 0 {
		return nil
	}
	return fmt.Errorf("%s must be positive", name)
}

// exactVersionError returns "unsupported version %d" when a version does not
// match the single supported one.
func exactVersionError(value, supported int) error {
	if value == supported {
		return nil
	}
	return fmt.Errorf("unsupported version %d", value)
}

// minimumVersionError returns "unsupported version %d" when a version is
// below the oldest supported one.
func minimumVersionError(value, oldest int) error {
	if value >= oldest {
		return nil
	}
	return fmt.Errorf("unsupported version %d", value)
}

// supportedFieldVersionError returns "unsupported <name> <value>" when a
// named version field does not match the single supported version exactly.
func supportedFieldVersionError(name string, value, supported int) error {
	if value == supported {
		return nil
	}
	return fmt.Errorf("unsupported %s %d", name, value)
}

// blankMatcherError returns "<name> cannot be blank" when a non-empty matcher
// value consists solely of whitespace.
func blankMatcherError(name, value string) error {
	if value == "" || !requiredString(value) {
		return nil
	}
	return fmt.Errorf("%s cannot be blank", name)
}

// remember records key in seen and reports whether it was already present.
func remember[K comparable](seen map[K]struct{}, key K) bool {
	if _, ok := seen[key]; ok {
		return true
	}
	seen[key] = struct{}{}
	return false
}
