## 28. Compiler

### 28.1. Phases

```mermaid
flowchart LR
    S[Sources .rr<br/>base + extension] --> L[Lexer<br/>INDENT/DEDENT]
    L --> P[Parser<br/>recursive descent]
    P --> AST
    AST --> M[Merging extensions]
    M --> N[Name resolution]
    N --> T[Type checking<br/>+ flow narrowing]
    T --> F[Checking effects,<br/>sensitive data<br/>and model rules]
    F --> IR[Typed IR]
    IR --> B[Bytecode + schema]
```

1. **Lexical analysis.** Tokens, `INDENT`/`DEDENT`, no tabs or mixed indentation, duration and date literals.
2. **Syntax analysis.** LL(1), recursive descent, error recovery: one pass reports all errors.
3. **Merging extensions** with the base model.
4. **Semantic analysis** ([§28.3](28-compiler.md#283-semantic-checks)).
5. **Generation.** Typed IR, bytecode and the schema for the engine (types, fields, indexes, sensitive data, API, apps and screens).

Diagnostics come with a position, an explanation and a hint; for AI agents and the LSP there is a machine-readable format `--format json`.

```
taxi/contexts/Ordering/customer.rr:44:5: error E0902: sensitive data is written to an unprotected place
   44 |     orderStarted(orderId: orderId, contact: phone)
      |                                             ^^^^^
   = "phone" is marked @sensitive (subject Customer), parameter "contact" of event "orderStarted" is not
   = hint: declare the parameter as "@sensitive contact string?"
```

### 28.2. Grammar (EBNF, abridged)

```ebnf
module        = { decl } ;
decl          = { annotation } ( roleDecl | enumDecl | valueDecl | entityDecl | projectionDecl
              | featureDecl | externalDecl | fakeDecl | aclDecl | appDecl | screenDecl | primitiveDecl
              | defaultDecl | textsDecl | migrationDecl | testDecl | extendDecl | excludeDecl | letStmt ) ;
annotation    = "@" ident [ "." ident ] [ "(" [ arg { "," arg } ] ")" ] [ NL ] ;   (* §6.5 *)
arg           = [ ident ":" ] expr ;

roleDecl      = "role" ident NL ;
featureDecl   = "feature" ident "(" "since" ":" expr ")" NL ;     (* date"YYYY-MM-DD", §23.4 *)
excludeDecl   = "exclude" "(" "test" ":" string "," "reason" ":" string ")" NL ;
testDecl      = "test" string NL INDENT { letStmt } [ "given" steps ] [ "when" steps ] [ "then" checks ] DEDENT ;
enumDecl      = "enum" TypeName NL INDENT { { annotation } ident NL } DEDENT ;
valueDecl     = "value" TypeName NL INDENT { member | checkDecl | methodDecl } DEDENT ;
checkDecl     = "check" "(" expr ")" NL ;
methodDecl    = ident params type NL block ;

entityDecl    = ( "aggregate" | "actor" ) TypeName NL INDENT [ idDecl ] { member | onDecl } DEDENT   (* in parts — §10.8 *)
              | "entity" TypeName "." ident NL INDENT idDecl { member } DEDENT ;   (* an inner entity of an aggregate, §10.7 *)
projectionDecl= "projection" TypeName NL INDENT idDecl { member } DEDENT ;
extendDecl    = "extend" TypeName NL INDENT { member | onDecl } DEDENT
              | "extend" TypeName "." TypeName NL INDENT { node } DEDENT ;   (* a part of a screen *)

idDecl        = "id" ( "uuid" | "sequence" | "string" | TypeName | TypeName "." "Id" ) NL ;
member        = { annotation } ( fieldDecl | indexDecl | commandDecl | eventDecl | notificationDecl
              | errorDecl | queryDecl | ruleDecl ) ;   (* @sensitive, @was, @unique, @create *)
fieldDecl     = ident type [ "=" expr ] NL ;
indexDecl     = "index" ident "(" indexKey { "," indexKey } ")" NL ;
indexKey      = path | "desc" "(" path ")" ;
commandDecl   = "command" [ access ] ident params NL block ;
eventDecl     = "event" ident params NL [ INDENT { ident "=" expr NL } DEDENT ] ;
notificationDecl = "notification" ident params NL ;
errorDecl     = "error" ident [ params ] NL ;
queryDecl     = "query" [ access ] ident params type NL block ;
ruleDecl      = "rule" ident params type NL block ;
onDecl        = "on" [ ident "." ident "." ] ident NL block ;   (* on placed; in an ACL — on Ordering.Order.placed, §23.2 *)
access        = "(" accessName { "," accessName } ")" ;  (* self | field | Actor | role *)
accessName    = ident [ "." ident ] ;

externalDecl  = "external" [ "(" ident ")" ] TypeName NL INDENT { requestDecl } DEDENT ;   (* the system role *)
requestDecl   = "request" ident params NL ;       (* parameter timeout Timer.Id — the deadline, §18 *)
fakeDecl      = "fake" TypeName NL INDENT { member | fakeRequest } DEDENT ;   (* *.fake.rr, §18.1 *)
fakeRequest   = "request" ident params NL block ;
aclDecl       = "acl" ident NL INDENT { onDecl | actorAs } DEDENT ;   (* *.acl.rr, §23.2 *)
actorAs       = "actor" ident "=" ident "." ident NL ;

appDecl       = "app" access TypeName NL [ INDENT { defaultDecl | node } DEDENT ] ;   (* @title, @language, @platforms, @auto *)
defaultDecl   = "default" "(" ( type | "id" | "enum" | "value" | "set" "<" "enum" ">" ) "," TypeName [ args ] ")" NL ;
screenDecl    = "screen" TypeName [ params ] NL INDENT { node } DEDENT ;   (* @title *)
node          = ( TypeName | ident ) [ "(" [ nodeArg { "," nodeArg } ] ")" ] NL [ INDENT { node } DEDENT ] ;
nodeArg       = binding | primitive                   (* the first argument: what the node binds *)
              | "label" ":" string | "visible" ":" expr
              | "on" EventName ":" ( TypeName [ args ] | "back" )     (* onDone: MyOrder *)
              | ident ":" expr ;                      (* a primitive parameter *)
binding       = ( TypeName "." ident | ref "." ident | TypeName ) [ args ] ;   (* a query, a command, a screen *)
primitiveDecl = "primitive" TypeName [ typeParams ] [ primParams ] NL [ INDENT { primItem } DEDENT ] ;   (* §22.7 *)
typeParams    = "<" typeParam { "," typeParam } ">" ;
typeParam     = TypeName [ "id" | "enum" | "value" ] ;
primParams    = "(" [ primParam { "," primParam } [ "," ] ] ")" ;
primParam     = ident ( primType | params type ) [ "=" ( expr | "auto" ) ] ;   (* search(text string) list<R> *)
primType      = typeUnion | "field" "<" type [ "," type ] ">" | "screen" ;
primItem      = "binds" "(" bindKind ")" NL
              | "children" "(" partKind ")" NL
              | "part" TypeName [ "(" partKind ")" ] NL
              | "event" ident [ params ] NL ;
bindKind      = typeUnion | "command" | "screen" | ( "field" | "input" ) typeUnion ;   (* a bare type is a query result *)
typeUnion     = type { "|" type } ;
partKind      = type | "params" | "inputs" | "screens" ;
textsDecl     = "texts" ident NL INDENT { textKey string NL } DEDENT ;                    (* §22.11 *)
textKey       = path [ ":" path [ "#" int ] ] ;

params        = "(" [ param { "," param } ] ")" ;
param         = { annotation } ident type [ "=" expr ] ;   (* @sensitive, @was *)
type          = ( prim | TypeName [ "." "Id" ] | coll ) [ "?" ] ;
coll          = ( "list" | "set" | "page" ) "<" type ">" | "map" "<" type "," type ">" ;

block         = INDENT { stmt } DEDENT ;
stmt          = letStmt | assignStmt | ifStmt | forStmt | whileStmt | callStmt
              | deleteStmt | forgetStmt | cancelStmt | returnStmt | "break" NL | "continue" NL ;
letStmt       = "let" ident [ type ] "=" expr NL ;
assignStmt    = ident "=" expr NL ;
ifStmt        = "if" expr NL block { "else" "if" expr NL block } [ "else" NL block ] ;
forStmt       = "for" ident "in" expr NL block ;
whileStmt     = "while" expr NL block ;
returnStmt    = "return" [ expr ] NL ;
deleteStmt    = "delete" "(" expr ")" NL ;          (* a projection row: delete(martId) *)
cancelStmt    = "cancel" "(" expr ")" NL ;          (* a timer *)
forgetStmt    = "forget" "(" expr ")" NL ;
callStmt      = [ ref ( "." | "?." ) | TypeName "." ] ident args NL ;   (* a notification takes to: *)
ref           = "[" expr "]" ;
args          = "(" [ ident ":" expr { "," ident ":" expr } ] ")" ;

steps         = INDENT { step } DEDENT ;
step          = call [ ".as" "(" accessName ")" ] NL | "clock" "(" expr ")" NL | letStmt | assignStmt | forStmt | whileStmt | ifStmt ;
checks        = INDENT { check } DEDENT ;
check         = call [ ".as" "(" accessName ")" ] "." match args NL | match args NL
match         = "matches" | "contains" | "excludes" ;
              | "error" "(" ident [ args ] ")" NL
              | "notification" "(" ident [ args ] [ "," "to" ":" expr ] ")" NL
              | "request" "(" TypeName "." ident [ args ] ")" NL
              | expr NL ;                           (* a performance test: a check over stats *)

searchExpr    = "[" TypeName "]" { "." searchCall } ;   (* each call on the same line or its own *)
searchCall    = ( "where" | "sort" | "page" | "limit" | "select" ) "(" [ expr { "," expr } ] ")" ;
expr          = (* precedence — see §8.1: || < && < comparisons, in, !in, == none < ?? < + - < * / % < unary - ! < postfix;
                   includes ref, searchExpr, schedule(...), new T.Id, conversions T.Id(x) *) ;
```

### 28.3. Semantic checks

| Code | Check |
|---|---|
| E01xx | Names: namespace conflicts, field shadowing, name case (public capitalized, private lowercase) |
| E02xx | Types: incompatibility, implicit conversions, `T?` without a check, named arguments, default values, identifier fields optional only, `[x].cmd()` only with a non-optional `x` |
| E03xx | Effects: fields change only in events; events contain only assignments; queries, rules and value methods have no effects; no `now`, `new`, `schedule` or rules in events |
| E04xx | Call graph: no recursion of one command; a timer's `run` is a command of the current entity |
| E05xx | Queries: `.where` is a conjunction of field comparisons (W1240 when no index covers a search); the result is a value object; lists only by pages or with `limit` ≤ 100; `[T]` and `[x]` with field reads only in queries of their own type |
| E06xx | Access: parentheses only on public methods; names resolve to `self`, a field, an actor or a role; `me` only with `(<Actor>)` access |
| E07xx | Interface: primitive declarations; bindings are public methods and screens; the binding kind matches the primitive declaration; part names resolve by `binds`; arguments and the target are unambiguous, the types of same-named values match; an identifier input needs a `default`; screen parameters are filled; text keys and substitutions |
| E08xx | Tests: only public commands and `clock(…)` in `given`; one action in `when` |
| E09xx | Sensitive data: sensitive fields and event parameters are optional; sensitive data flows only to sensitive places with a subject of the same type; indexes on sensitive fields are equality only; a projection operation sets the subject field together with the sensitive field |
| E15xx | Feature flags (§23.4): the date added, a flag is not read in events and pure functions, flags do not nest, the test's flags are declared |
| E10xx | Extensions: additions only; the `rule` signature matches the base one; `on` refers to an existing event; `extend screen … in Part` goes to the only line of the part |
| W1xxx | Warnings: unused declarations, unreachable code, `while` without an obvious exit, command calls in a loop over an unbounded collection, `float` for money, a notification without a recipient in a timer command, a non-sensitive command parameter that reaches a sensitive field, a feature flag without a test; W13xx — interface: a node no one admitted to the app can access, an unreachable screen, a text without a translation |
