# bits-ecs

A lightweight, dependency-minimal **Entity Component System (ECS)** engine for Go, built around sparse-set component storage, archetype-based querying, and a parallel system scheduler with automatic conflict detection.

```go
import "github.com/bits-engine/bits-ecs"
```

## Features

- **Sparse-set component storage** — O(1) set/get/remove/has, cache-friendly dense iteration.
- **Archetype-based queries** — entities are grouped by their component signature (bitset) for fast filtered lookups, with support for `Require`/`Exclude` filters.
- **Generic, type-safe API** — components and resources are registered as typed handles (`ComponentType[T]`, `ResourceType[T]`); no reflection or `interface{}` casts in user code.
- **Resources** — global, non-entity-bound state (e.g. game clock, config, RNG), same get/set/has/remove API as components.
- **Parallel scheduler** — systems declare their component/resource read/write access; the scheduler automatically builds a dependency graph, topologically sorts it, and packs non-conflicting systems into the same execution layer to run concurrently on a worker pool.
- **Explicit ordering** — `Before`/`After` constraints for systems that must run in a specific order regardless of data conflicts.
- **Exclusive systems** — for operations that need full, uncontested access to the world (e.g. creating/destroying entities, structural changes).
- **Thread-locked systems** — pin a system to a specific worker thread (`LockThread`), useful for CGO/OpenGL-style thread affinity requirements.
- **Multiple schedules** — `ScheduleStartup`, `ScheduleUpdate` (main loop), `ScheduleShutdown`, each with its own independent scheduler.
- **Structured logging** — built-in `slog`-based logging with lazy logger initialization.
- **Zero-alloc hot paths** — component storage and scheduler are benchmarked and tuned for allocation-free steady-state execution.

## Installation

```bash
go get github.com/bits-engine/bits-ecs
```

Requires Go 1.26.4 or later.

## Quick Start

```go
package main

import (
	"fmt"
	"runtime"

	"github.com/bits-engine/bits-ecs/component"
	"github.com/bits-engine/bits-ecs/resource"
	"github.com/bits-engine/bits-ecs/world"
)

type health struct{ current, max int }
type name struct{ value string }
type gameState struct{ tick, stopAfterTick int }

func main() {
	w := world.New(&world.Conf{WorkersCount: runtime.NumCPU()})

	healthType := component.Register[health](w.CS())
	nameType := component.Register[name](w.CS())
	stateType := resource.Register[gameState](w.RS())

	resource.Set(w.RS(), stateType, gameState{stopAfterTick: 10})

	ent := w.New()
	component.SetMany(w.CS(), ent,
		component.With(nameType, name{value: "Hero"}),
		component.With(healthType, health{current: 5, max: 10}),
	)

	w.Sched(world.ScheduleUpdate).Add(world.NewSysConf(&tickSystem{stateType: stateType}))

	w.Run()
	_ = fmt.Sprint // ...
}

type tickSystem struct {
	stateType *resource.ResourceType[gameState]
}

func (s *tickSystem) Access(fr world.FilterRegistry) *world.AccessConfig {
	return (&world.AccessConfig{}).WritesRes(s.stateType)
}

func (s *tickSystem) Run(w *world.World) {
	state, _ := resource.Get(w.RS(), s.stateType)
	state.tick++
	if state.tick > state.stopAfterTick {
		w.Stop()
	}
}
```

See [`example/basic`](./example/basic) and [`example/logging`](./example/logging) for complete runnable programs.

## Core Concepts

### Entities

An `entity.Entity` is just a `uint` identifier — a lightweight handle with no data of its own. Create one via `World.New()`.

### Components

Components are plain structs holding data. They're registered against a `ComponentStorage` and manipulated through the generic package-level functions:

```go
cs := component.NewComponentStorage()
healthType := component.Register[health](cs)

component.Set(cs, ent, healthType, health{current: 10, max: 10})
h, ok := component.Get(cs, ent, healthType)      // *health, bool
component.Has(cs, ent, healthType)               // bool
component.Remove(cs, ent, healthType)             // bool
component.RemoveAll(cs, ent)                      // strips every component from ent

component.SetMany(cs, ent,
	component.With(healthType, health{current: 5, max: 5}),
	component.With(nameType, name{value: "Goblin"}),
)
```

Internally each component type is backed by a `typedPool[T]`, a sparse-set (dense array + sparse index) giving O(1) operations and tightly packed iteration.

### Archetypes & Queries

Every time an entity's component set changes, it's moved into the matching **archetype** — a bucket of entities sharing an identical component bitset signature. Queries are expressed as `Filter`s (`Require`/`Exclude`) and compiled once via `RegisterFilter`, then reused cheaply on every `Query` call:

```go
filter := component.RegisterFilter(cs, component.NewFilter().
	Require(healthType).
	Exclude(deadType),
)

qr := component.Query(cs, filter)
for qr.Next() {
	h, _ := component.Field(qr, healthType)
	h.current = min(h.current+1, h.max)
}
```

### Resources

Resources hold world-global state that isn't tied to any entity (e.g. a game clock, RNG, config). The API mirrors components:

```go
rs := resource.NewResourceStorage()
clockType := resource.Register[gameState](rs)

resource.Set(rs, clockType, gameState{})
state, _ := resource.Get(rs, clockType)
resource.Has(rs, clockType)
resource.Remove(rs, clockType)
```

### Systems & Access Configs

A `System` is any type implementing:

```go
type System interface {
	Access(fr FilterRegistry) *AccessConfig
	Run(w *World)
}
```

`Access` declares which components/resources the system reads or writes (and lets it register any filters it needs, validated against that declaration). This access information drives the scheduler's automatic parallelization:

```go
func (s *healSystem) Access(fr world.FilterRegistry) *world.AccessConfig {
	cfg := &world.AccessConfig{}
	cfg.Writes(s.healthType)
	s.filter = fr.Register(cfg, component.NewFilter().Require(s.healthType))
	return cfg
}
```

- `Reads` / `Writes` — component access
- `ReadsRes` / `WritesRes` — resource access
- `Exclusive(true)` — the system needs sole access to the world (e.g. it mutates world structure); it will never run in parallel with any other system

### Scheduling

Each `World` has three independent schedulers: `ScheduleStartup` (runs once), `ScheduleUpdate` (runs in a loop until `World.Stop()`), and `ScheduleShutdown` (runs once on exit).

```go
sys1 := w.Sched(world.ScheduleUpdate).Add(world.NewSysConf(&mySystem{}))
w.Sched(world.ScheduleUpdate).Add(world.NewSysConf(&otherSystem{}).After(sys1))
```

- `Before(id)` / `After(id)` — explicit ordering constraints, independent of data access
- `LockThread(hash)` — pin the system to a specific worker (same hash → same worker every run)
- `Add` — register a single system and rebuild execution layers
- `AddMany` — register several systems with a single execution-layer rebuild (cheaper than repeated `Add` calls)

**How scheduling works:** on every rebuild, the scheduler:
1. Builds a dependency graph from `Before`/`After` constraints.
2. Topologically sorts it (deterministically — no dependence on Go map iteration order).
3. Greedily packs each system into the earliest execution layer where it doesn't conflict (shared read/write access, or `Exclusive`) with anything already placed there, and doesn't violate ordering constraints.

At runtime, each layer executes concurrently across the world's worker pool (single-system layers run inline to avoid dispatch overhead), and the scheduler waits for a layer to fully finish before starting the next.

## Package Layout

| Package | Responsibility |
|---|---|
| `entity` | The `Entity` identifier type |
| `component` | Component registration, sparse-set storage, archetype lookup, filters, queries |
| `resource` | Global, entity-independent state storage |
| `world` | `World`, `Scheduler`, `System`, `AccessConfig`, execution-layer building |
| `common/bitset` | Minimal growable bitset used for archetype signatures and access-conflict checks |
| `common/workerpool` | Fixed-size worker pool with per-worker task queues, optional OS-thread locking |
| `common/lazyvalue` | Generic `sync.Once`-backed lazy value, used for lazy logger init |
| `logging` | `slog`-based structured logging helper |

## Design Notes

- Component and resource handles (`ComponentType[T]`, `ResourceType[T]`) are the only way to touch storage — there's no untyped/`any` access path in the public API, so a type mismatch is a compile error, not a runtime panic.
- `AccessConfig` conflict detection is bit-level: component and resource IDs are interleaved into a single bitset (even bits = components, odd bits = resources), so a single `HasAny` check can detect both kinds of conflicts.
- The scheduler's toposort and layer-packing avoid iterating over Go maps for anything order-sensitive, so execution order is fully deterministic across runs given the same registration order.
- `Exclusive` systems (typically entity creation/destruction, or scheduling changes) are always isolated into their own layer.

## Testing & Benchmarks

```bash
go test ./...
go test -bench=. -benchmem ./...
```

The `component` and `world` packages include benchmarks for set/get/has/query operations and for scheduler throughput under different system/conflict topologies.
