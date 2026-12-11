# Evaluations for agents

Does the documentation teach an agent ReasonR? These tasks measure it (compiler plan 0039, §7). Each is a small requirement on the guide's [clinic](../examples/clinic), in business words, with acceptance tests the agent does not see:

| Task | Requirement | What it tests |
|---|---|---|
| [1](1-visit-limit/task.md) | A patient holds at most three booked visits | A rule kept by the record that owns the data; reactions to a machine's states |
| [2](2-rating/task.md) | A patient rates a visit | `@when`, access by field, errors collected |
| [3](3-late-cancel/task.md) | No late cancellations by patients | Time arithmetic, access by role |
| [4](4-doctor-told/task.md) | The doctor is told of a new visit | Notifications with `to:` |
| [5](5-leave/task.md) | Doctors' leave | Another record's own check, called from a booking |

Each task has `task.md` (what the agent gets), `hidden/` (the tests it does not see) and `solution.patch` (one way to do it).

```sh
evals/run.sh check                                           # the solutions pass, the clinic alone fails; in make check
evals/run.sh agent claude -p --permission-mode acceptEdits   # an agent on each task, then the hidden tests
```

An agent run gives the task on the agent's standard input, in a fresh copy of the clinic, and tells it to learn the language from `reasonr docs` only. The pass rate is measured at each release and goes into its notes; a task the agents keep failing is a gap of the pack (`reasonr docs`), and the fix goes there first.
