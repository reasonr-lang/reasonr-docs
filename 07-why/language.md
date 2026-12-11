# Why: the language's form

The decisions that shaped how ReasonR reads. Each says what was chosen, what it beat and why; the source is the plan or the RFC section where it was decided.

## Indentation without YAML

**Chosen:** structure by indentation, as YAML looks, with a grammar of its own: declarations by keywords, expressions typed, two spaces a level exactly. **Instead of** YAML or JSON with expressions in strings, which have no typing and poor errors. **Because** a business rule is code: it needs types and clear diagnostics, and a product engineer reads an outline best. (RFC [§6.1](../06-specification/rfc/06-lexis-and-syntax.md#61-rules), [§35](../06-specification/rfc/35-alternatives-considered.md#35-alternatives-considered); plan 0001, decision 6: exactly two spaces, E0003.)

## Names by case, arguments by name, no shadowing

**Chosen:** a capitalized command or query is public and a lowercase one private; arguments are passed by name only; a field, a parameter and a variable never share a name. **Instead of** `public` and `private` modifiers and positional arguments. **Because** one look tells visibility, a call reads the same whatever the parameters' order, and `driver = driverId` reads one way only. (RFC [§4](../06-specification/rfc/04-design-principles.md#4-design-principles), principle 7, [§6.2](../06-specification/rfc/06-lexis-and-syntax.md#62-naming-conventions).)

## Colons only for arguments

**Chosen:** a colon means only "argument: value" (and a map's key). **Because** minimal punctuation: structure comes from indentation and keywords. (RFC §4, principle 8.)

## Annotations and method chains (v0.3)

**Chosen:** marks as annotations above a declaration (`@sensitive`, `@unique(error)`, `@create`, `@title`); searches as method chains (`[Ride].where(…).sort(…).page(…)`); built-in operations as calls (`cancel(t)`, `forget(id)`); test steps as `call.as(who)`. **Instead of** the v0.2 syntax of trailing words (`personal`, `unique phoneTaken`, `is none`, search sections without dots). **Because** code that reads like the code agents and engineers know. The old syntax was rejected at once, as no outside model existed (E0022); `reasonr fmt --migrate` rewrites it, and the check of the migration was that every model's bytecode hash stayed the same. (Plan 0025, decisions 1–6.)

## Reserved and contextual keywords

**Chosen:** a small reserved set; other keywords (`id`, `on`, `after`, `now`, `given`, `page`…) are keywords only where they stand. **Instead of** reserving every word the grammar uses. **Because** `request PageRequest` or a field named `page` are natural names. (Plan 0001, decision 2.)

## `[x]`: an access or a list

**Chosen:** one bracket form; the type decides: a type's name is a search, where a collection is expected it is a list, an identifier is an access, anything else a list. In a command, `[x]` is an opaque reference that checks existence and calls commands but reads no field; in a query of its own type it is the record. (Plan 0001, decisions 1 and 4; RFC [§10.3](../06-specification/rfc/10-aggregates-and-entities.md#103-existence-and-entity-access).)

## Enumeration values and names

**Chosen:** a short value name (`free`) loses to a field, parameter or variable of the same name; where both fit, the compiler asks for the full name (E0105). (Plan 0001, decision 3.)

## No null, no implicit conversions

**Chosen:** only `T?` may be missing, written `none`, checked before use; no conversion happens by itself. **Instead of** `null` and implicit numeric widening. **Because** the null dereference and the silently truncated sum are the mistakes the compiler can rule out. Identifiers have no zero value either: an identifier field is optional. (RFC §4, principle 7; [§37.1](../06-specification/rfc/37-decisions-and-open-questions.md#371-decided).)

## decimal for money

**Chosen:** a fixed scale of 18: a 128-bit integer over 10¹⁸; `+` and `-` exact, `*` and `/` rounding half to even, `round` half away from zero, overflow a fault. **Instead of** a floating scale (mantissa and exponent), more precise at the extremes but slower, with no room in a value. **Because** money needs exact sums and accounting's rounding. (Plan 0002, decision 1.)

## Collections in insertion order

**Chosen:** `set` and `map` iterate in insertion order; equality ignores order. **Instead of** ascending key order, which needs an order on every key type. **Because** execution must be deterministic, and insertion order is cheap and predictable. (Plan 0002, decision 2.)

## Value objects with checks

**Chosen:** immutable values with pure methods and `check` invariants; a client's argument that breaks one is `invalidArgument`, a value the model builds that breaks one is a fault. **Because** money that cannot be negative or lose its currency is one declaration, not a check in every command. (RFC [§9.2](../06-specification/rfc/09-enumerations-and-value-objects.md#92-value-objects).)

## A fixed standard library

**Chosen:** a small set of pure functions that grows only with the language. **Instead of** user libraries in the language. **Because** a general-purpose language is a non-goal: what the model cannot say goes to a native module or an external system. (RFC [§3](../06-specification/rfc/03-goals-and-non-goals.md#3-goals-and-non-goals), [§8.3](../06-specification/rfc/08-expressions-and-built-in-values.md#83-standard-library); §37.1.)

## Interpolation and escaping

**Chosen:** `{expr}` interpolates; `{{` and `}}` are literal braces, so a regular expression's repetition is written doubled. (Plan 0001, decision 7.)

## A bare return in a query

**Chosen:** allowed only after an error on the same path (E0507). **Because** a query returns a value or errors, never nothing. (Plan 0001, decision 5.)

## A value on a line of its own

**Chosen:** `Type(…)` as a statement is a projection's write; a value built and dropped is an error (E0213). (Plan 0001, decision 9.)
