package logic

import (
	"sort"
	"strings"
)

// definitionKinds lists the top-level definition forms of the logic
// dialect. Macros matter here too: a macro defined by a layer changes what
// later sources mean during load.
var definitionKinds = map[string]bool{"defn": true, "def": true, "defmac": true}

// Definition describes one top-level definition form of the logic dialect
// found in a source file.
type Definition struct {
	Kind string `json:"kind"` // "defn", "def", or "defmac"
	Name string `json:"name"`
	Line int    `json:"line"` // 1-based line of the opening parenthesis
}

// ScanDefinitions extracts the top-level definitions of one source in
// source order. Both comment styles of the dialect (`;` and `//`) and string
// literals are honored, so commented-out or quoted forms never count.
// Definitions produced by macros are invisible to the scanner: it sees
// source text, not the expanded environment.
func ScanDefinitions(content string) []Definition {
	tokens := scanTokens(content)
	var definitions []Definition
	depth := 0
	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		switch token.text {
		case "(":
			depth++
			if depth == 1 && index+2 < len(tokens) && definitionKinds[tokens[index+1].text] && isSymbolToken(tokens[index+2]) {
				definitions = append(definitions, Definition{Kind: tokens[index+1].text, Name: tokens[index+2].text, Line: token.line})
			}
		case ")":
			if depth > 0 {
				depth--
			}
		}
	}
	return definitions
}

// SortedDefinitions returns the definitions sorted by name, sharing the
// order the diagnostics and search views use.
func SortedDefinitions(definitions []Definition) []Definition {
	sorted := append([]Definition(nil), definitions...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Name != sorted[j].Name {
			return sorted[i].Name < sorted[j].Name
		}
		return sorted[i].Line < sorted[j].Line
	})
	return sorted
}

type sourceToken struct {
	text string
	line int
}

// scanTokens splits the source into bare tokens, dropping both comment
// styles and the content of string literals. Brackets are tokens of their
// own; every other run of non-delimiter characters is one symbol token.
func scanTokens(content string) []sourceToken {
	var tokens []sourceToken
	var current strings.Builder
	line := 1
	flush := func() {
		if current.Len() > 0 {
			tokens = append(tokens, sourceToken{text: current.String(), line: line})
			current.Reset()
		}
	}
	runes := []rune(content)
	for index := 0; index < len(runes); index++ {
		char := runes[index]
		switch {
		case char == '\n':
			flush()
			line++
		case char == ';':
			flush()
			for index < len(runes) && runes[index] != '\n' {
				index++
			}
			index--
		case char == '/' && index+1 < len(runes) && runes[index+1] == '/':
			flush()
			for index < len(runes) && runes[index] != '\n' {
				index++
			}
			index--
		case char == '"':
			flush()
			index++
			for index < len(runes) {
				if runes[index] == '\\' && index+1 < len(runes) {
					if runes[index+1] == '\n' {
						line++
					}
					index += 2
					continue
				}
				if runes[index] == '\n' {
					line++
				}
				if runes[index] == '"' {
					break
				}
				index++
			}
		case char == ' ' || char == '\t' || char == '\r':
			flush()
		case char == '(' || char == ')' || char == '[' || char == ']':
			flush()
			tokens = append(tokens, sourceToken{text: string(char), line: line})
		default:
			current.WriteRune(char)
		}
	}
	flush()
	return tokens
}

// isSymbolToken reports whether the token can be a definition name: a bare
// symbol, not a bracket or a literal.
func isSymbolToken(token sourceToken) bool {
	if token.text == "" {
		return false
	}
	switch token.text {
	case "(", ")", "[", "]":
		return false
	}
	return true
}
