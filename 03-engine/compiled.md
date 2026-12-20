# Compiled programs

The engine runs a model's program on its interpreter. The same program can also be compiled to Go and linked into the engine's binary: its logic becomes machine code, and the model file shipped beside it carries no bytecode a disassembler could read (`reasonr build --dump-bytecode`). Compile for that, for distribution. Speed stays the same: a command spends its time in the store, not in the interpreter ([performance](scale.md)).

The interpreter stays the reference and the default. The compiled code is generated from the interpreter's own instruction cases, so the two cannot drift, and the differential run checks it on every test.

## Building

```sh
reasonr build --go compiled src                        # every program of the module: the base model's and each extension's
reasonr build --go compiled --test src                 # the test programs, for reasonrd test
reasonr build --go compiled -o model.rrm src           # and the model file with no code for the interpreter
reasonr-build -f components.yaml --compiled compiled -o acme-engine
```

`--go` writes Go files into the directory, one or more per program, named after the program's hash. `reasonr-build --compiled` links them into the engine it builds; a [binary plugin](plugins.md#binary-plugins) cannot carry them. Generate the files with the `reasonr` of the compiler version the engine's manifest resolves: a file runs only on the interpreter it was generated from.

A model file written with `--go` is *stripped*: it keeps the schema, the interface and the texts the API needs, and loses the code of every function. It runs only on the binary built with that directory:

```text
reasonrd: model.rrm: model file: vm: the program is compiled (reasonr build --go): it runs only on the binary built with its code
```

Tests are not compiled: they stay with the interpreter, and so do the parts of a program a test runs directly.

## Choosing per tenant

```yaml
# engine.yaml
tenants:
  default: { execution: compiled }       # interpreted (the default), compiled, differential
  acme: { extension: acme }
```

The tenants of one model ask for the same execution. A model whose compiled code the binary does not link runs on the interpreter, and the log says so (`the model runs on the interpreter`). A stripped model file runs compiled without being asked.

`differential` runs every call on both and compares their results: the unit of work, the errors, the query's answer, the failure. A difference fails the call with `the compiled code diverged from the interpreter` and what differed. The interpreter's result is the call's. The call costs twice the CPU: use it in tests and in a canary, not under production load.

## In the image

reasonr-deploy builds the engine's image with the model's compiled program when the environment names the engine's manifest:

```yaml
# environment.yaml
artifact:
  image: acme-engine:1.0.0
  entrypoint: /acme-engine            # the engine's binary in the image
  model: model/src
  compiled: engine/components.yaml    # rebuild the engine with the model's program compiled
```

The image's build generates the Go code and the stripped model file, builds the engine by the manifest's engine version with `--compiled`, and replaces the image's binary. The tenants must use one model.

## How to check it

1. The tests, on both. Build the test programs and an engine with them, then run the tests differentially:

   ```sh
   reasonr build --go compiled --test src
   reasonr-build -f reasonrd.yaml --compiled compiled -o ./reasonrd-compiled
   ./reasonrd-compiled test --execution differential src
   ```

   Every test passes as it does on the interpreter. Without the compiled code, `--execution differential` stops at once with `the program's compiled code is not linked into this binary`.

2. The check catches a difference. Change one line in a generated file, for example `model.Bool(len(r.errors) > 0)` to `>= 0`, rebuild the engine and run the tests again: most tests fail with `the compiled code diverged from the interpreter`.

3. The stripped file. Write it, try the standard `reasonrd` and the compiled engine:

   ```sh
   reasonr build --go compiled-prod -o model.rrm src
   reasonr-build -f reasonrd.yaml --compiled compiled-prod -o ./reasonrd-prod
   reasonrd serve --model model.rrm                         # refused: the program is compiled
   ./reasonrd-prod serve --config engine.yaml --model model.rrm
   curl -s -o /dev/null -w '%{http_code}\n' localhost:8080/readyz   # 200
   ```

4. The speed. Run the same load on both executions and compare:

   ```sh
   ./reasonrd-compiled perf load --config interpreted.yaml --rate 200/s --duration 20s --run peak --format json src
   ./reasonrd-compiled perf load --config compiled.yaml --rate 200/s --duration 20s --run peak --format json src
   ```

   The two configurations differ only in `tenants.default.execution`. On the pilot both give the same p50 and p99. `--cpuprofile` shows the compiled functions (`vm.c<hash>_<n>`) where the interpreted run shows `exec`.
