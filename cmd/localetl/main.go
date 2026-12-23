package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/localetl"
)

const usageText = `usage: localetl [--dir <path>] [--locale <code|all>] <command> [arguments]

commands:
  add <key> <value>      add a new key
  update <key> <value>   change the value of an existing key
  delete <key>           remove a key
  rename <old> <new>     rename a key keeping the value
  get <key>              print the value of a key
  list                   print the keys of the selected locales
  missing                print keys missing in some locales
  validate               check syntax, quoting and key parity

--locale selects one locale code or 'all' (default: all)
--dir points to internal/l10n/locales (default: detected from the working directory)
a value may contain \n for a newline
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(arguments []string, stdout, stderr io.Writer) int {
	dir, locale, positional, err := parseArguments(arguments)
	if err != nil {
		fmt.Fprintf(stderr, "localetl: %v\n", err)
		return 2
	}
	if len(positional) == 0 {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	store, err := openStore(dir)
	if err != nil {
		fmt.Fprintf(stderr, "localetl: %v\n", err)
		return 2
	}
	command, args := positional[0], positional[1:]
	switch command {
	case "add":
		if len(args) != 2 {
			return usageError(stderr, "add requires a key and a value")
		}
		return mutate(store, locale, stdout, stderr, func(document *localetl.Document) (string, bool, error) {
			if err := document.Add(args[0], expand(args[1])); err != nil {
				if (locale == "" || locale == "all") && errors.Is(err, localetl.ErrKeyExists) {
					return "skipped " + args[0], false, nil
				}
				return "", false, err
			}
			return "added " + args[0], true, nil
		})
	case "update":
		if len(args) != 2 {
			return usageError(stderr, "update requires a key and a value")
		}
		return mutate(store, locale, stdout, stderr, func(document *localetl.Document) (string, bool, error) {
			changed, err := document.Update(args[0], expand(args[1]))
			if err != nil {
				return "", false, err
			}
			if !changed {
				return "unchanged " + args[0], false, nil
			}
			return "updated " + args[0], true, nil
		})
	case "delete":
		if len(args) != 1 {
			return usageError(stderr, "delete requires a key")
		}
		return mutate(store, locale, stdout, stderr, func(document *localetl.Document) (string, bool, error) {
			if _, err := document.Delete(args[0]); err != nil {
				return "", false, err
			}
			return "removed " + args[0], true, nil
		})
	case "rename":
		if len(args) != 2 {
			return usageError(stderr, "rename requires an old and a new key")
		}
		return mutate(store, locale, stdout, stderr, func(document *localetl.Document) (string, bool, error) {
			if _, err := document.Rename(args[0], args[1]); err != nil {
				return "", false, err
			}
			return "renamed " + args[0] + " to " + args[1], true, nil
		})
	case "get":
		if len(args) != 1 {
			return usageError(stderr, "get requires a key")
		}
		return get(store, locale, args[0], stdout, stderr)
	case "list":
		if len(args) != 0 {
			return usageError(stderr, "list takes no arguments")
		}
		return list(store, locale, stdout, stderr)
	case "missing":
		if len(args) != 0 {
			return usageError(stderr, "missing takes no arguments")
		}
		return missing(store, stdout, stderr)
	case "validate":
		if len(args) != 0 {
			return usageError(stderr, "validate takes no arguments")
		}
		return validate(store, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "localetl: unknown command %q\n", command)
		fmt.Fprint(stderr, usageText)
		return 2
	}
}

type edit func(document *localetl.Document) (string, bool, error)

func mutate(store localetl.Store, locale string, stdout, stderr io.Writer, apply edit) int {
	locales, err := selectedLocales(store, locale)
	if err != nil {
		fmt.Fprintf(stderr, "localetl: %v\n", err)
		return 1
	}
	failed := false
	for _, name := range locales {
		document, err := store.Load(name)
		if err != nil {
			fmt.Fprintf(stderr, "localetl: %v\n", err)
			failed = true
			continue
		}
		message, changed, err := apply(document)
		if err != nil {
			fmt.Fprintf(stderr, "localetl: %s: %v\n", name, err)
			failed = true
			continue
		}
		if changed {
			changed, err = store.Save(name, document)
			if err != nil {
				fmt.Fprintf(stderr, "localetl: %v\n", err)
				failed = true
				continue
			}
		}
		if !changed {
			fmt.Fprintf(stdout, "%s: %s (unchanged)\n", name, message)
			continue
		}
		fmt.Fprintf(stdout, "%s: %s\n", name, message)
	}
	if failed {
		return 1
	}
	return 0
}

func get(store localetl.Store, locale, key string, stdout, stderr io.Writer) int {
	locales, err := selectedLocales(store, locale)
	if err != nil {
		fmt.Fprintf(stderr, "localetl: %v\n", err)
		return 1
	}
	failed := false
	for _, name := range locales {
		document, err := store.Load(name)
		if err != nil {
			fmt.Fprintf(stderr, "localetl: %v\n", err)
			failed = true
			continue
		}
		value, ok := document.Get(key)
		if !ok {
			fmt.Fprintf(stderr, "localetl: %s: key %q does not exist\n", name, key)
			failed = true
			continue
		}
		fmt.Fprintf(stdout, "%s: %s\n", name, value)
	}
	if failed {
		return 1
	}
	return 0
}

func list(store localetl.Store, locale string, stdout, stderr io.Writer) int {
	locales, err := selectedLocales(store, locale)
	if err != nil {
		fmt.Fprintf(stderr, "localetl: %v\n", err)
		return 1
	}
	keys := map[string]bool{}
	for _, name := range locales {
		document, err := store.Load(name)
		if err != nil {
			fmt.Fprintf(stderr, "localetl: %v\n", err)
			return 1
		}
		for _, key := range document.Keys() {
			keys[key] = true
		}
	}
	sorted := make([]string, 0, len(keys))
	for key := range keys {
		sorted = append(sorted, key)
	}
	sort.Strings(sorted)
	for _, key := range sorted {
		fmt.Fprintln(stdout, key)
	}
	return 0
}

func missing(store localetl.Store, stdout, stderr io.Writer) int {
	_, report, err := validateStore(store)
	if err != nil {
		fmt.Fprintf(stderr, "localetl: %v\n", err)
		return 1
	}
	total := 0
	for _, locale := range report.locales {
		keys := report.missing[locale]
		if len(keys) == 0 {
			continue
		}
		fmt.Fprintf(stdout, "%s: missing %s\n", locale, strings.Join(keys, " "))
		total += len(keys)
	}
	if total == 0 {
		fmt.Fprintln(stdout, "no missing keys")
	}
	return 0
}

func validate(store localetl.Store, stdout, stderr io.Writer) int {
	locales, report, err := validateStore(store)
	if err != nil {
		fmt.Fprintf(stderr, "localetl: %v\n", err)
		return 1
	}
	for _, issue := range report.issues {
		fmt.Fprintln(stdout, issue.String())
	}
	missingTotal := 0
	for _, locale := range locales {
		keys := report.missing[locale]
		if len(keys) == 0 {
			continue
		}
		fmt.Fprintf(stdout, "%s: missing keys: %s\n", locale, strings.Join(keys, ", "))
		missingTotal += len(keys)
	}
	if len(report.issues) == 0 && missingTotal == 0 {
		fmt.Fprintf(stdout, "OK: %d locales, %d keys each\n", len(locales), report.size)
		return 0
	}
	return 1
}

type validationReport struct {
	issues  []localetl.Issue
	missing map[string][]string
	locales []string
	size    int
}

func validateStore(store localetl.Store) ([]string, validationReport, error) {
	report, err := localetl.Validate(store)
	if err != nil {
		return nil, validationReport{}, err
	}
	locales, err := store.Locales()
	if err != nil {
		return nil, validationReport{}, err
	}
	size := -1
	single := true
	for _, locale := range locales {
		if document, err := store.Load(locale); err == nil {
			count := len(document.Keys())
			if size < 0 {
				size = count
			}
			if count != size {
				single = false
			}
		}
	}
	if !single {
		size = 0
	}
	return locales, validationReport{issues: report.Issues, missing: report.Missing, locales: locales, size: size}, nil
}

func selectedLocales(store localetl.Store, locale string) ([]string, error) {
	locales, err := store.Locales()
	if err != nil {
		return nil, err
	}
	if locale == "" || locale == "all" {
		return locales, nil
	}
	if !slices.Contains(locales, locale) {
		return nil, fmt.Errorf("unknown locale %q, available: %s, all", locale, strings.Join(locales, ", "))
	}
	return []string{locale}, nil
}

func openStore(dir string) (localetl.Store, error) {
	resolved, err := resolveDir(dir)
	if err != nil {
		return localetl.Store{}, err
	}
	return localetl.Store{Dir: resolved}, nil
}

func resolveDir(dir string) (string, error) {
	if dir != "" {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			return "", fmt.Errorf("locale directory %s is not accessible", dir)
		}
		return dir, nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("determine working directory: %w", err)
	}
	for candidate := cwd; ; candidate = filepath.Dir(candidate) {
		joined := filepath.Join(candidate, "internal", "l10n", "locales")
		if info, err := os.Stat(joined); err == nil && info.IsDir() {
			return joined, nil
		}
		parent := filepath.Dir(candidate)
		if parent == candidate {
			break
		}
	}
	return "", errors.New("cannot locate internal/l10n/locales, use --dir")
}

func parseArguments(arguments []string) (string, string, []string, error) {
	dir, locale := "", ""
	var positional []string
	for index := 0; index < len(arguments); index++ {
		argument := arguments[index]
		name, value, hasValue := strings.Cut(argument, "=")
		if !strings.HasPrefix(name, "-") {
			positional = append(positional, argument)
			continue
		}
		name = strings.TrimLeft(name, "-")
		if !hasValue {
			if name != "dir" && name != "locale" {
				positional = append(positional, argument)
				continue
			}
			if index+1 >= len(arguments) {
				return "", "", nil, fmt.Errorf("flag --%s requires a value", name)
			}
			index++
			value = arguments[index]
		}
		switch name {
		case "dir":
			dir = value
		case "locale":
			locale = value
		default:
			positional = append(positional, argument)
		}
	}
	return dir, locale, positional, nil
}

func expand(value string) string {
	return strings.ReplaceAll(value, `\n`, "\n")
}

func usageError(stderr io.Writer, message string) int {
	fmt.Fprintf(stderr, "localetl: %s\n", message)
	fmt.Fprint(stderr, usageText)
	return 2
}
