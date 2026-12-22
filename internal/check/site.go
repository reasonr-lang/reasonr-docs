// Package check holds the documentation's checks: the links and the pages
// nothing links to, the samples, a translation's freshness and terms,
// the pilot's excerpts of its model.
package check

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/reasonr-lang/reasonr-docs/internal/md"
)

// Problem is a finding at a line of a page.
type Problem struct {
	Path string
	Line int
	Msg  string
}

func (p Problem) String() string { return fmt.Sprintf("%s:%d: %s", p.Path, p.Line, p.Msg) }

// Site is a documentation repository's pages by their path from its root.
type Site struct {
	Root string
	Docs map[string]*md.Doc
}

// skipped are the directories that hold no pages.
var skipped = map[string]bool{".git": true, ".deps": true, "node_modules": true, "testdata": true, ".github": true}

// Load reads every page under root.
func Load(root string) (*Site, error) {
	s := &Site{Root: root, Docs: map[string]*md.Doc{}}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if skipped[d.Name()] && p != root {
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
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		doc.Path = rel
		s.Docs[rel] = doc
		return nil
	})
	return s, err
}

// Paths are the pages' paths in order.
func (s *Site) Paths() []string {
	out := make([]string, 0, len(s.Docs))
	for p := range s.Docs {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// target resolves a relative link of the page at from: the path in the
// repository and the anchor. ok is false for an absolute address.
func target(from, link string) (p, anchor string, ok bool) {
	if u, err := url.Parse(link); err != nil || u.Scheme != "" || strings.HasPrefix(link, "//") {
		return "", "", false
	}
	p, anchor, _ = strings.Cut(link, "#")
	if p == "" {
		return from, anchor, true
	}
	if q, err := url.PathUnescape(p); err == nil {
		p = q
	}
	return path.Clean(path.Join(path.Dir(from), p)), anchor, true
}

// Links checks that every relative link reaches a file of the repository
// and, for a page, one of its headings.
func (s *Site) Links() []Problem {
	var out []Problem
	for _, p := range s.Paths() {
		d := s.Docs[p]
		for _, l := range d.Links {
			t, anchor, ok := target(p, l.Target)
			if !ok {
				continue
			}
			if strings.HasPrefix(t, "../") {
				out = append(out, Problem{p, l.Line, "the link leaves the repository: " + l.Target})
				continue
			}
			if doc, isPage := s.Docs[t]; isPage {
				if anchor != "" && !doc.Anchors()[anchor] {
					out = append(out, Problem{p, l.Line, "no heading #" + anchor + " in " + t})
				}
				continue
			}
			if _, err := os.Stat(filepath.Join(s.Root, filepath.FromSlash(t))); err != nil {
				out = append(out, Problem{p, l.Line, "no such file: " + l.Target})
			}
		}
	}
	return out
}

// Orphans lists the pages no link reaches from the start page, except the
// ones a repository keeps for itself (keep).
func (s *Site) Orphans(start string, keep ...string) []Problem {
	if s.Docs[start] == nil {
		return []Problem{{start, 1, "no such page"}}
	}
	reached := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, l := range s.Docs[p].Links {
			t, _, ok := target(p, l.Target)
			if !ok {
				continue
			}
			if _, isPage := s.Docs[t]; isPage && !reached[t] {
				reached[t] = true
				queue = append(queue, t)
			}
			// A link to a directory is its README.
			if r := path.Join(t, "README.md"); s.Docs[r] != nil && !reached[r] {
				reached[r] = true
				queue = append(queue, r)
			}
		}
	}
	for _, k := range keep {
		reached[k] = true
	}
	var out []Problem
	for _, p := range s.Paths() {
		if !reached[p] {
			out = append(out, Problem{p, 1, "no page links here from " + start})
		}
	}
	return out
}
