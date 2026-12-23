package localetl

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var ErrKeyExists = errors.New("key already exists")

type keyExistsError struct {
	key string
}

func (e keyExistsError) Error() string {
	return fmt.Sprintf("key %q already exists", e.key)
}

func (e keyExistsError) Unwrap() error {
	return ErrKeyExists
}

type lineKind int

const (
	lineEntry lineKind = iota
	lineBlank
	lineComment
	lineInvalid
)

type Line struct {
	kind   lineKind
	raw    string
	prefix string
	key    string
	sep    string
	lit    string
	value  string
}

type Document struct {
	lines []Line
	eol   bool
}

var keyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func Parse(data []byte) *Document {
	text := string(data)
	eol := strings.HasSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\n")
	var rawLines []string
	if text != "" || eol {
		rawLines = strings.Split(text, "\n")
	}
	document := &Document{eol: eol, lines: make([]Line, 0, len(rawLines))}
	for _, raw := range rawLines {
		document.lines = append(document.lines, parseLine(raw))
	}
	return document
}

func parseLine(raw string) Line {
	if strings.TrimSpace(raw) == "" {
		kind := lineBlank
		if strings.ContainsRune(raw, '\t') {
			kind = lineInvalid
		}
		return Line{kind: kind, raw: raw}
	}
	trimmed := strings.TrimLeft(raw, " ")
	indent := len(raw) - len(trimmed)
	if strings.HasPrefix(trimmed, "#") {
		return Line{kind: lineComment, raw: raw}
	}
	if strings.HasPrefix(raw, "\t") {
		return Line{kind: lineInvalid, raw: raw}
	}
	line, problem := parseEntry(raw, indent)
	if problem != "" {
		return Line{kind: lineInvalid, raw: raw}
	}
	return line
}

func parseEntry(raw string, indent int) (Line, string) {
	rest := raw[indent:]
	key, after, found := strings.Cut(rest, ":")
	if !found {
		return Line{}, "entry has no colon"
	}
	if !keyPattern.MatchString(key) {
		return Line{}, "invalid key"
	}
	trimmed := strings.TrimLeft(after, " ")
	sep := ":" + after[:len(after)-len(trimmed)]
	if trimmed == "" || (trimmed[0] != '\'' && trimmed[0] != '"') {
		return Line{}, "value is not a quoted scalar"
	}
	quote := trimmed[0]
	end := -1
	switch quote {
	case '\'':
		for i := 1; i < len(trimmed); i++ {
			if trimmed[i] != '\'' {
				continue
			}
			if i+1 < len(trimmed) && trimmed[i+1] == '\'' {
				i++
				continue
			}
			end = i
			break
		}
	case '"':
		for i := 1; i < len(trimmed); i++ {
			switch trimmed[i] {
			case '\\':
				i++
			case '"':
				end = i
			}
			if end >= 0 {
				break
			}
		}
	}
	if end < 0 {
		return Line{}, "unclosed quoted value"
	}
	tail := trimmed[end+1:]
	if strings.Trim(tail, " \r") != "" {
		return Line{}, "unexpected content after value"
	}
	literal := trimmed[:end+1]
	value, err := unquote(literal)
	if err != nil {
		return Line{}, err.Error()
	}
	return Line{
		kind:   lineEntry,
		raw:    raw,
		prefix: raw[:indent],
		key:    key,
		sep:    sep,
		lit:    literal,
		value:  value,
	}, ""
}

func (d *Document) find(key string) int {
	for i, line := range d.lines {
		if line.kind == lineEntry && line.key == key {
			return i
		}
	}
	return -1
}

func (d *Document) Keys() []string {
	keys := make([]string, 0, len(d.lines))
	for _, line := range d.lines {
		if line.kind == lineEntry {
			keys = append(keys, line.key)
		}
	}
	return keys
}

func (d *Document) Get(key string) (string, bool) {
	index := d.find(key)
	if index < 0 {
		return "", false
	}
	return d.lines[index].value, true
}

func (d *Document) Add(key, value string) error {
	if !keyPattern.MatchString(key) {
		return fmt.Errorf("invalid key %q", key)
	}
	if value == "" {
		return fmt.Errorf("value must not be empty")
	}
	if d.find(key) >= 0 {
		return keyExistsError{key: key}
	}
	line, problem := parseEntry(key+": "+quote(value), 0)
	if problem != "" {
		return fmt.Errorf("cannot encode entry: %s", problem)
	}
	last := -1
	for i, existing := range d.lines {
		if existing.kind == lineEntry {
			last = i
		}
	}
	position := last + 1
	d.lines = append(d.lines, Line{})
	copy(d.lines[position+1:], d.lines[position:])
	d.lines[position] = line
	return nil
}

func (d *Document) Update(key, value string) (bool, error) {
	if value == "" {
		return false, fmt.Errorf("value must not be empty")
	}
	index := d.find(key)
	if index < 0 {
		return false, fmt.Errorf("key %q does not exist", key)
	}
	line := d.lines[index]
	if line.value == value {
		return false, nil
	}
	line.lit = quote(value)
	line.value = value
	line.raw = line.prefix + line.key + line.sep + line.lit
	d.lines[index] = line
	return true, nil
}

func (d *Document) Delete(key string) (bool, error) {
	index := d.find(key)
	if index < 0 {
		return false, fmt.Errorf("key %q does not exist", key)
	}
	d.lines = append(d.lines[:index], d.lines[index+1:]...)
	return true, nil
}

func (d *Document) Rename(oldKey, newKey string) (bool, error) {
	if !keyPattern.MatchString(newKey) {
		return false, fmt.Errorf("invalid key %q", newKey)
	}
	if oldKey == newKey {
		return false, nil
	}
	index := d.find(oldKey)
	if index < 0 {
		return false, fmt.Errorf("key %q does not exist", oldKey)
	}
	if d.find(newKey) >= 0 {
		return false, fmt.Errorf("key %q already exists", newKey)
	}
	line := d.lines[index]
	line.key = newKey
	line.raw = line.prefix + line.key + line.sep + line.lit
	d.lines[index] = line
	return true, nil
}

func (d *Document) Serialize() string {
	parts := make([]string, len(d.lines))
	for i, line := range d.lines {
		parts[i] = line.raw
	}
	text := strings.Join(parts, "\n")
	if d.eol && len(d.lines) > 0 {
		text += "\n"
	}
	return text
}
