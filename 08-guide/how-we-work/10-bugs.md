# 10. A bug

Something does not work as it should.

1. **Whoever finds it says what they expected and what they saw**, with who they were and what they did. The manual driver's notes have all of it ([lesson 8.6](../8-quality/6-acceptance.md)).
2. **The product engineer, or an agent, writes a test that fails** because of the bug: the `given` is the situation, the `when` the action, the `then` what should have happened. A bug that cannot be written as a failing test is usually a misunderstanding of the requirement, and goes back to the customer.
3. **The fix makes the test pass**, and every other test still passes.
4. **The test stays.** The same bug cannot come back unnoticed.

## Is it the model?

Most bugs are in the model's rules. Some are not:

| Seen | Probably |
|---|---|
| The tests pass in memory and fail through the apps | The screen: a missing place, a hidden button, a binding ([lesson 5.5](../5-interface/5-testing-screens.md)) |
| A primitive shows the right data wrongly | The primitive's implementation: an issue for the UI developers |
| Another system got wrong data or none | The integration service: an issue for the integration developers, with the request the engine sent |
| It is slow, or an error says `internalError` | The platform: an issue for the platform engineers, with the incident's identifier from the answer |

Next: [releases and environments](11-releases.md).
