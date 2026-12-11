# 3. A feature from the requirement to production

Every feature goes the same way. The steps are the same whether people or agents do them; the two gates are always people.

| # | Step | Who | What comes out | What checks it |
|---|---|---|---|---|
| 1 | **The requirement** | Customer and product engineer | The requirement in business words, with its open questions answered | It names who, what and the outcome |
| 2 | **The tests first** | Product engineer or agent | Acceptance tests of the requirement, failing | They build; they fail for the right reason |
| G1 | *Gate: the tests are the contract* | Customer and product engineer | Approved tests | People read them |
| 3 | **The change** | Product engineer or agent | The model and the screens, behind a feature flag if it is big | `reasonr check`; the tests on every driver; coverage; `reasonr sensitive`; the API contract |
| 4 | **The tasks for others** | Product engineer | Declarations of what is missing: primitives, integrations, platform requests | They compile; [4](4-new-ui-element.md), [5](5-integration.md), [6](6-platform-change.md) |
| 5 | **Review** | Reviewer, or a reviewing agent | Findings fixed | Nothing open |
| 6 | **A preview** | Platform | The change running in its own environment, with demo data | Its tests pass there |
| G2 | *Gate: acceptance* | Customer or tester | Accepted, with notes | The manual run of the affected tests ([lesson 8.6](../8-quality/6-acceptance.md)) |
| 7 | **Release** | Platform | Merged and released; the flag switched on by clinic, then for all | The release's checks |
| 8 | **Clean up** | Product engineer | The flag removed from the code | `reasonr feature list` |

## Why tests first

The approved tests are the one place where the customer's words and the code meet. Approving them takes minutes; it saves the week spent building the wrong thing. After G1, "done" has a definition everyone signed: the tests pass and the customer saw them pass.

## Why behind a flag

A feature merged unfinished but switched off does not block anyone's release, and can be switched on for one clinic, watched, and switched off in a second ([lesson 7.4](../7-growing/4-feature-flags.md)).

## Where an agent helps

At every step but the gates: it asks the questions of step 1, drafts the tests, writes the change, reviews another agent's change, writes the tasks for others. The people's time goes to the gates: reading tests, trying the result. See [working with an agent](../0-start/5-working-with-an-agent.md).

Next: [a new interface element](4-new-ui-element.md).
