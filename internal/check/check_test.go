package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for k, v := range files {
		p := filepath.Join(dir, k)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(v), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func load(t *testing.T, files map[string]string) *Site {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, files)
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func msgs(ps []Problem) string {
	var out []string
	for _, p := range ps {
		out = append(out, p.String())
	}
	return strings.Join(out, "\n")
}

func TestLinks(t *testing.T) {
	s := load(t, map[string]string{
		"README.md":       "# Docs\n\n[Part](part/) · [page](part/page.md#how-it-works) · [bad](part/page.md#nope) · [gone](gone.md) · [web](https://example.com)\n",
		"part/README.md":  "# Part\n\n[Page](page.md) [up](../README.md#docs)\n",
		"part/page.md":    "# Page\n\n## How it works\n",
		"lost.md":         "# Lost\n",
		"CONTRIBUTING.md": "# How\n",
	})
	got := msgs(append(s.Links(), s.Orphans("README.md", "CONTRIBUTING.md")...))
	for _, want := range []string{"no heading #nope in part/page.md", "no such file: gone.md", "lost.md:1: no page links here"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Count(got, "\n") != 2 {
		t.Errorf("want three problems:\n%s", got)
	}
}

const ride = "```rr\nrole clerk\n\naggregate Ride\n  id uuid\n  rider string\n\n  @create\n  command(clerk) Book(name string)\n    booked(name: name)\n\n  event booked(name string)\n    rider = name\n```\n"

// An aside builds on its own, and the next continue extends the module
// before it.
func TestSamplesAside(t *testing.T) {
	s := load(t, map[string]string{
		"README.md": "# Samples\n\n" + ride +
			"\n```rr aside\nvalue Other\n  x int\n```\n" +
			"\n```rr continue\n# file: ride.test.rr\nlet r = new Ride.Id\n\ntest \"A clerk books\"\n  when\n    [r].Book(name: \"Emma\").as(clerk)\n```\n",
	})
	res := s.Samples("")
	if res.Built != 3 || len(res.Problems) != 0 {
		t.Fatalf("built %d:\n%s", res.Built, msgs(res.Problems))
	}
}

func TestSamples(t *testing.T) {
	s := load(t, map[string]string{
		"README.md": "# Samples\n\n" + ride +
			"\n```rr continue\n# file: ride.test.rr\nlet r = new Ride.Id\n\ntest \"A clerk books\"\n  when\n    [r].Book(name: \"Emma\").as(clerk)\n```\n" +
			"\n```rr continue fails E0107\n# file: more.rr\nvalue V\n  x Nothing\n```\n" +
			"\n```rr skip\naggregate …\n```\n" +
			"\n```rr\naggregate Broken\n  id uuid\n  x Nothing\n```\n" +
			"\n```rr fails E0503\nvalue Row\n  title string\n```\n",
	})
	res := s.Samples("")
	got := msgs(res.Problems)
	if res.Built != 5 || len(res.Problems) != 2 {
		t.Fatalf("built %d:\n%s", res.Built, got)
	}
	if !strings.Contains(got, "does not build") || !strings.Contains(got, "should fail with E0503, got no error") {
		t.Fatalf("problems:\n%s", got)
	}
}

func TestExcerpts(t *testing.T) {
	model := t.TempDir()
	write(t, model, map[string]string{"src/ride.rr": "aggregate Ride\n  id uuid\n\n  command Book()\n    booked()\n"})
	s := load(t, map[string]string{
		"README.md": "# Pilot\n\n```rr from=pilot-model:src/ride.rr#L4\ncommand Book()\n  booked()\n```\n\n```rr from=pilot-model:src/ride.rr\ncommand Book()\nbooked()\n```\n\n```rr from=pilot-model:src/ride.rr#L3\ncommand Book()\n```\n",
	})
	got := s.Excerpts(map[string]string{"pilot-model": model})
	if len(got) != 2 || got[0].Line != 8 || !strings.Contains(got[1].Msg, "at line 4") {
		t.Fatalf("excerpts:\n%s", msgs(got))
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestFresh(t *testing.T) {
	en := t.TempDir()
	write(t, en, map[string]string{"README.md": "# Docs\n", "a.md": "# A\n", "b.md": "# B\n"})
	git(t, en, "init", "-q")
	git(t, en, "add", ".")
	git(t, en, "commit", "-qm", "first")
	first := git(t, en, "rev-parse", "--short", "HEAD")
	write(t, en, map[string]string{"a.md": "# A\n\nMore.\n"})
	git(t, en, "commit", "-qam", "more of a")
	source, err := Load(en)
	if err != nil {
		t.Fatal(err)
	}
	tr0 := load(t, map[string]string{
		"README.md":   "<!-- en: README.md@" + first + " -->\n# Dokumentation\n\nEin Aggregat, kein Verbund.\n",
		"a.md":        "<!-- en: a.md@" + first + " -->\n# A\n",
		"glossary.md": "# Glossar\n\n| English | Deutsch | Nicht |\n|---|---|---|\n| aggregate | Aggregat | verbund |\n",
	})
	tr, err := tr0.Fresh(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.Stale) != 1 || tr.Stale[0].Path != "a.md" || !strings.Contains(tr.Stale[0].Msg, "more of a") {
		t.Errorf("stale: %s", msgs(tr.Stale))
	}
	if strings.Join(tr.Missing, " ") != "b.md" || len(tr.Problems) != 0 {
		t.Errorf("missing %v, problems %s", tr.Missing, msgs(tr.Problems))
	}
	terms := tr0.Terms(tr0.ReadGlossary("glossary.md"), "glossary.md")
	if len(terms) != 1 || terms[0].Line != 4 {
		t.Errorf("terms: %s", msgs(terms))
	}
}

// A lesson says what to ask the agent before the command, in "Check it" and
// in "When it goes wrong".
func TestAgentFirst(t *testing.T) {
	good := "# 1.1. A lesson\n\n## Check it\n\n**Ask the agent:** \"run the tests\". **In the terminal:** `reasonrd test .`\n\n## When it goes wrong\n\n**Ask the agent:** \"check\". **In the terminal:** `reasonr check .`\n\n## Try it\n"
	s := load(t, map[string]string{
		"README.md":                     "# Guide\n\n[a](08-guide/1-part/1-good.md) [b](08-guide/1-part/2-terminal.md) [c](08-guide/1-part/3-none.md) [d](08-guide/appendix/a.md)\n",
		"08-guide/1-part/1-good.md":     good,
		"08-guide/1-part/2-terminal.md": "# 1.2\n\n## Check it\n\n**In the terminal:** `reasonrd test .` **Ask the agent:** \"run\"\n\n## When it goes wrong\n\nNothing.\n",
		"08-guide/1-part/3-none.md":     "# 1.3\n\n## Try it\n",
		"08-guide/appendix/a.md":        "# A\n",
	})
	got := msgs(s.AgentFirst(English))
	for _, want := range []string{"2-terminal.md:3: \"Check it\" says first", "2-terminal.md:7: \"When it goes wrong\" says first", "3-none.md:1: the lesson has no \"Check it\" section"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "1-good.md") || strings.Contains(got, "appendix") {
		t.Errorf("a good lesson or an appendix reported:\n%s", got)
	}
}

// TestPortalLinks: a page's path on the portal drops the folders' order and
// .md; another repository's links to the portal must reach a page and its
// heading (compiler plan 0057, T7).
func TestPortalLinks(t *testing.T) {
	for page, want := range map[string]string{"README.md": "", "02-language/aggregates.md": "language/aggregates/",
		"08-guide/0-start/README.md": "guide/start/", "08-guide/1-one-thing/2-commands.md": "guide/one-thing/commands/"} {
		if got := PortalPath(page); got != want {
			t.Errorf("PortalPath(%s) = %q, want %q", page, got, want)
		}
	}
	site := load(t, map[string]string{"README.md": "# Docs\n\n[A](02-language/a.md)\n", "02-language/a.md": "# A\n\n## The heading\n"})
	skills := t.TempDir()
	write(t, skills, map[string]string{"s/SKILL.md": "# S\n\n- [A](https://reasonr.dev/docs/language/a/)\n- [H](https://reasonr.dev/docs/language/a/#the-heading)\n" +
		"- [X](https://reasonr.dev/docs/language/x/)\n- [Y](https://reasonr.dev/docs/language/a/#nothing)\n- [Other](https://example.com/)\n"})
	problems, n, err := site.PortalLinks(skills)
	if err != nil {
		t.Fatal(err)
	}
	if n != 4 || len(problems) != 2 || problems[0].Line != 5 || problems[1].Line != 6 {
		t.Errorf("%d links, problems %v", n, problems)
	}
}
