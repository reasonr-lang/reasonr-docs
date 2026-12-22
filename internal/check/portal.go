package check

import (
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/reasonr-lang/reasonr-docs/internal/md"
)

// Portal is the address of the documentation's portal (compiler plan
// 0063): every page of the repository is there at its PortalPath.
const Portal = "https://reasonr.dev/docs/"

var order = regexp.MustCompile(`^[0-9]+-`)

// PortalPath is the path of a page on the portal: the repository's path
// without the order prefixes of its folders and without .md, a folder's
// README its index — 02-language/aggregates.md is language/aggregates/,
// 08-guide/0-start/README.md guide/start/, README.md "".
func PortalPath(page string) string {
	dir, file := path.Split(page)
	var parts []string
	for _, p := range strings.Split(strings.Trim(dir, "/"), "/") {
		if p != "" {
			parts = append(parts, order.ReplaceAllString(p, ""))
		}
	}
	if name := strings.TrimSuffix(file, ".md"); name != "README" {
		parts = append(parts, order.ReplaceAllString(name, ""))
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "/") + "/"
}

// PortalLinks checks the links to the portal of the Markdown files under
// dir — another repository's, the skills that summarize the pages
// (compiler plan 0057, T7): each reaches a page of the site and, with an
// anchor, one of its headings.
func (s *Site) PortalLinks(dir string) ([]Problem, int, error) {
	pages := map[string]string{}
	for p := range s.Docs {
		pages[PortalPath(p)] = p
	}
	var out []Problem
	n := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipped[d.Name()] && p != dir {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".md") {
			return nil
		}
		doc, err := md.Read(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		for _, l := range doc.Links {
			if !strings.HasPrefix(l.Target, Portal) {
				continue
			}
			n++
			at, anchor, _ := strings.Cut(strings.TrimPrefix(l.Target, Portal), "#")
			if at != "" && !strings.HasSuffix(at, "/") {
				at += "/"
			}
			page, ok := pages[at]
			if !ok {
				out = append(out, Problem{rel, l.Line, "no page of the documentation at " + l.Target})
				continue
			}
			if anchor != "" && !s.Docs[page].Anchors()[anchor] {
				out = append(out, Problem{rel, l.Line, "no heading #" + anchor + " in " + page})
			}
		}
		return nil
	})
	return out, n, err
}
