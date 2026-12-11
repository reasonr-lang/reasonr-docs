## 35. Alternatives considered

| Alternative | Why it does not fit |
|---|---|
| Plain YAML or JSON with expressions in strings | No expression typing, poor errors, awkward to write logic |
| BPMN / DMN, low-code | Poorly versioned and reviewed in git, awkward for AI agents |
| Frameworks in Go, Kotlin, C# (Axon, EventFlow) | A product engineer cannot write and review such code; technology leaks into the logic |
| Context Mapper (CML) | Describes structure, not executable logic |
| Embedded languages (Lua, Starlark, CEL) | No domain concepts; Lua and Starlark are dynamically typed |
| A general-purpose language + linters | The restrictions can be bypassed; no guarantees "by construction" |
| Customization through dynamic fields (EAV) | Typing and static checks are lost; extensions in code give the same capabilities with guarantees |
