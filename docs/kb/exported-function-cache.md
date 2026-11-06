# Caching the exported functions: the delta

This page measures one change to `ohm/grammar.go` on the branch
`perf-cache-exported-functions`, from `39a1186`, on 2026-11-05. It
decides nothing: the change waits for review. The question is the
fixed cost of a match, for a host that parses many short texts one at
a time.

## The change

Before, each `Match` called `module.ExportedFunction("match")`, and
each `GetCstRoot` called it for `getSpacesLenAt`, `bindingsAt` and
`getBindingsLength`. wazero's `ExportedFunction` builds a new
`api.Function` on every call, and each one makes a call engine with a
stack of its own, about 12 KB. So a match with its CST root made four
call engines, 47 KB, and threw them away.

After, `Grammar.export(name)` looks each function up once and keeps it
in `Grammar.exports`. `readOffset` and `writeOffset` keep the
`__offset` global the same way. An `api.Function` may be called again
and again from one goroutine, and a `Grammar` is used from one
goroutine already. The host functions, `fillInputBuffer`,
`matchUnicodeChar` and `matchCaseInsensitive`, call no export, so no
cached function is entered while it runs. The API does not change.

`readPos`, `readRightmostFailurePos` and the failure path still call
`ExportedGlobal` per match. Those are small wrappers, not call
engines; they can be cached the same way if they show in a profile.

## How it was measured

- **The benchmarks** are `ohm/match_bench_test.go`, new on the branch:
  the arithmetic grammar of `examples/generic-methods`, so they need
  no generated file. Each runs on one grammar made before its timer;
  `BenchmarkMatchCST_Parallel` runs one grammar per goroutine.
- **The baseline** is a detached worktree of `39a1186` with the same
  benchmark file copied in.
- **Six rounds**, old and new alternated in each round, on the 8-core
  x86_64 VM, Go 1.27.1. Another test ran on the machine at the same
  time, so each number is higher than on an idle machine; the rounds
  alternate so that both sides met the same load. Each cell is the
  median of 6. benchstat was not available, so there is no p-value;
  the ranges below do not overlap for any row marked as changed.

```sh
git worktree add --detach /tmp/ohm-go-base 39a1186
cp ohm/match_bench_test.go /tmp/ohm-go-base/ohm/
(cd /tmp/ohm-go-base/ohm && go test -run '^$' -bench . -benchmem .)   # before
(cd ohm && go test -run '^$' -bench . -benchmem .)                    # after
```

## ohm's own benchmarks

| benchmark           | before  | after   | time | bytes before | bytes after | allocs before | allocs after |
|---------------------|---------|---------|------|--------------|-------------|---------------|--------------|
| `NewGrammar`        | 5.79 ms | 5.95 ms | +3%  | 1.1 MB       | 1.1 MB      | 2 855         | 2 855        |
| `Match_Tiny`        | 5.7 µs  | 3.7 µs  | -34% | 12.0 KB      | 333 B       | 13            | 11           |
| `MatchCST_Tiny`     | 12.7 µs | 4.0 µs  | -68% | 47.1 KB      | 536 B       | 25            | 17           |
| `MatchCST_100B`     | 33.9 µs | 23.3 µs | -31% | 47.8 KB      | 1.2 KB      | 26            | 18           |
| `MatchCST_10KB`     | 1.87 ms | 1.86 ms | -1%  | 116.2 KB     | 69.8 KB     | 26            | 18           |
| `Match_Failure`     | 29.7 µs | 17.2 µs | -42% | 60.0 KB      | 1.7 KB      | 82            | 72           |
| `MatchCST_Parallel` | 15.0 µs | 1.2 µs  | -92% | 47.2 KB      | 546 B       | 25            | 17           |

The ranges over the six rounds:

| benchmark           | before, µs   | after, µs    |
|---------------------|--------------|--------------|
| `Match_Tiny`        | 5.4 to 6.2   | 3.6 to 4.0   |
| `MatchCST_Tiny`     | 12.2 to 13.8 | 3.7 to 4.5   |
| `MatchCST_100B`     | 30.5 to 77.2 | 22.6 to 24.2 |
| `Match_Failure`     | 26.9 to 33.1 | 16.3 to 18.0 |
| `MatchCST_Parallel` | 14.4 to 15.8 | 1.2 to 1.7   |

## What it says

- **The fixed cost of a match falls by about 11 µs and 46 KB.** A
  3-byte match with its CST root goes from 12.7 µs to 4.0 µs. The
  bytes per match fall from 47 KB to about 0.5 KB, so nearly all of
  the old garbage was the four call engines.
- **A small input gains most; a large one gains nothing.** The fixed
  cost is 68% of a 3-byte match and 1% of a 10 KB one. A host that
  parses one whole document sees no change; a host that parses many
  small texts sees a third to a half off each.
- **The grammars now scale with the cores.** Eight grammars in
  parallel did a tiny match every 15.0 µs of wall time before, slower
  than one grammar alone; the garbage kept the collector busy. After,
  they do one every 1.2 µs, 3.3 times one grammar's 4.0 µs.
- **A failure's report gains as much**, 42%: its four functions came
  through the same lookup.
- **`NewGrammar` does not change.** The cache fills on first use.

## Checks

- `go vet` of `ohm` is clean; the tests of `ohm`, `ohm-cli` and
  `examples` fail in the same three places before and after: `es5.wasm`
  and its input files are not in this checkout, and `TestTxtar`'s
  setup. `examples/generic-methods` passes.
