# 0.3. Install and the loop

You need two programs:

- **`reasonr`**, the compiler: it reads your model and tells you what is wrong with it;
- **`reasonrd`**, the engine: it runs your model, its tests and its screens.

[Install](../../01-getting-started/install.md) shows how to get them. An agent can install them for you as well.

You do not have to learn the terminal to use them. You work in words with an AI agent, in a chat or in an editor, and the agent uses the programs as **tools**: you say "check the model", it checks and tells you what it found. The terminal is there for whoever likes it, [below](#in-the-terminal).

## Connect the agent

Connect the tools to your agent once per project. In Claude Code, in the project's folder:

```sh
claude mcp add --scope project reasonr -- reasonrd mcp --dev .
```

Claude Desktop, Cursor and VS Code take the same server in their settings: [the tools over MCP](../../04-tools/mcp-tools.md) shows each one. Then ask the agent "which reasonr tools do you have?": it lists `check`, `test`, `dev_start` and the rest.

## A first model

Make a folder `clinic` with one file, `clinic.rr`:

```rr
role receptionist

value PatientCard
  name string

## A person who comes to the clinic
aggregate Patient
  id uuid
  name string

  command(receptionist) Register(fullName string)
    registered(fullName: fullName)

  event registered(fullName string)
    name = fullName

  query(receptionist) Card(patientId Patient.Id) PatientCard
    return PatientCard(name: [patientId]?.name ?? "")
```

And a second file, `clinic.test.rr`, with a test:

```rr continue test
# file: clinic.test.rr
test "The reception registers a patient"
  let p1 = new Patient.Id
  when
    [p1].Register(fullName: "Anna Smith").as(receptionist)
  then
    Patient.Card(patientId: p1).as(receptionist).matches(name: "Anna Smith")
```

Do not read the code closely yet: the next lessons explain every line. For now, see the loop.

## The loop

Every change goes around the same loop, and you ask the agent for each step in words:

1. **"Format the model."** The agent calls `format`, which puts every line in the standard layout, so nobody argues about spaces.
2. **"Check the model."** It calls `check`. A right model has no errors; a mistake is a place and a code: `clinic.rr:8:5: error E0201: unknown name "fulName"`. The agent fixes most of them by itself; for a code it does not know it calls `explain_code`, which explains it with an example and its fix.
3. **"Run the tests."** It calls `test`, and says which tests passed and, for a failed one, what differed.
4. **"Start it so I can look."** It calls `dev_start` and gives you the address of each app, such as `http://localhost:8080/ui/`, where you choose whom to sign in as. The model reloads when a file changes.

An agent goes around the same loop after every change, and so do you when you read its work: check, test, look.

## In the terminal

The same loop, typed by hand:

```sh
reasonr fmt -w .     # 1. tidy the layout
reasonr check .      # 2. find mistakes
reasonrd test .      # 3. run the tests
reasonrd dev .       # 4. try it in the browser
```

1. **`reasonr fmt -w .`** puts every line in the standard layout.
2. **`reasonr check .`** prints nothing when the model is right, and each mistake otherwise. `reasonr diag explain E0201` explains a code with an example and its fix.
3. **`reasonrd test .`** runs every test and prints `ok` or what failed and why.
4. **`reasonrd dev .`** starts the engine on your computer: the screens are at `http://localhost:8080/ui/`. It reloads when a file changes.

Every lesson after this one says first what to ask the agent and then the command, so you can do it either way.

## Try it

In `clinic.rr`, change `name = fullName` to `name = fullNam`, and ask the agent to check the model, without fixing it (or run `reasonr check .`). Read the message, then undo the change.

Next: [how to read a model](4-reading-a-model.md).
