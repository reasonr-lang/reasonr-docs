# The editor

The compiler is also a **language server**: `reasonr lsp` speaks the Language Server Protocol on its standard input and output, so any editor that speaks it gets the compiler's knowledge of a model as you type.

| Feature | What it does |
|---|---|
| diagnostics | the compiler's errors and warnings, with their fixes as quick fixes |
| completion | names in scope: fields, parameters, types, methods, the catalog's primitives |
| hover | a declaration's type and its `##` documentation; on a test's name its scenario in words, as `reasonr scenarios` says it; on a pattern's or a template's use its lines |
| go to definition, references | across files and bounded contexts |
| formatting | `reasonr fmt`, on save when the editor asks |
| highlighting | the language's syntax (the VS Code extension's grammar) |

## VS Code

The extension lives in the compiler's repository (`vscode/`) and runs `reasonr lsp`:

```sh
git clone https://github.com/reasonr-lang/reasonr-compiler && cd reasonr-compiler/vscode
npm install && npm run package
code --install-extension reasonr-*.vsix
```

`reasonr` must be on `PATH`, or the setting `reasonr.server.path` names it. VS Code rereads an extension of the same version only after a full restart.

- **The test explorer** lists the model's tests from the language server and runs one or several with `reasonrd test --run` (the setting `reasonr.test.command` names the engine), showing a failure at its step's line.
- **The debugger** (`reasonr`) starts `reasonrd debug`: a test, from the test explorer's Debug run or a launch configuration, stops at the breakpoints on the model's lines ([debugging](debugging.md#the-debugger)).
- **What production never used**, imported with `reasonr usage import`, is greyed at its lines.
- **ReasonR: Show scenario** opens the test at the cursor in words in the Markdown preview: what a person reads to approve it.

## Other editors

Configure the editor's LSP client to start `reasonr lsp` for `*.rr` files, with the project's directory (the one with `reasonr.yaml`) as the workspace's root. The server reads the project's modules from the module cache, so run `reasonr mod download` first.
