package tui

import "github.com/alecthomas/chroma/v2"

var zygomysLexer = chroma.MustNewLexer(&chroma.Config{Name: "Zygomys"}, zygomysRules)

func zygomysRules() chroma.Rules {
	return chroma.Rules{
		"root": {
			{Pattern: `\s+`, Type: chroma.TextWhitespace},
			{Pattern: `//[^\n]*`, Type: chroma.CommentSingle},
			{Pattern: `/\*[\s\S]*?\*/`, Type: chroma.CommentMultiline},
			{Pattern: `"(?:\\[^\n]|[^"\\\n])*"`, Type: chroma.LiteralString},
			{Pattern: `"(?:\\[^\n]|[^"\\\n])*\\?`, Type: chroma.LiteralString},
			{Pattern: "`[^`]*`", Type: chroma.LiteralString},
			{Pattern: "`[^`]*", Type: chroma.LiteralString},
			{Pattern: `[-+]?(?:0[xX][0-9a-fA-F]+|(?:\d+\.\d*|\.\d+|\d+)(?:[eE][-+]?\d+)?)`, Type: chroma.LiteralNumber},
			{Pattern: chroma.Words("", `\b`, "defn", "defmac", "def", "cond", "fn", "quote", "quasiquote", "unquote", "unquote-splicing", "let", "loop", "recur"), Type: chroma.Keyword},
			{Pattern: chroma.Words("", `\b`, "true", "false", "nil"), Type: chroma.KeywordConstant},
			{Pattern: chroma.Words("", `\b`, "and", "or", "not"), Type: chroma.NameBuiltin},
			{Pattern: `[()\[\]{}]`, Type: chroma.Punctuation},
			{Pattern: `[-+*/%=<>!&|^~':,;]`, Type: chroma.Operator},
			{Pattern: `[^\s()\[\]{}"` + "`" + `;,'\\]+`, Type: chroma.NameOther},
			{Pattern: `.`, Type: chroma.Text},
		},
	}
}
