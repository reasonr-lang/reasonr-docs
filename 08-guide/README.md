# 8. The guide for product engineers

This part is for **product engineers** who come from analysis or product management: you know the domain, requirements and processes, and you are new to programming. It teaches the language by tasks, from the simple to the complex, on one example that grows: a clinic. Every limit of the language comes with its reason, in a few sentences.

The rest of the documentation is the reference: each lesson links the page of its feature for whoever wants the exact rules.

## How to read it

- **In order**, the first time: each lesson uses the ones before it.
- **Reading before writing**: every lesson explains its code line by line before it asks you to write anything. Most of your code an agent will write; you will read it.
- **Try the exercises**: each has a test that passes when it is done. The answers are in [appendix E](appendix/e-answers.md).
- **The whole clinic** is in [`examples/clinic`](../examples/clinic): it builds, and its tests pass in memory, through the API and through its four apps.

## Part 0. Before you start

- [0.1. Who a product engineer is](0-start/1-product-engineer.md)
- [0.2. What ReasonR is](0-start/2-what-reasonr-is.md)
- [0.3. Install and the loop](0-start/3-install-and-loop.md)
- [0.4. How to read a model](0-start/4-reading-a-model.md)
- [0.5. Working with an agent](0-start/5-working-with-an-agent.md)

## Part 1. One thing and its life

- [1.1. A patient's card](1-one-thing/1-a-patient-card.md)
- [1.2. Numbers and money](1-one-thing/2-numbers-and-money.md)
- [1.3. Changing data: commands and events](1-one-thing/3-commands-and-events.md)
- [1.4. What a command sees](1-one-thing/4-the-snapshot.md)
- [1.5. Refusing a request: errors](1-one-thing/5-errors.md)
- [1.6. Creating a record](1-one-thing/6-creating.md)
- [1.7. Showing data: queries](1-one-thing/7-queries.md)
- [1.8. Proving it works: tests](1-one-thing/8-the-first-test.md)
- [1.9. The first screen](1-one-thing/9-the-first-screen.md)

## Part 2. Many things

- [2.1. Linking records: identifiers](2-many-things/1-references.md)
- [2.2. Another record in a command](2-many-things/2-another-record.md)
- [2.3. Two records at once](2-many-things/3-two-records-at-once.md)
- [2.4. Reading before acting: prepare](2-many-things/4-prepare.md)
- [2.5. Where a rule lives](2-many-things/5-where-a-rule-lives.md)
- [2.6. Finding and listing](2-many-things/6-search-and-lists.md)
- [2.7. One phone, one patient](2-many-things/7-uniqueness.md)
- [2.8. Values and lists of choices](2-many-things/8-values-and-enums.md)
- [2.9. Computing the price: rules](2-many-things/9-rules.md)

## Part 3. Time and processes

- [3.1. Later: timers](3-time/1-timers.md)
- [3.2. The life of a visit: state machines](3-time/2-state-machines.md)
- [3.3. Waiting for another system](3-time/3-waiting-for-others.md)
- [3.4. Clinics in several cities](3-time/4-time-zones.md)
- [3.5. Who changed what: history](3-time/5-history.md)
- [3.6. The doctor fell ill: many records at once](3-time/6-fanout.md)
- [3.7. Visits today: counters](3-time/7-counters.md)
- [3.8. Visits by day: reports](3-time/8-reports.md)

## Part 4. People and access

- [4.1. Who may do what: roles and actors](4-people/1-roles-and-actors.md)
- [4.2. Who sees what: scopes](4-people/2-scopes.md)
- [4.3. Roles set by the administrator](4-people/3-configurable-roles.md)
- [4.4. Sensitive data and "forget me"](4-people/4-sensitive-data.md)

## Part 5. The interface

- [5.1. An app per audience](5-interface/1-apps.md)
- [5.2. A screen](5-interface/2-screens.md)
- [5.3. Words on the screen](5-interface/3-texts.md)
- [5.4. When the block you need does not exist](5-interface/4-ordering-a-primitive.md)
- [5.5. Testing through the screens](5-interface/5-testing-screens.md)
- [5.6. The same lines on many screens](5-interface/6-patterns-and-templates.md)
- [5.7. Guiding a person through the app](5-interface/7-tours-and-hints.md)

## Part 6. The outside world

- [6.1. Telling people: notifications](6-outside/1-notifications.md)
- [6.2. Other systems](6-outside/2-external-systems.md)
- [6.3. Testing without the real system: fakes](6-outside/3-fakes.md)
- [6.4. Asking another system before acting](6-outside/4-external-queries.md)
- [6.5. An API for partners](6-outside/5-api-for-partners.md)
- [6.6. AI agents of the users](6-outside/6-mcp.md)

## Part 7. Growing the system

- [7.1. Billing apart from the clinic](7-growing/1-bounded-contexts.md)
- [7.2. The administrator's report: projections](7-growing/2-projections.md)
- [7.3. One clinic of the chain is different](7-growing/3-extensions.md)
- [7.4. Shipping before it is finished: feature flags](7-growing/4-feature-flags.md)
- [7.5. Changing a model in production](7-growing/5-changing-production.md)
- [7.6. Reuse: traits and modules](7-growing/6-reuse.md)

## Part 8. Quality

- [8.1. Tests at every level, and what they miss](8-quality/1-test-levels.md)
- [8.2. Two people at once](8-quality/2-races.md)
- [8.3. Demo data](8-quality/3-demo-data.md)
- [8.4. Will it hold the load](8-quality/4-load.md)
- [8.5. Reading the compiler](8-quality/5-compiler-messages.md)
- [8.6. Acceptance by a person](8-quality/6-acceptance.md)

## How we work

Who does what, and how a feature, an interface element, an integration or a platform change goes from the idea to production.

- [1. The roles](how-we-work/1-roles.md)
- [2. The four parts of a project](how-we-work/2-four-parts.md)
- [3. A feature from the requirement to production](how-we-work/3-feature-lifecycle.md)
- [4. A new interface element](how-we-work/4-new-ui-element.md)
- [5. An integration](how-we-work/5-integration.md)
- [6. A platform change](how-we-work/6-platform-change.md)
- [7. A customer's special behavior](how-we-work/7-customer-behavior.md)
- [8. Partners and the API](how-we-work/8-partners-api.md)
- [9. Data in production](how-we-work/9-data-in-production.md)
- [10. A bug](how-we-work/10-bugs.md)
- [11. Releases and environments](how-we-work/11-releases.md)

## Appendices

- [A. I want to… → use…](appendix/a-i-want-to.md)
- [B. From the analyst's artifacts](appendix/b-from-analyst-artifacts.md)
- [C. What the language does not have, and why](appendix/c-not-in-the-language.md)
- [D. Glossary](appendix/d-glossary.md)
- [E. Answers to the exercises](appendix/e-answers.md)
