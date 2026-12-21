// Command doccheck checks a documentation repository (CONTRIBUTING.md):
// the links, the pages nothing links to, the samples, and for a translation's
// repository the freshness of its pages and the glossary's terms, for the
// pilot's the excerpts of its model.
//
//	doccheck [-reasonrd path] [-en ../reasonr-docs [-strict]] [-from name=dir]... [root]
//	doccheck -portal ../reasonr-skills [root]
//
// With -portal it checks only the links of another repository's pages to
// the documentation's portal (https://reasonr.dev/docs/…): each reaches a
// page of root and its heading.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/reasonr-lang/reasonr-docs/internal/check"
)

type repos map[string]string

func (r repos) String() string { return fmt.Sprint(map[string]string(r)) }

func (r repos) Set(v string) error {
	name, dir, ok := strings.Cut(v, "=")
	if !ok {
		return fmt.Errorf("want name=dir, got %q", v)
	}
	r[name] = dir
	return nil
}

func main() {
	reasonrd := flag.String("reasonrd", "", "reasonrd for the samples marked test: REASONRD or PATH by default; none skips them")
	reasonrBin := flag.String("reasonr", "", "reasonr for the fragments: REASONR or PATH by default; none skips them")
	en := flag.String("en", "", "the English repository's checkout: check this one as its translation (its marks in marks.txt)")
	strict := flag.Bool("strict", false, "with -en: stale and untranslated pages fail the check (a release)")
	from := repos{}
	flag.Var(from, "from", "name=dir: a checkout for the excerpts from=name:path (repeated)")
	portal := flag.String("portal", "", "a directory of another repository: check only its links to the portal against these pages")
	flag.Parse()
	root := "."
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}
	if *portal != "" {
		site, err := check.Load(root)
		if err != nil {
			fail(err)
		}
		problems, n, err := site.PortalLinks(*portal)
		if err != nil {
			fail(err)
		}
		for _, p := range problems {
			fmt.Printf("%s:%d: %s\n", filepath.Join(*portal, p.Path), p.Line, p.Msg)
		}
		fmt.Printf("%d links to the portal: %d problems\n", n, len(problems))
		if len(problems) > 0 {
			os.Exit(1)
		}
		return
	}
	if *reasonrd == "" {
		*reasonrd = os.Getenv("REASONRD")
	}
	if *reasonrd == "" {
		*reasonrd, _ = exec.LookPath("reasonrd")
	}
	if *reasonrd == "none" {
		*reasonrd = ""
	}
	if *reasonrBin == "" {
		*reasonrBin = os.Getenv("REASONR")
	}
	if *reasonrBin == "" {
		*reasonrBin, _ = exec.LookPath("reasonr")
	}
	if *reasonrBin == "none" {
		*reasonrBin = ""
	}

	site, err := check.Load(root)
	if err != nil {
		fail(err)
	}
	var problems []check.Problem
	for _, p := range site.Links() {
		// A copied page's link is the source's to fix: a warning here.
		if site.Copied(p.Path) {
			fmt.Println("warning:", p, "(fix it in the source)")
			continue
		}
		problems = append(problems, p)
	}
	problems = append(problems, site.Orphans("README.md", "CONTRIBUTING.md")...)
	samples := site.Samples(*reasonrd)
	problems = append(problems, samples.Problems...)
	problems = append(problems, site.Excerpts(from)...)
	fragProblems, fragments := site.Fragments(*reasonrBin)
	problems = append(problems, fragProblems...)
	marks := check.English
	if *en != "" {
		m, err := check.ReadMarks(filepath.Join(root, "marks.txt"))
		if err != nil {
			fail(err)
		}
		marks = m
	}
	problems = append(problems, site.AgentFirst(marks)...)
	var stale, missing int
	if *en != "" {
		source, err := check.Load(*en)
		if err != nil {
			fail(err)
		}
		tr, err := site.Fresh(source)
		if err != nil {
			fail(err)
		}
		problems = append(problems, tr.Problems...)
		problems = append(problems, site.Terms(site.ReadGlossary("glossary.md"), "glossary.md")...)
		for _, p := range tr.Stale {
			fmt.Println("stale:", p)
		}
		for _, p := range tr.Missing {
			fmt.Println("not translated:", p)
		}
		stale, missing = len(tr.Stale), len(tr.Missing)
		if *strict {
			problems = append(problems, tr.Stale...)
			for _, p := range tr.Missing {
				problems = append(problems, check.Problem{Path: p, Line: 1, Msg: "not translated"})
			}
		}
	}
	for _, p := range problems {
		fmt.Println(p)
	}
	fmt.Printf("%d pages, %d samples built, %d tested, %d fragments", len(site.Docs), samples.Built, samples.Tested, fragments)
	if samples.Untested > 0 {
		fmt.Printf(", %d untested (no reasonrd)", samples.Untested)
	}
	if *en != "" {
		fmt.Printf(", %d stale, %d not translated", stale, missing)
	}
	fmt.Printf(": %d problems\n", len(problems))
	if len(problems) > 0 {
		os.Exit(1)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "doccheck:", err)
	os.Exit(2)
}
