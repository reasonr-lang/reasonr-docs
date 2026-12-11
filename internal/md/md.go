// Package md reads what the checks need from a Markdown page: its headings
// (and their anchors as GitHub makes them), its links and its fenced code
// blocks.
package md

import (
	"os"
	"regexp"
	"strings"
	"unicode"
)

// Doc is a parsed page.
type Doc struct {
	Path     string
	Lines    []string
	Headings []Heading
	Links    []Link
	Blocks   []Block
}

// Heading is an ATX heading.
type Heading struct {
	Level  int
	Text   string
	Anchor string
	Line   int
}

// Link is an inline link's target.
type Link struct {
	Target string
	Line   int
}

// Block is a fenced code block.
type Block struct {
	Info []string // the info string's words: the language first
	Text string   // the lines between the fences, each ending with \n
	Line int      // the opening fence's line

	indentBy int // the opening fence's indent, removed from the lines
}

// Lang is the block's language, the first word of its info string.
func (b Block) Lang() string {
	if len(b.Info) == 0 {
		return ""
	}
	return b.Info[0]
}

// Has reports whether the info string has the word w after the language.
func (b Block) Has(w string) bool {
	for _, x := range b.Info[min(1, len(b.Info)):] {
		if x == w {
			return true
		}
	}
	return false
}

// Arg is the word after key (`fails E0503` gives E0503 for fails) or the
// value of key=value.
func (b Block) Arg(key string) string {
	for i, x := range b.Info {
		if v, ok := strings.CutPrefix(x, key+"="); ok {
			return v
		}
		if x == key && i+1 < len(b.Info) {
			return b.Info[i+1]
		}
	}
	return ""
}

// Read reads and parses the page at path.
func Read(path string) (*Doc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(path, string(data)), nil
}

var (
	linkRE   = regexp.MustCompile(`\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	codeRE   = regexp.MustCompile("`[^`]*`")
	headRE   = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	inlineRE = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
)

// Parse parses a page's text.
func Parse(path, text string) *Doc {
	d := &Doc{Path: path, Lines: strings.Split(strings.TrimSuffix(text, "\n"), "\n")}
	seen := map[string]int{}
	var fence string
	var cur *Block
	for i, line := range d.Lines {
		n := i + 1
		trimmed := strings.TrimLeft(line, " ")
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
				d.Blocks = append(d.Blocks, *cur)
				fence, cur = "", nil
				continue
			}
			cur.Text += strings.TrimPrefix(line, strings.Repeat(" ", indent(line, cur)))
			cur.Text += "\n"
			continue
		}
		if len(line)-len(trimmed) < 4 && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")) {
			c := trimmed[:1]
			fence = strings.Repeat(c, len(trimmed)-len(strings.TrimLeft(trimmed, c)))
			cur = &Block{Info: strings.Fields(strings.TrimLeft(trimmed, c)), Line: n, indentBy: len(line) - len(trimmed)}
			continue
		}
		if m := headRE.FindStringSubmatch(line); m != nil {
			h := Heading{Level: len(m[1]), Text: m[2], Line: n}
			a := Slug(m[2])
			if k := seen[a]; k > 0 {
				h.Anchor = a + "-" + itoa(k)
			} else {
				h.Anchor = a
			}
			seen[a]++
			d.Headings = append(d.Headings, h)
		}
		for _, m := range linkRE.FindAllStringSubmatch(codeRE.ReplaceAllString(line, "``"), -1) {
			d.Links = append(d.Links, Link{Target: m[1], Line: n})
		}
	}
	return d
}

// indent is how many leading spaces of a block's line belong to the list
// item the block is in.
func indent(line string, b *Block) int {
	k := 0
	for k < b.indentBy && k < len(line) && line[k] == ' ' {
		k++
	}
	return k
}

// Slug is the anchor GitHub gives a heading's text: the text as rendered,
// lowercased, without punctuation, spaces made hyphens.
func Slug(text string) string {
	text = inlineRE.ReplaceAllString(text, "$1")
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.M, r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Anchors are the page's heading anchors.
func (d *Doc) Anchors() map[string]bool {
	out := map[string]bool{}
	for _, h := range d.Headings {
		out[h.Anchor] = true
	}
	return out
}

// Prose is the page without its code: the lines outside fenced blocks with
// inline code removed, by line number.
func (d *Doc) Prose() map[int]string {
	out := map[int]string{}
	in := map[int]bool{}
	for _, b := range d.Blocks {
		for k := b.Line; k <= b.Line+strings.Count(b.Text, "\n")+1; k++ {
			in[k] = true
		}
	}
	for i, line := range d.Lines {
		if !in[i+1] {
			out[i+1] = codeRE.ReplaceAllString(line, "")
		}
	}
	return out
}

func itoa(k int) string {
	if k < 10 {
		return string(rune('0' + k))
	}
	return itoa(k/10) + string(rune('0'+k%10))
}
