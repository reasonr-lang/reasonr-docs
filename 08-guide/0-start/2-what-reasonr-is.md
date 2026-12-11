# 0.2. What ReasonR is

ReasonR is a platform on which product engineers build business systems, and a high-level language for their **business logic**: what a system keeps, what it allows and what happens when. A program in it is called a **model**. The model of a clinic says that a patient books a visit to a doctor, that two patients cannot take one slot, that a patient is reminded a day before.

A model runs on an **engine**. The engine does everything technical: it stores the data, makes sure a change happens completely or not at all, builds the API and the screens, sends messages to other systems, encrypts sensitive data, keeps the clients of a service apart.

```text
   you write                      the engine does
┌──────────────┐        ┌───────────────────────────────┐
│    model     │  ───►  │ database, API, screens,       │
│ rules, tests │        │ messages, encryption, servers │
└──────────────┘        └───────────────────────────────┘
```

## The limit and why

A model has **no SQL, no files, no network calls, no threads**. You cannot write "save this row to the table" or "call this web address".

Why: these are the things that make ordinary programs large and fragile, and they have nothing to do with the business. Without them a model stays small enough to read in a review, and the computer can check it thoroughly: the compiler finds most mistakes before anything runs. The engine can change (another database, more servers) without anyone touching the rules.

So when you need something outside the model, the model **sets a task** for a developer: an external system is declared and an integration developer connects it ([lesson 6.2](../6-outside/2-external-systems.md)); a missing screen block is declared and a UI developer builds it ([lesson 5.4](../5-interface/4-ordering-a-primitive.md)).

## The words you will meet

| Word | In a clinic |
|---|---|
| **Aggregate** | A thing the system keeps track of: a patient, a doctor, an appointment |
| **Actor** | An aggregate that is also a user: a patient, a doctor |
| **Command** | Something a user asks for: book a visit, cancel it |
| **Event** | A fact that happened: the visit was booked |
| **Error** | Why a request was refused: the slot is taken |
| **Query** | A question: what are today's visits? |
| **Test** | A requirement that can be checked: two patients cannot take one slot |
| **Screen** | What a user sees: the reception's day |

Each one has its lessons. The [glossary](../appendix/d-glossary.md) has them all.

Next: [install and the loop](3-install-and-loop.md).
