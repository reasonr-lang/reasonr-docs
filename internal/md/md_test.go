package md

import "testing"

func TestSlug(t *testing.T) {
	for text, want := range map[string]string{
		"31.3.1. The external API contract":                   "3131-the-external-api-contract",
		"25.4. Driver and matching: bounded context Dispatch": "254-driver-and-matching-bounded-context-dispatch",
		"`@when` and `wrongState`":                            "when-and-wrongstate",
		"[Commands](commands.md) in short":                    "commands-in-short",
		"Befehle und Ereignisse ändern":                       "befehle-und-ereignisse-ändern",
		"snake_case stays":                                    "snake_case-stays",
	} {
		if got := Slug(text); got != want {
			t.Errorf("Slug(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestParse(t *testing.T) {
	d := Parse("a.md", "# Title\n\nSee [b](b.md#x) and `[no](link.md)`.\n\n## Title\n\n"+
		"- a list\n\n  ```rr fails E0503\n  aggregate A\n    id uuid\n  ```\n\n````md\n```rr\nnot a block\n```\n````\n")
	if len(d.Headings) != 2 || d.Headings[1].Anchor != "title-1" {
		t.Fatalf("headings: %+v", d.Headings)
	}
	if len(d.Links) != 1 || d.Links[0].Target != "b.md#x" || d.Links[0].Line != 3 {
		t.Fatalf("links: %+v", d.Links)
	}
	if len(d.Blocks) != 2 {
		t.Fatalf("blocks: %+v", d.Blocks)
	}
	b := d.Blocks[0]
	if b.Lang() != "rr" || !b.Has("fails") || b.Arg("fails") != "E0503" || b.Text != "aggregate A\n  id uuid\n" {
		t.Fatalf("the rr block: %+v", b)
	}
	if d.Blocks[1].Lang() != "md" || d.Blocks[1].Text != "```rr\nnot a block\n```\n" {
		t.Fatalf("the md block: %+v", d.Blocks[1])
	}
	if _, ok := d.Prose()[10]; ok {
		t.Fatal("a block's line is prose")
	}
}
