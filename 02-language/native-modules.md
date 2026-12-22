# Native modules

Some computations do not belong in a business language: the distance between two points on the Earth, the hexagonal cell of a coordinate, a checksum. A **native module** declares such functions and opaque types in ReasonR, with their bodies in Go that the engine links. The model calls them like the standard library; they are pure and deterministic, so the model's guarantees hold. RFC [§15.7](../06-specification/rfc/15-timers.md#157-native-modules).

```rr
native H3
  ## An H3 cell: its index in hexadecimal, such as 8928308280fffff
  type Cell
  ## The cell of a point at a resolution, 0 (largest) to 15
  cell(lat float, lon float, res int) Cell
  ## The cells within k steps of a cell, the cell included
  ring(origin Cell, k int) set<Cell>
```

```rr continue
# file: unit.rr
role driver
role dispatcher

value UnitRow
  unitId Unit.Id

aggregate Unit
  id uuid
  cell H3.Cell?

  index byCell(cell)

  command(driver) Moved(lat float, lon float)
    moved(at: H3.cell(lat: lat, lon: lon, res: 9))

  query(dispatcher) Near(here H3.Cell, pageReq PageRequest) page<UnitRow>
    return [Unit]
      .where(cell in H3.ring(origin: here, k: 2))
      .page(pageReq)
      .select(UnitRow(unitId: id))

  event moved(at H3.Cell)
    cell = at
```

The compiler checks these against the declarations; running them needs an engine that links the module's Go code. The pilot's [pilot-geo](https://github.com/reasonr-lang/pilot-geo) is a complete module, `H3` and `Earth`.

## The rules

- **A call** is `H3.cell(lat: …, lon: …, res: 9)`, checked against the declaration, wherever the standard library may be called except in an event, which replays (E1260).
- **A native type** is opaque: `H3.Cell` outside the declaration, `Cell` inside. A value compares with `==` and `in`, may be a field, an index key, a parameter, a set's or map's element, and is its canonical string at run time. It does not mix with `string`.
- **Nearby search** is an ordinary `in` over an index: `.where(cell in H3.ring(origin: here, k: 2))`.
- The functions are **pure and deterministic**: the same arguments give the same result on every engine.

## The Go side

A module with native code is a ReasonR module (its declarations) plus a Go package that registers the bodies:

```go
package native

import reasonr "github.com/reasonr-lang/reasonr-compiler"

func init() {
	reasonr.RegisterNative("Earth.distanceKm", func(_ *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		return reasonr.Float(distanceKm(x[0].Float(), x[1].Float(), x[2].Float(), x[3].Float())), nil
	})
}
```

- `reasonr.RegisterNative("H3.cell", fn)` registers a function, and `reasonr.RegisterNativeType("H3.Cell", valid)` a type's check of its canonical string. The API accepts only valid values of a native type.
- **The engine checks at start** that every declared function is linked.
- **Linking.** The standard `reasonrd` links no native module. The project's platform builds its engine with the module's package as a plugin (`reasonr-build` and its manifest), or an official `reasonrd` loads it as a binary plugin. See [plugins](../03-engine/README.md).
- A model's `reasonr.yaml` that requires such a module runs its tests on an engine that has it: the platform's image, or a `reasonrd` built with `reasonr-build`.

## Why

- [Native modules, not a richer language](../07-why/model.md#native-modules-not-a-richer-language): geometry and math in Go, the model kept small.

## In the guide

For product engineers: a native module is ordered from the platform engineers, as [a platform change](../08-guide/how-we-work/6-platform-change.md).
