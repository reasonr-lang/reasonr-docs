# The editor

The compiler is also a **language server**: `reasonr lsp` speaks the Language Server Protocol on its standard input and output, so any editor that speaks it gets the compiler's knowledge of a model as you type.

| Feature | What it does |
|---|---|
| diagnostics | the compiler's errors and warnings, with their fixes as quick fixes |
| completion | names in scope: fields, parameters, types, methods, the catalog's primitives |
| hover | a declaration's type and its `##` documentation |
| go to definition, references | across files and bounded contexts |
| formatting | `reasonr fmt`, on save when the editor asks |
| highlighting | the language's syntax (the VS Code extension's grammar) |

## VS Code

The extension lives in the compiler's repository (`vscode/`) and runs `reasonr lsp`:

```sh
git clone https://github.com/tycheg/reasonr-compiler && cd reasonr-compiler/vscode
npm install && npm run package
code --install-extension reasonr-*.vsix
```

`reasonr` must be on `PATH`, or the setting `reasonr.server.path` names it. VS Code rereads an extension of the same version only after a full restart.

## Other editors

Configure the editor's LSP client to start `reasonr lsp` for `*.rr` files, with the project's directory (the one with `reasonr.yaml`) as the workspace's root. The server reads the project's modules from the module cache, so run `reasonr mod download` first.
