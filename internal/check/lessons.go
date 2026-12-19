package check

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Marks are the headings and the words of a lesson in a language.
type Marks struct {
	Check, Wrong  string // the sections: "Check it", "When it goes wrong"
	Ask, Terminal string // what to ask the agent, then the command
}

// English is the marks of the English documentation; a translation gives its
// own in marks.txt (ReadMarks).
var English = Marks{Check: "Check it", Wrong: "When it goes wrong", Ask: "**Ask the agent:**", Terminal: "**In the terminal:**"}

// ReadMarks reads a translation's marks: a line each, the English mark, " = "
// and its translation.
func ReadMarks(path string) (Marks, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Marks{}, err
	}
	tr := map[string]string{}
	for _, l := range strings.Split(string(data), "\n") {
		if k, v, ok := strings.Cut(l, " = "); ok {
			tr[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	m := Marks{Check: tr[English.Check], Wrong: tr[English.Wrong], Ask: tr[English.Ask], Terminal: tr[English.Terminal]}
	if m.Check == "" || m.Wrong == "" || m.Ask == "" || m.Terminal == "" {
		return Marks{}, fmt.Errorf("%s: a mark is missing: %q, %q, %q and %q each need a line", path, English.Check, English.Wrong, English.Ask, English.Terminal)
	}
	return m, nil
}

// lesson is a lesson of the guide's parts 1–8.
var lesson = regexp.MustCompile(`^08-guide/[1-8]-[^/]+/\d+-[^/]+\.md$`)

// AgentFirst checks that every lesson says what to ask the agent first and
// the command second (plan 0040): its "Check it" section, and its "When it
// goes wrong" if it has one, hold both marks in that order. A product
// engineer without a terminal follows the first, one with it the second.
func (s *Site) AgentFirst(m Marks) []Problem {
	var out []Problem
	for _, p := range s.Paths() {
		if !lesson.MatchString(p) {
			continue
		}
		d := s.Docs[p]
		found := false
		for i, h := range d.Headings {
			if h.Level != 2 || h.Text != m.Check && h.Text != m.Wrong {
				continue
			}
			found = found || h.Text == m.Check
			end := len(d.Lines)
			for _, next := range d.Headings[i+1:] {
				if next.Level <= 2 {
					end = next.Line - 1
					break
				}
			}
			text := strings.Join(d.Lines[h.Line:end], "\n")
			ask, term := strings.Index(text, m.Ask), strings.Index(text, m.Terminal)
			if ask < 0 || term < ask {
				out = append(out, Problem{Path: p, Line: h.Line, Msg: "\"" + h.Text + "\" says first " + m.Ask + " and then " + m.Terminal})
			}
		}
		if !found {
			out = append(out, Problem{Path: p, Line: 1, Msg: "the lesson has no \"" + m.Check + "\" section"})
		}
	}
	return out
}
