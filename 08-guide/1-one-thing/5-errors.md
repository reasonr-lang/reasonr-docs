# 1.5. Refusing a request: errors

## The task

The reception registers a patient. The name must not be empty, and the phone must be in the international format, `+` and 10 to 14 digits. When both are wrong, the receptionist should see both problems at once, not one after another.

## The tool

An **error** is a refusal with a name. A command raises it like an event, and the request is refused.

```rr
role receptionist

aggregate Patient
  id uuid
  name string
  phone string

  command(receptionist) Register(fullName string, phoneNumber string)
    if fullName.trim() == ""
      nameRequired()
    if !phoneNumber.matches("[+][0-9]{{10,14}}")
      badPhone(given: phoneNumber)
    if hasErrors
      return
    registered(fullName: fullName.trim(), phoneNumber: phoneNumber)

  event registered(fullName string, phoneNumber string)
    name = fullName
    phone = phoneNumber

  @title("Enter the patient's name")
  error nameRequired
  @title("{given} is not a phone: write it as +447700900001")
  error badPhone(given string)
```

## Read it

- `nameRequired()`: raises the error. The command **goes on**: the next check runs too.
- `badPhone(given: phoneNumber)`: an error may carry values, here the wrong number.
- `if hasErrors` / `return`: if any error was raised, stop here.
- `@title("...")`: the text people see; `{given}` is replaced by the value. Without a title, the name is shown in words: "Name required".
- `"[+][0-9]{{10,14}}"`: a pattern: a plus, then 10 to 14 digits. Inside text, `{{` means a plain brace.

## The limit and why

- **An error does not stop the command.** So one request reports every problem it has, and a form shows them all together.
- **Any error cancels everything.** If a command ends with at least one error, none of its events apply and nothing else it did happens: no messages are sent, no other record changes. Even a forgotten `return` cannot leave half a change behind.
- **An error cannot be caught or taken back.** There is no "try this, and if it fails do that". Errors are answers to the user, not a way to steer the logic. When one record must react to a situation in another, it calls the other's command ([lesson 2.3](../2-many-things/3-two-records-at-once.md)).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: register.test.rr
test "A registration reports every problem"
  let p1 = new Patient.Id
  when
    [p1].Register(fullName: " ", phoneNumber: "07700900001").as(receptionist)
  then
    error(nameRequired())
    error(badPhone(given: "07700900001"))
```

A test lists the errors it expects, and they must be **exactly** these: an extra error fails the test, since an error nobody expected is almost always a mistake.

## When it goes wrong

An error that is not declared:

```rr fails E0201
role receptionist

aggregate Patient
  id uuid

  command(receptionist) Register(fullName string)
    if fullName == ""
      nameMissing()
```

```text
error E0201: unknown name "nameMissing"
```

Every error a model may give is declared with `error`, so the list of refusals is part of the model, and the screens and the API can show them.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0201`.

## Try it

Refuse a name longer than 100 letters with an error `nameTooLong`, so that this test passes:

```rr from=docs:08-guide/appendix/e-answers.md
test "A name is at most 100 letters"
  let p1 = new Patient.Id
  when
    [p1].Register(fullName: "Anna Maria Smith-Jones-Williams-Brown-Taylor-Davies-Evans-Thomas-Johnson-Roberts-Walker-Wright-Robinson", phoneNumber: "+447700900001").as(receptionist)
  then
    error(nameTooLong())
```

Answer: [appendix E, 1.5](../appendix/e-answers.md#15-refusing-a-request-errors).

Next: [creating a record](6-creating.md).
