## 3. Goals and non-goals

### Goals

1. **A distilled language.** A minimum of concepts, each with one responsibility. The code is clear to a product engineer who knows no general-purpose language.
2. **A distilled engine abstraction.** The interpreter talks to the engine through a very narrow interface that can be implemented in different ways.
3. **Safety by construction.** A compiled model cannot apply changes partially, send a request to an external system before commit, query without an index or write sensitive data to an unprotected field.
4. **Strong typing and compile-time checks:** lexical, syntactic and semantic analysis.
5. **A high-performance garbage-free interpreter** in Go. Later — compilation to a Go plugin.
6. **Generation** of storage, migrations, the API, UI (web and mobile) and integrations from the model.
7. **Multitenancy** with custom fields and behavior without forking the base model.

### Non-goals

- A general-purpose language. No higher-order functions, generics, reflection or I/O.
- Styles and pixel layout. The model assembles screens from primitives (§22); UI developers decide how primitives look.
- Complex algorithms: routing, ML, heavy computation. They live in external services.
- Managing transactions, locks, storage, journals, encryption keys, caches. That is the engine's job.
