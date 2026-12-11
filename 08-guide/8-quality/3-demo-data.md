# 8.3. Demo data

## The task

The sales team shows the clinic to a customer: three doctors, a dozen patients, a week of visits, with realistic names. The data must be as consistent as real data: every visit in a free slot, every reminder set.

## The tool

A **demo** fills a tenant through the same public commands the users call, in a file ending `.demo.rr`. Here is the clinic's:

```rr from=docs:examples/clinic/src/contexts/Clinic/demo/clinic.demo.rr
## A week of the clinic: three doctors and patients booking visits
demo "A clinic week"
  let london = zone"Europe/London"
  let brown = new Doctor.Id
  let white = new Doctor.Id
  let grey = new Doctor.Id
  [brown].Hire(fullName: "Dr. Brown", field: therapist, workZone: london).as(admin)
  [white].Hire(fullName: "Dr. White", field: dentist, workZone: london).as(admin)
  [grey].Hire(fullName: "Dr. Grey", field: surgeon, workZone: london).as(admin)
  for i in range(12)
    let p = new Patient.Id
    [p].Register(fullName: faker.name(), phoneNumber: "+4477009{1000 + i}").as(p)
    let a = new Appointment.Id
    [a].Book(
      withDoctor: faker.pick([brown, white, grey]),
      visitAt: today.addDays(1 + i % 5).at(time"09:00", london) + 30m * i,
    ).as(p)
```

## Read it

- `demo "A clinic week"`: a named demo; its body is steps, like a test's `given`.
- `for i in range(12)`: twelve times, with `i` from 0 to 11.
- `faker.name()`, `faker.pick([...])`: plausible names, a random doctor; the same every run unless `--seed` changes.
- `"+4477009{1000 + i}"`: a different phone each time.

```sh
reasonrd demo list
reasonrd demo load "A clinic week" --tenant demo --config engine.yaml
```

## The limit and why

**A demo uses only public commands**, never writes data directly.

Why: data written directly skips the rules, and a demo then shows things the product cannot do: a visit in a taken slot, a patient without a reminder. Through the commands, the demo is real data made quickly, and `reasonrd test` runs every demo with the tests, so a demo that breaks is caught before the meeting, not during it.

## Check it

**Ask the agent:** "start the model and load the demo" (the [`dev_start`](../../04-tools/mcp-tools.md#the-tools), [`demo_load`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonrd dev .`, `reasonrd demo load "A clinic week" --tenant default --url http://localhost:8080 .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

The tests run the demo in memory too; a step that fails fails the run.

## Try it

Make the demo a week old: start with `clock(-7d)`, so the visits of the first days are already in the past. What happens to those visits' status, and why? Answer: [appendix E, 8.3](../appendix/e-answers.md#83-demo-data).

Next: [will it hold the load](4-load.md).
