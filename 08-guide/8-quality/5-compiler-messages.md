# 8.5. Reading the compiler

## The task

`reasonr check` printed a message you have not seen before. What does it mean, and what do you do?

## The tool

Every message has the same parts:

```text
clinic.rr:27:5: error E0217: fields of Doctor are not available here: another entity can only be checked for existence and sent commands
   27 |     if d?.onLeave ?? false
      |     ^^^^^^^^^^^^^^^^^^^^^^
   = hint: ...
```

- **The place**: the file, the line and the column.
- **error** or **warning**. An error stops the model from running; a warning does not, and is still worth reading.
- **The code**, `E0217`: the kind of mistake. Codes are grouped: `E01xx` names, `E02xx` types, `E03xx` what changes what, `E05xx` searches, `E06xx` access, `E07xx` screens, `E08xx` tests, `E09xx` sensitive data, `E10xx` extensions, `W1xxx` warnings.
- **The text**: what is wrong and, most often, what to do.
- **The hint**: a fix the compiler is sure of.

`reasonr diag explain E0217` explains a code at length, with a wrong example and its fix. [The diagnostics](../../06-specification/diagnostics.md) list them all.

## Read it

The messages a product engineer meets most, from this guide:

| Code | Means | Lesson |
|---|---|---|
| E0103 | a field, a parameter and a local name share a name | [1.3](../1-one-thing/3-commands-and-events.md) |
| E0201 | an unknown name: a typo, or a declaration missing | [1.5](../1-one-thing/5-errors.md) |
| E0202 | a value of the wrong type | [1.2](../1-one-thing/2-numbers-and-money.md), [2.1](../2-many-things/1-references.md) |
| E0217 | a command reads another record's field | [2.2](../2-many-things/2-another-record.md) |
| E0219 | something that may be missing is used as if it were there | [1.1](../1-one-thing/1-a-patient-card.md) |
| E0301, E0302 | a field changed outside an event; a decision in an event | [1.3](../1-one-thing/3-commands-and-events.md) |
| E0305 | a projection row not written whole | [7.2](../7-growing/2-projections.md) |
| E0505 | a list without a page or a limit | [2.6](../2-many-things/6-search-and-lists.md) |
| E0604 | an unknown name in the access parentheses | [4.1](../4-people/1-roles-and-actors.md) |
| E0708, E0710 | a screen cannot get a value it needs | [5.1](../5-interface/1-apps.md), [5.2](../5-interface/2-screens.md) |
| E0901 | sensitive data flows somewhere not marked `@sensitive` | [4.4](../4-people/4-sensitive-data.md) |
| E1407 | another context's model used outside the ACL | [7.1](../7-growing/1-bounded-contexts.md) |
| W1240 | a search no index covers | [2.6](../2-many-things/6-search-and-lists.md) |

## The limit and why

**The compiler is strict on purpose.** Most of what it refuses would run in an ordinary language and fail later, in front of a user. A refusal now costs a minute; the same mistake in production costs a day.

## Check it

**Ask the agent:** "check the model and fix what you can; tell me what you could not" (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check --format json .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

An agent reads the same messages as data, with the fixes ready to apply, which is why it rarely needs you for them. Read what it could not fix: those are usually questions about the business, not about the code.

## Try it

Run `reasonr diag explain E0103` and say in one sentence why the language forbids a parameter named like a field. Answer: [appendix E, 8.5](../appendix/e-answers.md#85-reading-the-compiler).

Next: [acceptance by a person](6-acceptance.md).
