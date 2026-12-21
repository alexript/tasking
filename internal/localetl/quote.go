package localetl

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

func quoteSingle(value string) string {
	var out strings.Builder
	out.Grow(len(value) + 2)
	out.WriteByte('\'')
	for i := 0; i < len(value); i++ {
		if value[i] == '\'' {
			out.WriteString("''")
			continue
		}
		out.WriteByte(value[i])
	}
	out.WriteByte('\'')
	return out.String()
}

func quoteDouble(value string) string {
	var out strings.Builder
	out.Grow(len(value) + 2)
	out.WriteByte('"')
	for i := 0; i < len(value); i++ {
		switch c := value[i]; {
		case c == '\\':
			out.WriteString("\\\\")
		case c == '"':
			out.WriteString("\\\"")
		case c == '\n':
			out.WriteString("\\n")
		case c == '\r':
			out.WriteString("\\r")
		case c == '\t':
			out.WriteString("\\t")
		case c < 0x20 || c == 0x7f:
			out.WriteString("\\x")
			const digits = "0123456789abcdef"
			out.WriteByte(digits[c>>4])
			out.WriteByte(digits[c&0x0f])
		default:
			out.WriteByte(c)
		}
	}
	out.WriteByte('"')
	return out.String()
}

func quote(value string) string {
	if strings.ContainsAny(value, "\n\r") {
		return quoteDouble(value)
	}
	return quoteSingle(value)
}

var escapeRunes = map[byte]rune{
	'0': 0x00, 'a': 0x07, 'b': 0x08, 't': '\t', 'n': '\n', 'v': 0x0b,
	'f': 0x0c, 'r': '\r', 'e': 0x1b, ' ': ' ', '"': '"', '/': '/',
	'\\': '\\', 'N': 0x85, '_': 0xa0, 'L': 0x2028, 'P': 0x2029,
}

func unquote(literal string) (string, error) {
	if len(literal) < 2 {
		return "", errors.New("value is not a quoted scalar")
	}
	open, closing := literal[0], literal[len(literal)-1]
	if open != closing || (open != '\'' && open != '"') {
		return "", errors.New("value is not a quoted scalar")
	}
	inner := literal[1 : len(literal)-1]
	if open == '\'' {
		return unquoteSingle(inner)
	}
	return unquoteDouble(inner)
}

func unquoteSingle(inner string) (string, error) {
	var out strings.Builder
	out.Grow(len(inner))
	for i := 0; i < len(inner); i++ {
		if inner[i] != '\'' {
			out.WriteByte(inner[i])
			continue
		}
		if i+1 >= len(inner) || inner[i+1] != '\'' {
			return "", errors.New("unescaped single quote inside value")
		}
		out.WriteByte('\'')
		i++
	}
	return out.String(), nil
}

func unquoteDouble(inner string) (string, error) {
	var out strings.Builder
	out.Grow(len(inner))
	for i := 0; i < len(inner); i++ {
		if inner[i] != '\\' {
			out.WriteByte(inner[i])
			continue
		}
		if i+1 >= len(inner) {
			return "", errors.New("unterminated escape sequence")
		}
		marker := inner[i+1]
		if runeValue, ok := escapeRunes[marker]; ok {
			out.WriteRune(runeValue)
			i++
			continue
		}
		width := 0
		switch marker {
		case 'x':
			width = 2
		case 'u':
			width = 4
		case 'U':
			width = 8
		default:
			return "", fmt.Errorf("unknown escape sequence \\%c", marker)
		}
		start := i + 2
		if start+width > len(inner) {
			return "", fmt.Errorf("truncated escape sequence \\%c", marker)
		}
		digits := inner[start : start+width]
		code, err := strconv.ParseUint(digits, 16, 32)
		if err != nil {
			return "", fmt.Errorf("invalid escape sequence \\%c%s", marker, digits)
		}
		if !utf8.ValidRune(rune(code)) {
			return "", fmt.Errorf("escape sequence \\%c%s is not a valid rune", marker, digits)
		}
		out.WriteRune(rune(code))
		i = start + width - 1
	}
	return out.String(), nil
}
