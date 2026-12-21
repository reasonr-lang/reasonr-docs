package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// The cheat sheet is the compiler's (its tests parse every block of it): the
// documentation takes a copy of the release it describes, from a checkout
// at its tag (make deps). The specification is this repository's own
// (06-specification/rfc), its example models the compiler's.

const compiler = "github.com/reasonr-lang/reasonr-compiler"

var compilerDir = flag.String("compiler", ".deps/reasonr-compiler", "a checkout of the compiler at the release the documentation describes")

// copies maps the compiler's documents to their pages here.
var copies = map[string]string{
	"docs/cheatsheet.md": "02-language/cheatsheet.md",
}

// docsURL is this repository on GitHub: the compiler's documents link the
// specification there, and the copies link it relatively.
const docsURL = "https://github.com/reasonr-lang/reasonr-docs/blob/main/"

func cheatsheet() (map[string]string, error) {
	dir := *compilerDir
	out, err := exec.Command("git", "-C", dir, "describe", "--tags", "--exact-match").Output()
	if err != nil {
		return nil, fmt.Errorf("%s is not a checkout of a release of the compiler (make deps): %w", dir, err)
	}
	mod := struct{ Dir, Version string }{dir, strings.TrimSpace(string(out))}
	files := map[string]string{}
	for k, v := range copies {
		files[k] = v
	}
	pages := map[string]string{}
	for src, dst := range files {
		data, err := os.ReadFile(filepath.Join(mod.Dir, filepath.FromSlash(src)))
		if err != nil {
			return nil, err
		}
		note := fmt.Sprintf("<!-- Copied by cmd/refgen from %s %s, %s; do not edit. -->\n\n", compiler, mod.Version, src)
		pages[dst] = note + relink(string(data), src, dst, mod.Version, files)
	}
	return pages, nil
}

var mdLinkRE = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// relink rewrites the relative links of a copied page: a copied document's
// link goes to its copy here, any other one to the compiler's repository at
// the version.
func relink(text, src, dst, version string, files map[string]string) string {
	lines := strings.Split(text, "\n")
	fence := false
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		lines[i] = mdLinkRE.ReplaceAllStringFunc(l, func(m string) string {
			link := mdLinkRE.FindStringSubmatch(m)[1]
			if rest, ok := strings.CutPrefix(link, docsURL); ok {
				rel, _ := filepath.Rel(filepath.Dir(dst), rest)
				return "](" + filepath.ToSlash(rel) + ")"
			}
			if strings.Contains(link, "://") || strings.HasPrefix(link, "#") || strings.HasPrefix(link, "mailto:") {
				return m
			}
			p, anchor, _ := strings.Cut(link, "#")
			if anchor != "" {
				anchor = "#" + anchor
			}
			target := path.Clean(path.Join(path.Dir(src), p))
			if copy, ok := files[target]; ok {
				rel, _ := filepath.Rel(filepath.Dir(dst), copy)
				return "](" + filepath.ToSlash(rel) + anchor + ")"
			}
			kind := "blob"
			if !strings.Contains(path.Base(target), ".") {
				kind = "tree"
			}
			return fmt.Sprintf("](https://github.com/reasonr-lang/reasonr-compiler/%s/%s/%s%s)", kind, version, target, anchor)
		})
	}
	return strings.Join(lines, "\n")
}
