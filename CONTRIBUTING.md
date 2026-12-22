# How this documentation is written

The plan is the compiler's [plan 0037](https://github.com/reasonr-lang/reasonr-compiler/blob/main/docs/plans/0037-documentation.md). The documentation writes no new design: a gap or a contradiction it finds goes back to the RFC or the code first.

## The parts and the pages

Each part is a directory with a `README.md` that lists its pages in reading order. Every page is reached by links from the root [README](README.md); `make check` finds a page nothing links to.

A page of the language or the engine has one shape:

1. **What it is for:** a paragraph, before any syntax.
2. **A minimal example:** a model the compiler builds.
3. **How it behaves:** the rules, the edge cases, the errors it gives.
4. **How the engine runs it:** what happens at run time, what the engine decides.
5. **Why:** links to the decisions of [part 7](07-why/README.md).

A page names the RFC sections it explains, linked to the [specification](06-specification/README.md): the RFC stays the exact rule.

The guide for product engineers ([part 8](08-guide/README.md)) has its own shape, for readers who are new to programming: a lesson is **the task** in business words, **the tool** in the smallest working code, **read it** line by line, **the limit and why**, **check it** with a test, **when it goes wrong** with the compiler's real message (both say first what to ask the agent, **Ask the agent:** with the tool that answers, and then **In the terminal:** the command; `make docs` fails a lesson without them, since a product engineer may have no terminal), and **try it**, an exercise whose test is an excerpt of its answer in [appendix E](08-guide/appendix/e-answers.md) (`rr from=docs:08-guide/appendix/e-answers.md`), so the test shown is the one that passes. Short words and short sentences; every limit with its reason. The guide's running example is the clinic in [`examples/clinic`](examples/clinic), built and tested by `make examples`; every page of part 2 links its lessons, under "In the guide".

## Samples

A fenced block of the language is `rr`, and `make check` builds it with the compiler of the release:

| Block | Checked |
|---|---|
| ` ```rr ` | A module of its own: it builds, warnings allowed |
| ` ```rr continue ` | The page's previous module with this block's files added: it builds |
| ` ```rr fails E0503 ` | The module (the previous one with `continue`) fails with the code |
| ` ```rr test ` | It builds, and `reasonrd test` passes its tests (`rr continue test` with the previous module) |
| ` ```rr aside ` | A module of its own beside the page's main one (`rr aside test` with its tests): the next `continue` does not see it |
| ` ```rr fragment ` | A fragment: it parses and is already formatted (as a file, as an entity's members or as a command's body; `...` lines left out), checked with the release's `reasonr fmt` |
| ` ```rr skip ` | Not checked: an illustration, not code |
| ` ```rr from=pilot-model:src/…#L12 ` | The lines are lines of that file of the repository's checkout (`compiler` for the RFC's example models, `pilot-model` for the pilot, `docs` for this repository: the clinic and the guide's answers), starting at line 12 when `#L12` is given |

A block is one file, `m.rr`, until a line `# file: path` starts the next one (`# file: ride.test.rr`), as in `reasonr diag explain`. A sample is the smallest model that shows the feature: prefer `continue` to repeating a model, and `skip` only for what cannot build alone.

Commands are `sh` blocks, configuration `yaml`; they are not run.

## Generated pages

`make refs` writes these from the released tools; `make check` fails when they differ. They are not edited by hand:

- [the diagnostics](06-specification/diagnostics.md): `reasonr diag list` and `explain`;
- [reasonr](04-tools/reference/reasonr.md) and [reasonrd](04-tools/reference/reasonrd.md): their usage;
- [the cheat sheet](02-language/cheatsheet.md): a copy of the compiler's at the release's tag (the compiler's tests parse it);
- [the catalog of primitives](02-language/catalog.md): the compiler's declarations of the standard catalog.

The engine's configuration has no schema to generate from, so the check goes the other way: every key the engine of the release accepts must be named on a page of [the engine](03-engine/README.md), and `make check` names a key no page has.

## The specification

The RFC ([06-specification/rfc](06-specification/rfc/README.md)) is a file per section and the source of the language's rules: a change of the language changes its section here, with the compiler's change. Its example models stay in the compiler, which builds and tests them: a block that starts with a model's path (`# taxi/contexts/Ordering/order.rr`) is that file, `rr from=compiler:examples/…`, and changes in the compiler first.

## Translations

A translation is a repository with the same paths. Its page names the English page and the commit it translates on its first line, `<!-- en: 02-language/commands.md@1a2b3c4 -->`; its check lists the pages whose English source changed since that commit. Its `glossary.md` fixes the terms, and the check finds a word the glossary bans. Code is not translated: the samples are the English ones. Its `marks.txt` gives the lessons' marks in its language, a line each: `Check it = …`, `When it goes wrong = …`, `**Ask the agent:** = …`, `**In the terminal:** = …`.

## A release

The release of the framework (plan 0020 §3) updates the documentation before its tags:

1. The pages of every feature the release changed, in English.
2. `COMPILER` and `REASONR` in the [Makefile](Makefile) and `go.mod`'s compiler set to the release; `make deps refs check`.
3. The translated pages: each translation's `make check` lists the stale ones; they are translated, or listed in the release notes.
4. The tag `vX.Y.Z` in this repository, the translations and `pilot-docs`.

## Checks

```sh
make tools deps   # reasonr and reasonrd of the release into .deps/bin; the compiler's and the engine's checkouts
make check        # the checker's own tests; the links, the samples, the generated pages, the clinic
make examples-web # the clinic's tests through its apps (reasonrd web install first)
```
