package check

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A translated page names the English page and the commit it translates on a
// line of its own:
//
//	<!-- en: 02-language/commands.md@1a2b3c4 -->
var sourceRE = regexp.MustCompile(`^<!-- en: (\S+)@([0-9a-f]{7,40}) -->$`)

// Source is a translated page's English page and commit.
func (s *Site) Source(p string) (page, commit string, line int) {
	for i, l := range s.Docs[p].Lines {
		if m := sourceRE.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
			return m[1], m[2], i + 1
		}
	}
	return "", "", 0
}

// Translation is the state of a translation's repository against the English
// one.
type Translation struct {
	Problems []Problem // a page without its source mark, a mark naming no page
	Stale    []Problem // the English page changed since the commit
	Missing  []string  // English pages without a translated one, generated ones aside
}

// Fresh compares the translated pages (s) with the English repository's
// checkout en (a git work tree with its history).
func (s *Site) Fresh(en *Site) (Translation, error) {
	var res Translation
	translated := map[string]bool{}
	for _, p := range s.Paths() {
		if s.Copied(p) {
			continue // generated here as in English: no translation
		}
		page, commit, line := s.Source(p)
		if page == "" {
			if en.Docs[p] != nil {
				res.Problems = append(res.Problems, Problem{p, 1, "no source mark <!-- en: path@commit -->"})
			}
			continue
		}
		if en.Docs[page] == nil {
			res.Problems = append(res.Problems, Problem{p, line, "the source " + page + " is not in the English repository"})
			continue
		}
		translated[page] = true
		cmd := exec.Command("git", "-C", en.Root, "log", "--format=%h %s", commit+"..HEAD", "--", page)
		cmd.Env = ownGit()
		out, err := cmd.Output()
		if err != nil {
			res.Problems = append(res.Problems, Problem{p, line, "git log " + commit + ": " + err.Error()})
			continue
		}
		if changes := strings.TrimSpace(string(out)); changes != "" {
			res.Stale = append(res.Stale, Problem{p, line, page + " changed since " + commit + ":\n" + changes})
		}
	}
	for _, p := range en.Paths() {
		// A generated page is the tools' output: the translated pages link it.
		if !translated[p] && !en.Copied(p) {
			res.Missing = append(res.Missing, p)
		}
	}
	return res, nil
}

// Glossary is a translation's terms: for each, the words the pages must not use
// instead (glossary.md, the table's third column, comma-separated stems).
type Glossary struct {
	Banned map[string]string // a banned stem → the term to write
}

var rowRE = regexp.MustCompile(`^\|([^|]*)\|([^|]*)\|([^|]*)\|`)

// ReadGlossary reads the glossary page's table: English | the translation | not.
func (s *Site) ReadGlossary(p string) Glossary {
	g := Glossary{Banned: map[string]string{}}
	d := s.Docs[p]
	if d == nil {
		return g
	}
	for _, l := range d.Lines {
		m := rowRE.FindStringSubmatch(l)
		if m == nil || strings.Contains(m[1], "---") {
			continue
		}
		term := strings.TrimSpace(m[2])
		for _, w := range strings.Split(m[3], ",") {
			if w = strings.ToLower(strings.Trim(strings.TrimSpace(w), "*`")); w != "" && w != "—" {
				g.Banned[w] = term
			}
		}
	}
	return g
}

// Terms finds the banned words in the pages' prose (the code is English).
func (s *Site) Terms(g Glossary, glossary string) []Problem {
	var out []Problem
	for _, p := range s.Paths() {
		if p == glossary {
			continue
		}
		prose := s.Docs[p].Prose()
		for n := 1; n <= len(s.Docs[p].Lines); n++ {
			line, ok := prose[n]
			if !ok {
				continue
			}
			low := strings.ToLower(line)
			for w, term := range g.Banned {
				if wordAt(low, w) {
					out = append(out, Problem{p, n, "«" + w + "…» is not the glossary's term: " + term})
				}
			}
		}
	}
	return out
}

// wordAt reports whether a word of the line starts with the stem.
func wordAt(line, stem string) bool {
	for i := 0; ; {
		k := strings.Index(line[i:], stem)
		if k < 0 {
			return false
		}
		k += i
		if k == 0 || !isLetter(line[:k]) {
			return true
		}
		i = k + len(stem)
	}
}

// isLetter reports whether the text ends with a letter.
func isLetter(text string) bool {
	r, _ := utf8.DecodeLastRuneInString(text)
	return unicode.IsLetter(r)
}

// ownGit is the environment without a hook's GIT_DIR and GIT_INDEX_FILE, so
// that git reads the English repository even when a translation's commit hook
// runs the check.
func ownGit() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_DIR=") && !strings.HasPrefix(kv, "GIT_INDEX_FILE=") && !strings.HasPrefix(kv, "GIT_WORK_TREE=") {
			env = append(env, kv)
		}
	}
	return env
}
