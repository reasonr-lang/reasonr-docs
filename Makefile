# The documentation is checked with the released framework tools of the
# version it describes: reasonr (the compiler) and reasonrd (the standard
# engine), installed by make tools into .deps/bin. The samples build with
# the compiler at the version of go.mod, kept the same as COMPILER.
COMPILER ?= v0.8.0
REASONR ?= v0.8.0
BIN := $(CURDIR)/.deps/bin
export PATH := $(BIN):$(PATH)

.PHONY: check go docs examples examples-web evals refs tools deps skills

check: go docs examples evals

# The checker's own code.
go:
	gofmt -l . | (! grep .)
	go vet ./...
	go test ./...

# The pages: links, the pages nothing links to, the samples (the ones marked
# test on reasonrd), the generated references against the tools.
docs:
	go run ./cmd/doccheck -from compiler=.deps/reasonr-compiler -from docs=. .
	go run ./cmd/refgen -check .

# The guide's clinic (08-guide): it builds, and its tests pass on the
# memory and API drivers with every transition and member covered but the
# deposit, which only the Northside extension takes. examples-web runs them
# through the apps too (reasonrd web install first).
examples:
	$(BIN)/reasonr check examples/clinic
	$(BIN)/reasonrd test --driver memory,api --coverage transitions,model examples/clinic

# The evaluations for agents: each task's reference solution passes its
# hidden tests, and the clinic alone fails them (evals/README.md).
evals:
	PATH=$(BIN):$$PATH evals/run.sh check

examples-web:
	$(BIN)/reasonrd test --driver memory,web --coverage ui,transitions,model examples/clinic

# The skills' links to the portal (SKILLS: a checkout of reasonr-skills):
# each reaches a page here and its heading.
SKILLS ?= ../reasonr-skills
skills:
	go run ./cmd/doccheck -portal $(SKILLS) .

# Rewrites the generated references from the tools and the compiler's
# checkout (make deps).
refs:
	go run ./cmd/refgen .

# The compiler at COMPILER: the specification, the cheat sheet and the
# catalog come from it. The engine at REASONR: the pages must name every
# configuration key it accepts.
deps:
	rm -rf .deps/reasonr-compiler .deps/reasonr-engine
	git -c advice.detachedHead=false clone -q --depth 1 --branch $(COMPILER) https://github.com/reasonr-lang/reasonr-compiler .deps/reasonr-compiler
	git -c advice.detachedHead=false clone -q --depth 1 --branch $(REASONR) https://github.com/reasonr-lang/reasonr-engine .deps/reasonr-engine

tools:
	GOBIN=$(BIN) go install github.com/reasonr-lang/reasonr-compiler/cmd/reasonr@$(COMPILER)
	GOBIN=$(BIN) go install github.com/reasonr-lang/reasonr-dist/cmd/reasonrd@$(REASONR)

# The stages of continuous delivery (reasonr-release): commit — the fast
# checks, no service, run before every commit by .githooks/pre-commit
# (git config core.hooksPath .githooks) and first in a release, every
# repository at once; acceptance — the slower checks, against the
# services (REASONR_TEST_*), after it.
.PHONY: commit acceptance
commit: go docs
acceptance: examples evals
