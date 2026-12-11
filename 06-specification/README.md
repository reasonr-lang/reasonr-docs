# 6. The specification

The exact rules of the language and the default engine: what the compiler accepts, what each construct means, what the engine guarantees. The other parts explain; this part decides.

- [RFC-0001: the ReasonR language](rfc/README.md): the language, the project, the execution semantics, the compiler, the engine abstraction and the default engine, with the example models of a taxi and a bank. The grammar is [§28.2](rfc/28-compiler.md#282-grammar-ebnf-abridged), the semantic checks [§28.3](rfc/28-compiler.md#283-semantic-checks).
- [Diagnostics](diagnostics.md): every error and warning of the compiler, with an example of each and its fix.
- [The cheat sheet](../02-language/cheatsheet.md): the language on one page.

The RFC lives here, a file per section, and a change of the language changes it first. Its example models are the compiler's (`examples/` of reasonr-compiler, which its tests build and run): `make check` checks every block with a model's path against the model of the release, and parses and checks the formatting of every other block with the release's `reasonr fmt`.
