# Handoff: NEAT experimental solver for stations-pathfinder

## Purpose

Add an **optional, experimental** train-routing solver based on NEAT
(NeuroEvolution of Augmenting Topologies), gated behind a `--neat` flag.
It must **not** change default behaviour: `go run . <map> <start> <end> <n>`
continues to use the BFS + disjoint-paths + scheduler pipeline. NEAT is a
bonus/research path, clearly labelled as such.

This is a controller-learning reframe of the problem: instead of computing
a plan, we evolve a per-train, per-turn decision policy and let a schedule
emerge from the existing simulator.

## Guardrails / non-negotiables

- Default code path is untouched. NEAT lives entirely behind `--neat`.
- Reuse existing packages; do **not** fork the parser or the simulator's
  legality checks. NEAT replaces only the *decision* half of the scheduler.
- Every NEAT-produced schedule must pass the **same validator** the classical
  path uses (no double-occupied stations, no track reused per turn, no train
  moving twice, all moves along real connections, all trains arrive).
  If a run is invalid or deadlocks, it fails loudly — never emit an illegal schedule.
- A hard per-episode turn cap prevents infinite loops (deadlocked policies).
- Determinism for testing: accept a `--seed` so evolution runs are reproducible.

## Assumed existing packages (verify names before starting)

- `internal/parser` — `ParseFile(path) (*Network, error)`; `Network` with
  `Stations map[string]Station` and `Adjacency map[string][]string`.
- `internal/graph` — `FindPaths` / BFS (classical solver).
- `internal/scheduler` — `Schedule`, `Move`, `Print`. The simulator's
  legality checks live here; factor them out if not already reusable.
- `internal/cli` — `Parse(argv)`; will need a flag-aware variant (see Task 6).

If any of these differ, adapt the interfaces below rather than assuming.

## Proposed package layout

```
internal/
└── neat/
    ├── genome.go      // Task 1: genome = nodes + connections + weights
    ├── network.go     // Task 2: decode genome -> feed-forward evaluator
    ├── features.go    // Task 3: build fixed-size input vector per train
    ├── env.go         // Task 4: episode runner (drives the simulator)
    ├── fitness.go     // Task 4: scoring
    ├── population.go   // Task 5: speciation, reproduction, mutation loop
    ├── config.go      // hyperparameters (pop size, rates, caps)
    └── neat_test.go
```

`main.go` / `internal/cli` gain a `--neat` branch (Task 6).

---

## Task 1 — Genome representation (`genome.go`)

Encode a network's topology and weights, NEAT-style.

```go
type NodeType int
const ( Input NodeType = iota; Hidden; Output; Bias )

type NodeGene struct {
    ID   int
    Type NodeType
}

type ConnGene struct {
    In, Out    int     // node IDs
    Weight     float64
    Enabled    bool
    Innovation int     // historical marking for crossover alignment
}

type Genome struct {
    Nodes []NodeGene
    Conns []ConnGene
    Fitness float64
}
```

Also implement:
- A global innovation counter (shared across the run) so structurally
  identical mutations get the same innovation number.
- Mutation ops: perturb weight, add-connection, add-node (splits an
  existing enabled connection into two, disabling the original).
- Crossover: align parents by innovation number; inherit matching genes
  randomly, disjoint/excess genes from the fitter parent.

Keep this pure and unit-testable — no simulator dependency.

## Task 2 — Genome → evaluator (`network.go`)

Decode a `Genome` into something that maps an input vector to outputs.

```go
type Phenome struct { /* topologically-sorted nodes, weight lookups */ }
func (g *Genome) Decode() *Phenome
func (p *Phenome) Activate(inputs []float64) []float64
```

Feed-forward is enough to start (skip recurrent connections; disallow
cycles in add-connection mutations). Use a bounded activation (tanh or
sigmoid). Verify topological ordering so activation is deterministic.

## Task 3 — Feature encoding (`features.go`)

The critical design surface. Build a **fixed-size** input vector describing
one train's local situation, so the same network works regardless of map size.

Pick `MaxDegree` (e.g. 8). For the train's current station, emit per-neighbour
slots (padded/truncated to `MaxDegree`), each with:
- is-end-station (1/0)
- is-currently-occupied (1/0)
- normalized BFS-distance-to-end of that neighbour (precompute once per map)
- is-start-station (1/0)

Plus global features:
- fraction of trains not yet arrived
- normalized turns elapsed (turn / cap)
- this train's normalized distance travelled

```go
func BuildFeatures(n *parser.Network, distToEnd map[string]int,
    st *SimState, train *Train, maxDegree int) []float64
```

Output layer = `MaxDegree` neighbour-preference outputs + 1 "stay" output.
Document the fixed input/output width; the genome's Input/Output node counts
must match it.

## Task 4 — Environment + fitness (`env.go`, `fitness.go`)

Run one genome through a full episode on a map and score it. **Reuse the
existing simulator's state + legality checks**; only the move *choice* changes.

Per turn, per train (front-most first, or by network preference):
1. `BuildFeatures` for the train.
2. `phenome.Activate` → outputs.
3. Mask illegal moves (occupied intermediate station, nonexistent edge,
   train already moved this turn, track already used this turn).
4. Pick highest-scoring legal move (deterministic tiebreak by neighbour order).
5. Apply via the existing legality-checked mutator.

Stop when all trains arrive **or** the turn cap is hit.

```go
type EpisodeResult struct {
    Arrived      int
    Turns        int
    IllegalTries int
    Deadlocked   bool
    Moves        [][]scheduler.Move
}
func RunEpisode(p *Phenome, n *parser.Network, start, end string,
    trains, turnCap int) EpisodeResult
```

Fitness (tune weights in config):
```
fitness = w_arrive * Arrived
        - w_turns  * Turns
        - w_illegal* IllegalTries
        - w_dead   * (Deadlocked ? 1 : 0)
```
Evaluate each genome on a small **fixed set** of training maps and average,
so evolution doesn't overfit one topology.

## Task 5 — Population & evolution (`population.go`)

Standard NEAT loop:
- Init population (e.g. 150) of minimal genomes (inputs+outputs, no hidden).
- Each generation: evaluate all genomes (Task 4), assign to species by
  topological/compatibility distance, do fitness sharing within species,
  reproduce fittest with mutation + crossover, replace population.
- Track and persist the best genome. Stop after N generations or on a
  fitness threshold.

```go
func Evolve(cfg Config, maps []TrainingMap) *Genome   // returns best
```

Speciation is what makes NEAT NEAT — don't skip it, or new structural
mutations die before they're tuned.

## Task 6 — CLI wiring (`cli` / `main.go`)

Add flag parsing that preserves default behaviour exactly:

- `go run . <map> <start> <end> <n>` → classical pipeline (unchanged).
- `go run . --neat [--seed=N] [--generations=N] <map> <start> <end> <n>`
  → train (or load) a NEAT policy, run one episode on the target map,
  validate the schedule, and either `Print` it or exit with `Error` if invalid.

Keep flag handling out of the core `cli.Parse` contract if it complicates it;
a thin wrapper in `main.go` that strips `--flags` before calling `Parse` is fine.
All errors still go to stderr prefixed `Error:`, non-zero exit.

## Task 7 — Tests (`neat_test.go`)

- Genome mutation/crossover unit tests (innovation alignment, add-node
  disables the split connection, no duplicate innovations).
- Feed-forward determinism: same inputs → same outputs.
- Episode legality: assert `RunEpisode` output passes the shared validator
  on random small maps (fuzz).
- Smoke convergence: on the 4-station README map with 4 trains, evolution
  should reach a valid schedule within a bounded generation budget
  (mark this test `-short`-skippable; it's slow and probabilistic).

## Suggested build/run notes for the README

- NEAT is experimental; enable with `--neat`. It approximates and may be
  slow; it is not the default solver and carries no optimality guarantee.
- Consider persisting the best genome to a file so `--neat` can reuse a
  trained policy instead of evolving from scratch each run.

## Order of work

1 → 2 → 3 → 4 → 5 in sequence (each builds on the prior).
6 and 7 can proceed in parallel once 4 exists. Task 3 is the highest-risk
design step — get the feature vector reviewed before building 4/5 on top of it.
