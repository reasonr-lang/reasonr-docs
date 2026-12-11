## 30. Engine abstraction

The interpreter is a **pure function** "command + data access → unit of work". Below are all the types on the "interpreter ↔ engine" boundary.

### 30.1. Values

```go
package reasonr

import (
	"context"
	"time"
)

// TypeRef, FieldRef, MethodRef, IndexRef are indexes in the compiled schema (Schema).
type (
	TypeRef   uint32
	FieldRef  uint16
	MethodRef uint32
	IndexRef  uint16
)

// FieldPath is a path to a field, also into a value object (car.plate).
type FieldPath []FieldRef

// Kind is the kind of a value; it matches the language types.
type Kind uint8

const (
	KindNone      Kind = iota // none of an optional
	KindInt                   // int: 32 bits
	KindBigint                // bigint: 64 bits
	KindFloat
	KindDecimal
	KindString
	KindBool
	KindUUID
	KindDate
	KindTime
	KindTimestamp
	KindDuration
	KindBytes
	KindEnum        // Lo is the value number
	KindID          // an entity identifier; inside — a uuid, bigint, string or record
	KindTimerID     // a timer identifier (uuid)
	KindRecord      // a value object, an entity or projection record
	KindList
	KindSet         // insertion order
	KindMap         // insertion order
	KindPage        // page<T>: items and next
	KindPageRequest // PageRequest: size and cursor
)

// Value is a value without boxing. Scalars are in Lo/Hi, referenced data in the arena.
type Value struct {
	Kind Kind
	Type TypeRef  // the concrete type for Enum, ID, Record
	Lo   uint64   // int, float (Float64bits), bool, enum, date (days since 0001-01-01), time (ns since midnight),
	              // timestamp (Unix seconds), duration (ns), low bits of decimal and uuid
	Hi   uint64   // high bits of decimal and uuid, timestamp nanoseconds
	Ref  ArenaRef // string, bytes, Record, collections, page, string and composite IDs
}

// ArenaRef is an offset and length in the arena: in bytes for strings, in values for records and collections.
// The high bit of Off refers to the program's static arena (constants).
type ArenaRef struct{ Off, Len uint32 }

// Arena is the memory of a unit of work: strings, record fields, collection elements.
// Buffers are reused through a pool, so the hot path does not allocate.
type Arena struct{ /* … */ }

func GetArena() *Arena                          // from the pool
func PutArena(a *Arena)                         // to the pool; the arena's values become invalid
func (a *Arena) String(s string) Value          // a copy of the string in the arena
func (a *Arena) Data(v Value) []byte            // string bytes without copying
func (a *Arena) Elems(v Value) []Value          // record fields, collection elements without copying
func (a *Arena) Record(t TypeRef, fields ...Value) Record
func (a *Arena) Copy(src *Arena, v Value) Value // a deep copy from another arena
func (a *Arena) Equal(x, y Value) bool          // structural equality (§7.5)
func (a *Arena) Hash(v Value) uint64            // consistent with Equal
func (a *Arena) Compare(x, y Value) int         // the order for indexes and sorting

// Record is a record: field values in schema order lie in the arena.
type Record struct {
	Type TypeRef // 0 — method arguments
	Ref  ArenaRef
}

// FieldValue is the value of one field (a projection row write).
type FieldValue struct {
	Field FieldRef
	Value Value
}
```

`decimal` is stored as a 128-bit integer divided by 10¹⁸ ([§7.1](07-type-system.md#71-primitives)). Arithmetic is package `runtime/dec`. The canonical binary encoding of records by the schema (for the engine store) is package `runtime/record`.

### 30.2. Calls and results

```go
// Interpreter runs a compiled program (the base model + an extension).
type Interpreter interface {
	Schema() *Schema
	Execute(ctx context.Context, call CommandCall, env Env) (*Outcome, error) // error is an execution fault
	Query(ctx context.Context, call QueryCall, env Env) (*QueryOutcome, error)
}

type CallerKind uint8

const (
	CallerUser      CallerKind = iota // a person or an external system with a token
	CallerTimer                       // a fired timer
	CallerMigration                   // a manual migration
	CallerTest                        // the test runner
)

// Caller is the authenticated caller. The interpreter checks access (§24.3).
type Caller struct {
	Kind    CallerKind
	Subject Value   // the actor id if the caller is an actor; otherwise KindNone
	Actor   TypeRef // the actor type; 0 — not an actor
	Roles   []string
	Tenant  string // set by the engine; the interpreter does not use it
	// Features are the caller's feature flags (§23.4): bit i is Schema.Features[i].
	// The engine computes the set once per unit of work.
	Features [4]uint64
}

// ID, Args and Caller.Subject lie in the engine arena Arena: the interpreter copies
// them into the unit of work arena, so a repeated execution uses the same call.
type CommandCall struct {
	Entity  TypeRef
	ID      Value
	Command MethodRef
	Args    Record
	Arena   *Arena
	Caller  Caller
	Now     time.Time // fixed by the engine; does not change on a repeated execution
}

type QueryCall struct {
	Type   TypeRef // an entity or projection
	Query  MethodRef
	Args   Record
	Arena  *Arena
	Caller Caller
	Now    time.Time
}

// Outcome refers to the unit of work arena: the engine reads the result
// and calls Release, after which the values are invalid.
type Outcome struct {
	Errors []BusinessError // not empty → Work == nil
	Work   *UnitOfWork
	Arena  *Arena
}

func (o *Outcome) Release() // the arena goes back to the pool

type QueryOutcome struct {
	Errors []BusinessError // not empty → Result.Kind == KindNone
	Result Value           // a value object, page or list
	Arena  *Arena
}

func (o *QueryOutcome) Release()

type BusinessError struct {
	Owner    TypeRef // the entity or projection that declared the error; 0 — built-in
	Name     string
	Args     Record
	Subjects []ArgSubject // sensitive data subjects in the arguments (§20.2)
}
```

### 30.3. Unit of work

```go
type UnitOfWork struct {
	Entities      []EntityChange
	Projections   []ProjectionOp
	Timers        []TimerOp
	Notifications []Notification
	Requests      []ExternalRequest
	Forget        []Subject // crypto-shredding: destroy the keys after commit
}

type EntityChange struct {
	Type    TypeRef
	ID      Value
	Existed bool    // whether the entity existed at load
	Version uint64  // the version at load (0 — did not exist)
	Events  []Event // in order
	State   Record  // the state after the events
}

type Event struct {
	Name MethodRef
	Args Record
	Seq  uint32 // the event's order among all events of the unit of work
}

type ProjectionOpKind uint8

const (
	ProjectionUpsert ProjectionOpKind = iota
	ProjectionDelete
)

type ProjectionOp struct {
	Kind       ProjectionOpKind
	Projection TypeRef
	ID         Value
	Set        []FieldValue // the fields passed (for Upsert); the rest get defaults
	Seq        uint32       // the order of operations on one row matters
}

type TimerOpKind uint8

const (
	TimerSchedule TimerOpKind = iota
	TimerDelete
)

type TimerOp struct {
	Kind     TimerOpKind
	ID       Value     // Timer.Id
	At       time.Time // for Schedule
	Entity   TypeRef   // the entity and command for Schedule
	EntityID Value
	Command  MethodRef
	Args     Record
}

type Notification struct {
	Owner TypeRef
	Name  MethodRef
	Args  Record
	To    Value // the actor id; KindNone — to the initiator of the root command
	// Subjects are the sensitive data subjects in the arguments (§20.2).
	Subjects []ArgSubject
}

type ExternalRequest struct {
	System  TypeRef
	Request MethodRef
	Args    Record
	Timeout time.Duration // 0 — not set
	Key     Value         // a unique request id (for idempotency at the recipient)
	// Subjects are the sensitive data subjects in the arguments (§20.2).
	Subjects []ArgSubject
}

// Subject is a sensitive data subject.
type Subject struct {
	Type TypeRef
	ID   Value
}

// ArgSubject is a sensitive data subject in argument Arg (the parameter
// number); an argument with data of several subjects has several entries.
type ArgSubject struct {
	Arg     int
	Subject Subject
}
```

### 30.4. What the interpreter gets from the engine

```go
// Env is implemented by each engine. The engine writes records and identifiers
// into the arena a of the current unit of work and reads arguments from it.
type Env interface {
	// Load returns an entity or projection record.
	// If there is none — default values, exists=false, version=0.
	// Sensitive fields of a subject whose key is destroyed come back as KindNone.
	Load(ctx context.Context, a *Arena, t TypeRef, id Value) (state Record, version uint64, exists bool, err error)
	// Find searches by an index. The compiler has already checked the spec.
	Find(ctx context.Context, a *Arena, q *FindSpec) (Rows, error)
	// NewID issues an identifier by the type's strategy (uuid, sequence); t == 0 — for a timer.
	NewID(ctx context.Context, a *Arena, t TypeRef) (Value, error)
}

type CondOp uint8

const (
	OpEq CondOp = iota
	OpNe
	OpLt
	OpLe
	OpGt
	OpGe
	OpIn
)

type Cond struct {
	Field FieldPath
	Op    CondOp
	Value Value
}

type SortKey struct {
	Field FieldPath
	Desc  bool
}

const NoIndex = ^IndexRef(0) // a search without an index

type FindSpec struct {
	Type   TypeRef
	Index  IndexRef // NoIndex — without an index
	Where  []Cond // a conjunction of conditions on index fields
	Sort   []SortKey
	Page   bool   // either a page (Size, Cursor) or Limit
	Size   int
	Cursor Value  // string or KindNone
	Limit  int    // < 0 — no limit: all T in migrations
}

type Rows struct {
	Records Value // a list of records in the arena: fields by schema, then the record id
	Next    Value // the next page cursor: string; KindNone — the end
}
```

### 30.5. Schema for the engine

The compiler builds it, and the engine creates storage, the API and encryption from it. The interface is not part of the schema: apps, screens, primitives and texts are a separate interface program, so storage, version compatibility and migrations do not concern it.

```go
type Schema struct {
	Version uint64
	Extension string // "" — the base model
	Types   []TypeInfo
	Roles   []string
	Features []FeatureInfo // feature flags by full name: the number is the bit in Caller.Features
}

type FeatureInfo struct {
	Name string // "Ordering.tips"
	Date string // the date added, YYYY-MM-DD
	Doc  string
}

type TypeKind uint8

const (
	TypeEntity TypeKind = iota
	TypeActor
	TypeProjection
	TypeValue
	TypeEnum
	TypeExternal
)

type IDStrategy uint8

const (
	IDNone     IDStrategy = iota // not an entity
	IDUUID
	IDSequence
	IDGiven   // string or composite — set by the caller
	IDDerived // based on an entity identifier (a projection with id Order.Id)
)

type TypeInfo struct {
	Ref      TypeRef
	Name     string
	Kind     TypeKind
	ID       IDStrategy
	IDType   TypeRef // a composite identifier or the base type for IDDerived
	Fields   []FieldInfo
	Indexes  []IndexInfo
	Methods  []MethodInfo
	Enum     []string // enumeration values
	Extended bool     // the type is changed by an extension
}

type FieldInfo struct {
	Ref      FieldRef
	Name     string
	Type     TypeRef
	Kind     Kind
	Optional bool
	Default  Value
	Personal *Personal // nil — an ordinary field
	WasName  string    // for renames
	Extension string   // "" — a base field, otherwise an extension field
}

type Personal struct {
	Subject     FieldPath // empty — the entity itself
	SubjectType TypeRef
}

type IndexInfo struct {
	Ref    IndexRef
	Name   string
	Keys   []SortKey
	Unique bool
	Error  string // the error name on a uniqueness violation
}

type MethodKind uint8

const (
	MethodCommand MethodKind = iota
	MethodEvent
	MethodNotification
	MethodError
	MethodQuery
	MethodRule
	MethodRequest // a request to an external system
)

type AccessKind uint8

const (
	AccessAny   AccessKind = iota // any authenticated caller
	AccessSelf
	AccessField
	AccessActor
	AccessRole
)

type Access struct {
	Kind  AccessKind
	Field FieldPath // for AccessField
	Actor TypeRef   // for AccessActor
	Role  string    // for AccessRole
}

type MethodInfo struct {
	Ref     MethodRef
	Name    string
	Kind    MethodKind
	Public  bool
	Access  []Access // any of the conditions
	Params  []FieldInfo
	Result  TypeRef // for query and rule
	Timeout time.Duration
}
```

### 30.6. The engine loop

Everything else is **the engine's internal business**: how to commit a unit of work, whether to store events, how to deliver messages, store timers, enforce uniqueness, manage encryption keys, isolate tenants, build the API and UI.

Engines are built from one **kernel** and replaceable components — ports. A transport (HTTP, gRPC) decodes a call, authenticates the caller and passes it to the **executor** (`Executor`) without knowing where the command runs: in this process's kernel or in another process. The kernel runs the command with the interpreter and commits the unit of work through the main store port:

```go
func (k *Kernel) Command(ctx context.Context, req *CommandRequest) (*CommandResult, error) {
	interp := k.programFor(req.Tenant) // the data tenant's model (§21.1); the interpreter checks access
	if req.Idempotency != "" {
		if res := k.store.Remembered(ctx, req.Tenant, req.Idempotency); res != nil {
			return res, nil // a repeated call with the same key gets the same response
		}
	}
	req.Call.Now = k.clock.Now(req.Tenant)
	for {
		out, err := interp.Execute(ctx, req.Call, k.env(req.Tenant)) // Load and Find — without a transaction
		if err != nil {
			return nil, err // an execution fault → internalError
		}
		if len(out.Errors) > 0 {
			return k.reject(ctx, req, out.Errors) // the effects are dropped; forbidden is here too
		}
		// One transaction: version checks, uniqueness, states, synchronous
		// projections, timers, forget, the outbox, the response by idempotency key.
		pos, err := k.store.Commit(ctx, req.Tenant, k.unit(req, out))
		var uv *UniqueViolation
		switch {
		case errors.As(err, &uv):
			return k.reject(ctx, req, k.uniqueError(uv)) // the error from IndexInfo.Error
		case errors.Is(err, ErrConflict):
			out.Release()
			continue // a version conflict: a repeat is safe, execution is deterministic
		case err != nil:
			return nil, err
		}
		// After commit: notifications to other actors go through the hub, to the initiator in the response.
		k.hub.Publish(ctx, req.Tenant, out.Arena, others(out.Work.Notifications, req.Call.Caller))
		return accepted(out, pos, req.Call.Caller), nil
	}
}
```

1. **The position** is an increasing number of a committed unit of work. The command response returns it. A query may pass `after` (§31.3): the response comes once the stores of asynchronous projections have applied that position.
2. **The effect stream.** External requests, asynchronous projections, the event store and event publishing get the unit of work from the outbox after commit — at least once, idempotently by position.
3. **The idempotency key.** The response to a command with a key is stored together with its unit of work. A repeated call with the same key gets the same response and does not run the command again.
4. **Timers.** A timer row is written in the transaction of the command that set it. The timer's command is committed together with deleting the row: a timer runs at least once, and its effects apply exactly once.

From day one the kernel has two main store implementations: in memory (tests, local development) and PostgreSQL (the default).
