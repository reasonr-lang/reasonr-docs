package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// catalog is the standard catalog of primitives from the compiler's
// declarations (internal/std/ui.rr at the release): each primitive with its
// documentation and declaration, by the catalog's groups, and the default
// primitives of the types.
func catalog() (string, error) {
	src := filepath.Join(*compilerDir, "internal", "std", "ui.rr")
	data, err := os.ReadFile(src)
	if err != nil {
		return "", fmt.Errorf("%w (make deps)", err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	var b strings.Builder
	b.WriteString("# The standard catalog\n\n" + generated)
	b.WriteString("Every primitive of the standard catalog, as the compiler declares it (`internal/std/ui.rr`); every module includes it. [Primitives](primitives.md) explains how a declaration reads and how a project adds its own.\n")
	var doc []string
	defaults := false
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		switch {
		case strings.HasPrefix(l, "# ") && i > 2 && strings.TrimSpace(lines[i-1]) == "":
			if defaults {
				b.WriteString("```\n")
			}
			defaults = strings.HasPrefix(l, "# Default")
			fmt.Fprintf(&b, "\n## %s\n\n", strings.TrimPrefix(l, "# "))
			if defaults {
				b.WriteString("```rr skip\n")
			}
			doc = nil
		case strings.HasPrefix(l, "## "):
			doc = append(doc, strings.TrimPrefix(l, "## "))
		case strings.HasPrefix(l, "primitive "):
			decl := []string{l}
			for i+1 < len(lines) && (strings.HasPrefix(lines[i+1], " ") || strings.HasPrefix(lines[i+1], ")")) {
				i++
				decl = append(decl, lines[i])
			}
			fmt.Fprintf(&b, "### %s\n\n", primitiveName(l))
			if len(doc) > 0 {
				text := strings.Join(doc, " ")
				if !strings.HasSuffix(text, ".") {
					text += "."
				}
				b.WriteString(text + "\n\n")
			}
			b.WriteString("```rr skip\n" + strings.Join(decl, "\n") + "\n```\n\n")
			doc = nil
		case strings.HasPrefix(l, "default("):
			b.WriteString(l + "\n")
		}
	}
	if defaults {
		b.WriteString("```\n")
	}
	return strings.ReplaceAll(b.String(), "\n\n\n", "\n\n"), nil
}

var primitiveRE = regexp.MustCompile(`^primitive (\w+)`)

func primitiveName(l string) string { return primitiveRE.FindStringSubmatch(l)[1] }
