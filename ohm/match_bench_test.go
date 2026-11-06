package ohm

// Benchmarks of a match's fixed cost: many small inputs on one grammar,
// as a host that parses one short text at a time makes them. They use the
// arithmetic grammar of examples/generic-methods, so they need no
// generated file. docs/kb/exported-function-cache.md holds the
// numbers before and after the exported functions were cached.
//
//	go test -run '^$' -bench . -benchmem -count 6 ./ohm

import (
	"context"
	"os"
	"strings"
	"testing"
)

const arithWasm = "../examples/generic-methods/arith.wasm"

// benchArith is one grammar for a benchmark, made before its timer.
func benchArith(b *testing.B) *Grammar {
	b.Helper()
	var wasm, err = os.ReadFile(arithWasm)
	if err != nil {
		b.Fatalf("reading %s: %v", arithWasm, err)
	}
	g, err := NewGrammar(context.Background(), wasm)
	if err != nil {
		b.Fatalf("instantiating grammar: %v", err)
	}
	b.Cleanup(func() { _ = g.Close() })
	return g
}

// longExp is an expression of about n bytes.
func longExp(n int) string {
	var sb strings.Builder
	sb.WriteString("x1")
	for sb.Len() < n {
		sb.WriteString(" + (a2 * 34 - b5 / 6)")
	}
	return sb.String()
}

// matchOnce is a match of input from Exp, closed, failing the benchmark
// on a failed match.
func matchOnce(b *testing.B, g *Grammar, input string, cst bool) {
	var r, err = g.Match(input, "Exp")
	if err != nil {
		b.Fatal(err)
	}
	if !r.Succeeded() {
		b.Fatalf("no match: %q", input)
	}
	if cst {
		if _, err = r.GetCstRoot(); err != nil {
			b.Fatal(err)
		}
	}
	r.Close()
}

// BenchmarkNewGrammar is a grammar compiled and instantiated: what a
// host pays once per grammar it keeps.
func BenchmarkNewGrammar(b *testing.B) {
	var wasm, err = os.ReadFile(arithWasm)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		g, err := NewGrammar(context.Background(), wasm)
		if err != nil {
			b.Fatal(err)
		}
		_ = g.Close()
	}
}

// BenchmarkMatch_Tiny is the match of a 3-byte input: the fixed cost.
func BenchmarkMatch_Tiny(b *testing.B) {
	var g = benchArith(b)
	for b.Loop() {
		matchOnce(b, g, "1+2", false)
	}
}

// BenchmarkMatchCST_Tiny adds the CST's root, as every host that builds
// a tree from the match reads it.
func BenchmarkMatchCST_Tiny(b *testing.B) {
	var g = benchArith(b)
	for b.Loop() {
		matchOnce(b, g, "1+2", true)
	}
}

// BenchmarkMatchCST_100B is a short arithmetic expression.
func BenchmarkMatchCST_100B(b *testing.B) {
	var (
		g     = benchArith(b)
		input = longExp(100)
	)
	b.SetBytes(int64(len(input)))
	for b.Loop() {
		matchOnce(b, g, input, true)
	}
}

// BenchmarkMatchCST_10KB is a document-sized input, where the fixed
// cost is a small part.
func BenchmarkMatchCST_10KB(b *testing.B) {
	var (
		g     = benchArith(b)
		input = longExp(10_000)
	)
	b.SetBytes(int64(len(input)))
	for b.Loop() {
		matchOnce(b, g, input, true)
	}
}

// BenchmarkMatch_Failure is a failed match and its rightmost failures,
// what a host reads to say what was expected.
func BenchmarkMatch_Failure(b *testing.B) {
	var g = benchArith(b)
	for b.Loop() {
		var r, err = g.Match("1+", "Exp")
		if err != nil {
			b.Fatal(err)
		}
		if r.Succeeded() {
			b.Fatal("matched")
		}
		if _, err = r.RightmostFailures(); err != nil {
			b.Fatal(err)
		}
		r.Close()
	}
}

// BenchmarkMatchCST_Parallel is the tiny match on one grammar per
// goroutine: a host's workers. The garbage per match is what keeps it
// from scaling with the cores.
func BenchmarkMatchCST_Parallel(b *testing.B) {
	var wasm, err = os.ReadFile(arithWasm)
	if err != nil {
		b.Fatal(err)
	}
	b.RunParallel(func(pb *testing.PB) {
		g, err := NewGrammar(context.Background(), wasm)
		if err != nil {
			b.Error(err)
			return
		}
		defer g.Close()
		for pb.Next() {
			var r, err = g.Match("1+2", "Exp")
			if err != nil || !r.Succeeded() {
				b.Error("match failed")
				return
			}
			if _, err = r.GetCstRoot(); err != nil {
				b.Error(err)
				return
			}
			r.Close()
		}
	})
}
