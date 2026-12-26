package logic

import (
	"embed"
	"io/fs"
	"path/filepath"
	"sort"
)

//go:embed builtin/*.lisp
var builtinFS embed.FS

// Source is one built-in logic source file.
type Source struct {
	Name    string
	Content string
}

// BuiltinSources returns the embedded built-in logic sources in
// deterministic name order.
func BuiltinSources() []Source {
	paths, err := fs.Glob(builtinFS, "builtin/*.lisp")
	if err != nil {
		panic(err)
	}
	sort.Strings(paths)
	sources := make([]Source, 0, len(paths))
	for _, path := range paths {
		data, err := builtinFS.ReadFile(path)
		if err != nil {
			panic(err)
		}
		sources = append(sources, Source{Name: filepath.Base(path), Content: string(data)})
	}
	return sources
}
