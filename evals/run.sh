#!/bin/sh
# The evaluations of the documentation for agents (compiler plan 0039, §7):
# tasks on the guide's clinic, each with tests the agent does not see.
#
#   evals/run.sh check                 each task's reference solution passes its
#                                      hidden tests, and the clinic without it fails them
#   evals/run.sh agent COMMAND [ARG]…  runs COMMAND in a copy of the clinic for each
#                                      task, with the task on its standard input, then
#                                      the hidden tests; prints the pass rate
#
# reasonr and reasonrd come from PATH (make tools puts the release's in .deps/bin);
# the agent learns the language from reasonr docs and nothing else.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
clinic="$here/../examples/clinic"
mode=${1:-check}
[ $# -gt 0 ] && shift
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

prepare() { # task dir → a fresh copy of the clinic
	dir="$work/$(basename "$1")-$2"
	mkdir -p "$dir"
	cp -R "$clinic/." "$dir/"
	echo "$dir"
}

hidden() { # task dir, copy → the hidden tests pass
	cp "$1"/hidden/*.test.rr "$2/src/contexts/Clinic/tests/"
	reasonr check "$2" >/dev/null 2>&1 && reasonrd test "$2" >/dev/null 2>&1
}

prompt() { # task dir → the agent's prompt
	cat <<PROMPT
You are a product engineer's agent working on the ReasonR model of a clinic in the current directory (reasonr.yaml, src/).
Learn the language only from the installed compiler: run \`reasonr docs\` and read the topics it lists, and \`reasonr diag explain <code>\` for an error.
Implement the requirement below in the model, with acceptance tests of your own, until \`reasonr check .\` is clean and \`reasonrd test .\` passes.
Keep the names the requirement gives exactly: other tests will check them.

PROMPT
	cat "$1/task.md"
}

total=0
passed=0
for task in "$here"/[0-9]*-*/; do
	task=${task%/}
	name=$(basename "$task")
	total=$((total + 1))
	case $mode in
	check)
		bare=$(prepare "$task" bare)
		if hidden "$task" "$bare"; then
			echo "FAIL $name: the hidden tests pass without the solution"
			continue
		fi
		solved=$(prepare "$task" solved)
		(cd "$solved" && patch -s -p1 <"$task/solution.patch")
		if hidden "$task" "$solved"; then
			passed=$((passed + 1))
			echo "ok   $name"
		else
			echo "FAIL $name: the reference solution does not pass its hidden tests"
		fi
		;;
	agent)
		[ $# -gt 0 ] || { echo "evals/run.sh agent COMMAND [ARG]…" >&2; exit 2; }
		dir=$(prepare "$task" agent)
		prompt "$task" | (cd "$dir" && "$@") >"$work/$name.log" 2>&1 || true
		if hidden "$task" "$dir"; then
			passed=$((passed + 1))
			echo "ok   $name"
		else
			echo "FAIL $name (the agent's log: kept in the output below)"
			tail -20 "$work/$name.log"
		fi
		;;
	*)
		echo "evals/run.sh check | agent COMMAND [ARG]…" >&2
		exit 2
		;;
	esac
done
echo "$passed of $total tasks"
[ "$mode" = agent ] || [ "$passed" -eq "$total" ]
