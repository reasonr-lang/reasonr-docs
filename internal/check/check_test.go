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
	ru := load(t, map[string]string{
		"README.md":   "<!-- en: README.md@" + first + " -->\n# Документация\n\nАгрегат, а не совокупность.\n",
		"a.md":        "<!-- en: a.md@" + first + " -->\n# А\n",
		"glossary.md": "# Глоссарий\n\n| English | Русский | Не писать |\n|---|---|---|\n| aggregate | агрегат | совокупност |\n",
	})
	tr, err := ru.Fresh(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(tr.Stale) != 1 || tr.Stale[0].Path != "a.md" || !strings.Contains(tr.Stale[0].Msg, "more of a") {
		t.Errorf("stale: %s", msgs(tr.Stale))
	}
	if strings.Join(tr.Missing, " ") != "b.md" || len(tr.Problems) != 0 {
		t.Errorf("missing %v, problems %s", tr.Missing, msgs(tr.Problems))
	}
	terms := ru.Terms(ru.ReadGlossary("glossary.md"), "glossary.md")
	if len(terms) != 1 || terms[0].Line != 4 {
		t.Errorf("terms: %s", msgs(terms))
	}
}
