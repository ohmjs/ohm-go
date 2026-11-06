package ohm

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// Needs to manually be kept in sync (updated) as packages/compiler changes.
// The cli uses the head of the list is the recommended tag when generating a generate command (eg docker run ohmjs/ohm:<version>).
var acceptedVersions = []string{
	// "18.0.0-beta.16",
	"18.0.0-beta.15",
	"18.0.0-beta.14",
	"18.0.0-beta.13",
}

// Grammar is a Go implementation of the JavaScript Grammar class from miniohm.
type Grammar struct {
	runtime         wazero.Runtime
	module          api.Module
	input           string
	inputUTF16      []uint16 // UTF-16 code units of the current input
	ctx             context.Context
	ruleIds         map[string]int
	ruleNames       []string
	strings         []string // strings table from the custom section
	compilerVersion []string // version string from the custom section
	resultStack     []*MatchResult
	metadata        map[string]string
	// exports holds each exported function once it is looked up, so a
	// match makes no call engine of its own: wazero's ExportedFunction
	// builds a new one, with its own stack, on every call (about 12 KB
	// each, four per match with its CST). An api.Function is safe to
	// call again from one goroutine, which is all a Grammar allows.
	exports map[string]api.Function
	// offset is the __offset global, looked up once.
	offset api.MutableGlobal
}

// MatchingDockerImageTags, list of docker image tags which generate wasm parsers which work with this runtime version.
func (*Grammar) MatchingDockerImageTags() []string {
	return acceptedVersions
}

func (g *Grammar) Metadata(k string) string {
	return g.metadata[k]
}

// GetModule returns the WebAssembly module
func (g *Grammar) GetModule() api.Module {
	return g.module
}

// NewGrammar compiles and instantiates a grammar from the given Wasm bytes.
// This parallels Grammar.instantiate() in the JS API.
func NewGrammar(ctx context.Context, wasmBytes []byte) (*Grammar, error) {
	config := wazero.NewRuntimeConfig().WithCustomSections(true)
	g := &Grammar{
		runtime: wazero.NewRuntimeWithConfig(ctx, config),
		ctx:     ctx,
		ruleIds: make(map[string]int),
	}
	// Create the env module with the abort function
	_, err := g.runtime.NewHostModuleBuilder("env").
		NewFunctionBuilder().
		WithFunc(func(a, b, c, d int32) {
			panic("WebAssembly module aborted execution")
		}).
		Export("abort").
		Instantiate(g.ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create env module: %v", err)
	}
	// Create the ohmRuntime module with required host functions
	// Note: referring to a method, without calling it is a function with the receiver curried.
	_, err = g.runtime.NewHostModuleBuilder("ohmRuntime").
		NewFunctionBuilder().WithFunc(g.fillInputBuffer).Export("fillInputBuffer").
		NewFunctionBuilder().WithFunc(g.matchUnicodeChar).Export("matchUnicodeChar").
		NewFunctionBuilder().WithFunc(g.matchCaseInsensitive).Export("matchCaseInsensitive").
		Instantiate(g.ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create ohmRuntime module: %v", err)
	}
	// Compile the module to access the custom sections
	compiledModule, err := g.runtime.CompileModule(g.ctx, wasmBytes)
	if err != nil {
		return nil, fmt.Errorf("error compiling module: %v", err)
	}
	// Parse custom sections
	customSections := compiledModule.CustomSections()
	if customSections == nil {
		return nil, fmt.Errorf("no custom sections found in module")
	}
	for _, section := range customSections {
		switch section.Name() {
		case "ruleNames":
			g.ruleNames, err = parseLEB128Strings(section.Data())
			if err != nil {
				return nil, fmt.Errorf("failed to parse ruleNames: %v", err)
			}
		case "strings":
			g.strings, err = parseLEB128Strings(section.Data())
			if err != nil {
				return nil, fmt.Errorf("failed to parse strings: %v", err)
			}
		case "version":
			g.compilerVersion, err = parseLEB128Strings(section.Data())
			if err != nil {
				return nil, fmt.Errorf("failed to parse version: %v", err)
			}
		case "metadata":
			md, err := parseLEB128Strings(section.Data())
			if err != nil {
				return nil, fmt.Errorf("failed to parse version: %v", err)
			}
			g.metadata = make(map[string]string)
			for _, entry := range md {
				k, v, _ := strings.Cut(entry, ":")
				g.metadata[k] = v
			}
		}
	}
	if g.compilerVersion == nil {
		return nil, fmt.Errorf("Using a .wasm file compiled with an incompatible compiler version. Required custom section 'version' not found.")
	}
	versionMatches := false
outter:
	for _, acceptVersion := range g.MatchingDockerImageTags() {
		for _, compilerVersion := range g.compilerVersion {
			if compilerVersion == acceptVersion {
				versionMatches = true
				break outter
			}
		}
	}
	if !versionMatches {
		return nil, fmt.Errorf("Compiler version(s) no match found. Accepted: '%v'. Found: '%v'",
			strings.Join(g.MatchingDockerImageTags(), ", "), strings.Join(g.compilerVersion, ", "),
		)
	}
	if g.ruleNames == nil {
		return nil, fmt.Errorf("required custom section 'ruleNames' not found")
	}
	// Instantiate the module
	g.module, err = g.runtime.InstantiateModule(g.ctx, compiledModule, wazero.NewModuleConfig())
	if err != nil {
		return nil, fmt.Errorf("error instantiating module: %v", err)
	}
	// Build the ruleIds map
	g.ruleIds = make(map[string]int, len(g.ruleNames))
	for i, name := range g.ruleNames {
		g.ruleIds[name] = i
	}
	return g, nil
}

// parseLEB128Strings parses a LEB128-encoded vector of strings from a custom section.
// Used for both ruleNames and strings sections.
func parseLEB128Strings(data []byte) ([]string, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty custom section data")
	}
	numUint64, bytesRead := binary.Uvarint(data)
	if bytesRead <= 0 {
		return nil, fmt.Errorf("failed to read count: %v", io.ErrUnexpectedEOF)
	}
	if numUint64 > uint64(^uint32(0)) {
		return nil, fmt.Errorf("count exceeds maximum uint32 value")
	}
	num := uint32(numUint64)
	data = data[bytesRead:]
	result := make([]string, num)
	for i := uint32(0); i < num; i++ {
		lenUint64, bytesRead := binary.Uvarint(data)
		if bytesRead <= 0 {
			return nil, fmt.Errorf("failed to read string length: %v", io.ErrUnexpectedEOF)
		}
		if lenUint64 > uint64(^uint32(0)) {
			return nil, fmt.Errorf("string length exceeds maximum uint32 value")
		}
		strLen := uint32(lenUint64)
		data = data[bytesRead:]
		if uint64(len(data)) < uint64(strLen) {
			return nil, fmt.Errorf("buffer too small to read string bytes")
		}
		result[i] = string(data[:strLen])
		data = data[strLen:]
	}
	return result, nil
}

/*
 * Wasm heap memory management
 * ===========================
 *
 * The Wasm module uses a bump-pointer allocator (AssemblyScript's "stub"
 * runtime). Each match() call allocates a memo table and CST nodes on
 * the Wasm heap. There is no way to free individual allocations — you
 * can only reset the bump pointer.
 *
 * To allow incremental freeing, we exploit two facts:
 *
 *   1. MatchResult disposal is LIFO — you must dispose the most recent
 *      result first (enforced by Dispose).
 *
 *   2. Allocations for match N are always contiguous and sit above
 *      match N-1's allocations on the heap.
 *
 * Before each match, we snapshot the bump pointer (`__offset`) as a
 * "watermark" and store it on the MatchResult. On dispose, we reset the
 * bump pointer to that watermark, freeing exactly that match's
 * allocations while keeping earlier results intact.
 */

// export is the module's exported function name, looked up once and
// kept; nil when the module exports none of that name, as
// ExportedFunction answers.
func (g *Grammar) export(name string) api.Function {
	if f, ok := g.exports[name]; ok {
		return f
	}
	if g.exports == nil {
		g.exports = make(map[string]api.Function, 8)
	}
	f := g.module.ExportedFunction(name)
	g.exports[name] = f
	return f
}

// offsetGlobal is the __offset global, looked up once and kept.
func (g *Grammar) offsetGlobal() api.MutableGlobal {
	if g.offset == nil {
		g.offset = g.module.ExportedGlobal("__offset").(api.MutableGlobal)
	}
	return g.offset
}

// readOffset reads the __offset global (bump-pointer allocator position).
func (g *Grammar) readOffset() uint64 {
	return g.offsetGlobal().Get()
}

// writeOffset sets the __offset global (bump-pointer allocator position).
func (g *Grammar) writeOffset(val uint64) {
	g.offsetGlobal().Set(val)
}

// Match matches the input against the grammar, using the given start rule
// (or the grammar's default start rule if none is specified).
// Returns a MatchResult that can be inspected for success/failure and CST access.
// The caller must call Close() on the result when done.
func (g *Grammar) Match(input string, startRule ...string) (*MatchResult, error) {
	g.input = input
	g.inputUTF16 = utf16.Encode([]rune(input))
	// Resolve the rule ID
	var ruleId uint64
	startExpr := ""
	if len(startRule) > 0 && startRule[0] != "" {
		startExpr = startRule[0]
		id, ok := g.ruleIds[startExpr]
		if !ok {
			return nil, fmt.Errorf("rule not found: %s", startExpr)
		}
		ruleId = uint64(id)
	}
	// Snapshot the heap bump pointer before the match.
	heapWatermark := g.readOffset()
	// Call match(inputLength, startRuleId)
	matchFunc := g.export("match")
	if matchFunc == nil {
		return nil, fmt.Errorf("match function not exported by module")
	}
	inputLength := uint64(len(g.inputUTF16))
	results, err := matchFunc.Call(g.ctx, inputLength, ruleId)
	if err != nil {
		return nil, fmt.Errorf("error calling match function: %v", err)
	}
	result := &MatchResult{
		grammar:             g,
		input:               input,
		inputUTF16:          g.inputUTF16,
		succeeded:           results[0] != 0,
		startExpr:           startExpr,
		startRuleId:         int(ruleId),
		heapWatermark:       heapWatermark,
		rightmostFailurePos: g.readRightmostFailurePos(),
	}
	g.resultStack = append(g.resultStack, result)
	return result, nil
}

// MatchResult holds the result of matching input against a grammar.
// The caller must call Close() when done to free the CST memory.
// Disposal is LIFO: the most recent MatchResult must be disposed first.
type MatchResult struct {
	grammar       *Grammar
	input         string
	inputUTF16    []uint16
	succeeded     bool
	startExpr     string
	startRuleId   int // the rule id passed to match; recordFailures needs it
	heapWatermark uint64
	// rightmostFailurePos is the Wasm global after this match, in UTF-16
	// code units. The next match overwrites the global, so it is kept here.
	rightmostFailurePos int
	// failures caches the result of RightmostFailures. It is nil until the
	// first call, and stays valid after Close.
	failures []Failure
	closed   bool // set by Close; RightmostFailures needs it for its error
}

// Succeeded returns true if the match was successful.
func (r *MatchResult) Succeeded() bool { return r.succeeded }

// Failed returns true if the match was unsuccessful.
func (r *MatchResult) Failed() bool { return !r.succeeded }

// Input returns the input string that was matched.
func (r *MatchResult) Input() string { return r.input }

// RightmostFailurePosition returns the UTF-16 offset of the rightmost
// failure. It mirrors the miniohm method of the same name.
// On a successful match it returns the end of the input.
// It is valid after Close.
func (r *MatchResult) RightmostFailurePosition() int {
	if r.succeeded {
		return len(r.inputUTF16)
	}
	return r.rightmostFailurePos
}

// FailurePosition returns the rightmost failure as a Position.
// On a successful match it returns the end of the input.
// It is valid after Close.
func (r *MatchResult) FailurePosition() Position {
	return positionAt(r.input, r.RightmostFailurePosition())
}

// Err returns nil when the match succeeded, else a *MatchError.
// When the result is the most recent, Err calls RightmostFailures and fills
// MatchError.Expected. Else Expected comes from the cache, or is nil when
// RightmostFailures was not called before the next Match or Close.
// See error-reporting prd section 8.
func (r *MatchResult) Err() error {
	if r.succeeded {
		return nil
	}
	merr := &MatchError{
		Input: r.input,
		Pos:   r.FailurePosition(),
	}
	if r.failures != nil || r.isMostRecent() {
		if expected, err := r.Expected(); err == nil {
			merr.Expected = expected
		}
	}
	return merr
}

// isMostRecent reports whether r is open and on top of the result stack.
func (r *MatchResult) isMostRecent() bool {
	stack := r.grammar.resultStack
	return !r.closed && len(stack) > 0 && stack[len(stack)-1] == r
}

// assertMostRecent returns an error when r is closed or is not the most
// recent result. The text follows miniohm _assertMostRecent.
func (r *MatchResult) assertMostRecent(method string) error {
	if r.closed {
		return fmt.Errorf("cannot access %s after the MatchResult is closed; "+
			"access failure information before calling Close()", method)
	}
	if !r.isMostRecent() {
		return fmt.Errorf("cannot call %s on a MatchResult that is not the most recent match; "+
			"failure information is only available before a subsequent Match() call", method)
	}
	return nil
}

// RightmostFailures returns every failure recorded at the rightmost
// failure position, fluffy ones included, in the order of first
// recording. Duplicates are merged by Text; a merged failure is fluffy
// only when every copy is fluffy, as in miniohm getRightmostFailures.
//
// The first call parses the input a second time with the Wasm
// recordFailures export, so the result must be the most recent and not
// closed. The second parse allocates above this result's heap watermark;
// Close frees it. Later calls, also after Close, return the cache.
// See error-reporting prd sections 7 and 8.
func (r *MatchResult) RightmostFailures() ([]Failure, error) {
	if r.failures != nil {
		return r.failures, nil
	}
	if r.succeeded {
		return nil, fmt.Errorf("cannot get the failures of a successful MatchResult")
	}
	if err := r.assertMostRecent("RightmostFailures()"); err != nil {
		return nil, err
	}
	g := r.grammar
	exports := make(map[string]api.Function, 4)
	for _, name := range []string{"recordFailures", "getRecordedFailuresLength", "recordedFailuresAt", "isFluffy"} {
		exports[name] = g.export(name)
		if exports[name] == nil {
			return nil, fmt.Errorf("%s function not exported by module", name)
		}
	}
	// recordFailures calls fillInputBuffer again. A Match that failed
	// before it called the Wasm may have replaced the grammar's input.
	g.input = r.input
	g.inputUTF16 = r.inputUTF16
	// miniohm passes ruleNames[0]; this passes the rule that Match used.
	_, err := exports["recordFailures"].Call(g.ctx, uint64(len(r.inputUTF16)), uint64(r.startRuleId))
	if err != nil {
		return nil, fmt.Errorf("error calling recordFailures: %v", err)
	}
	lenResults, err := exports["getRecordedFailuresLength"].Call(g.ctx)
	if err != nil {
		return nil, fmt.Errorf("error calling getRecordedFailuresLength: %v", err)
	}
	n := int(int32(lenResults[0]))
	failures := make([]Failure, 0, n)
	index := make(map[string]int, n) // Text -> index in failures
	for i := 0; i < n; i++ {
		idResults, err := exports["recordedFailuresAt"].Call(g.ctx, uint64(i))
		if err != nil {
			return nil, fmt.Errorf("error calling recordedFailuresAt(%d): %v", i, err)
		}
		fluffyResults, err := exports["isFluffy"].Call(g.ctx, uint64(i))
		if err != nil {
			return nil, fmt.Errorf("error calling isFluffy(%d): %v", i, err)
		}
		id := int(int32(idResults[0]))
		fluffy := fluffyResults[0] != 0
		if id < 0 || id >= len(g.strings) {
			return nil, fmt.Errorf("failure id %d out of range of the strings section", id)
		}
		text := g.strings[id]
		if j, ok := index[text]; ok {
			failures[j].Fluffy = failures[j].Fluffy && fluffy
			continue
		}
		index[text] = len(failures)
		failures = append(failures, Failure{Expected: classify(id, text), Fluffy: fluffy})
	}
	r.failures = failures
	return failures, nil
}

// Expected returns the next valid tokens: the non-fluffy failures of
// RightmostFailures, in the same order. It has the same lifetime rules.
// The slice is empty, not nil, when every failure is fluffy. It does not
// fall back to the fluffy failures then, as miniohm does not; a caller
// that wants them uses RightmostFailures.
// See error-reporting prd section 11.1 and docs/kb/ohm-failure-recording.md.
func (r *MatchResult) Expected() ([]Expected, error) {
	failures, err := r.RightmostFailures()
	if err != nil {
		return nil, err
	}
	expected := make([]Expected, 0, len(failures))
	for _, f := range failures {
		if !f.Fluffy {
			expected = append(expected, f.Expected)
		}
	}
	return expected, nil
}

// ExpectedText joins the texts of Expected as miniohm getExpectedText
// does: "a", "a or b", "a, b, or c".
func (r *MatchResult) ExpectedText() (string, error) {
	expected, err := r.Expected()
	if err != nil {
		return "", err
	}
	return expectedText(expected), nil
}

// Dispose frees the CST memory for this match result by resetting the
// bump-pointer allocator to the watermark recorded before this match.
// Disposal is LIFO: the most recent MatchResult must be disposed first.
func (r *MatchResult) Close() {
	g := r.grammar
	stack := g.resultStack
	if len(stack) == 0 || stack[len(stack)-1] != r {
		panic("You can only Close() the most recent MatchResult")
	}
	g.resultStack = stack[:len(stack)-1]
	g.writeOffset(r.heapWatermark)
	r.closed = true
}

func (r *MatchResult) cstContext() *cstContext {
	g := r.grammar
	spacesFunc := g.export("getSpacesLenAt")
	var getSpacesLenAt func(pos int) int
	if spacesFunc != nil {
		getSpacesLenAt = func(pos int) int {
			results, err := spacesFunc.Call(g.ctx, uint64(pos))
			if err != nil {
				return -1
			}
			return int(int32(results[0]))
		}
	}
	return &cstContext{
		ruleNames:      g.ruleNames,
		memory:         g.module.Memory(),
		inputUTF16:     r.inputUTF16,
		getSpacesLenAt: getSpacesLenAt,
	}
}

// GetCstRoot returns the root CST node by using bindingsAt(0) and handling
// the $spaces leading node, mirroring miniohm.ts _getCstRoot.
func (r *MatchResult) GetCstRoot() (Node, error) {
	g := r.grammar
	ctx := r.cstContext()
	bindingsAtFunc := g.export("bindingsAt")
	if bindingsAtFunc == nil {
		return nil, fmt.Errorf("bindingsAt function not exported")
	}
	getBindingsLengthFunc := g.export("getBindingsLength")
	if getBindingsLengthFunc == nil {
		return nil, fmt.Errorf("getBindingsLength function not exported")
	}
	// Get first binding
	results, err := bindingsAtFunc.Call(g.ctx, 0)
	if err != nil {
		return nil, fmt.Errorf("error calling bindingsAt(0): %v", err)
	}
	firstNode := newCstNode(ctx, uint32(results[0]), 0)
	if firstNode.CtorName() != "$spaces" {
		return firstNode, nil
	}
	// If first node is $spaces, the actual root is at binding 1
	lenResults, err := getBindingsLengthFunc.Call(g.ctx)
	if err != nil {
		return nil, fmt.Errorf("error calling getBindingsLength: %v", err)
	}
	if lenResults[0] <= 1 {
		return nil, fmt.Errorf("expected more than 1 binding, got %d", lenResults[0])
	}
	results, err = bindingsAtFunc.Call(g.ctx, 1)
	if err != nil {
		return nil, fmt.Errorf("error calling bindingsAt(1): %v", err)
	}
	return newCstNode(ctx, uint32(results[0]), firstNode.MatchLength()), nil
}

// GetAllBindings returns all top-level binding nodes from the match.
// For syntactic start rules, this is [$spaces, root].
// For lexical start rules, this is just [root].
func (r *MatchResult) GetAllBindings() ([]Node, error) {
	g := r.grammar
	ctx := r.cstContext()
	bindingsAtFunc := g.export("bindingsAt")
	if bindingsAtFunc == nil {
		return nil, fmt.Errorf("bindingsAt function not exported")
	}
	getBindingsLengthFunc := g.export("getBindingsLength")
	if getBindingsLengthFunc == nil {
		return nil, fmt.Errorf("getBindingsLength function not exported")
	}
	lenResults, err := getBindingsLengthFunc.Call(g.ctx)
	if err != nil {
		return nil, fmt.Errorf("error calling getBindingsLength: %v", err)
	}
	numBindings := int(lenResults[0])
	// Determine leading spaces offset (for syntactic start rules in pos-only mode,
	// there is no $spaces binding, but the root node starts after leading spaces).
	startIdx := 0
	if ctx.getSpacesLenAt != nil {
		spacesLen := ctx.getSpacesLenAt(0)
		if spacesLen > 0 {
			startIdx = spacesLen
		}
	}
	nodes := make([]Node, numBindings)
	for i := 0; i < numBindings; i++ {
		results, err := bindingsAtFunc.Call(g.ctx, uint64(i))
		if err != nil {
			return nil, fmt.Errorf("error calling bindingsAt(%d): %v", i, err)
		}
		node := newCstNode(ctx, uint32(results[0]), startIdx)
		nodes[i] = node
		startIdx += node.MatchLength()
	}
	return nodes, nil
}

// GetRuleNames returns the list of rule names in the grammar
func (g *Grammar) GetRuleNames() []string {
	return g.ruleNames
}

// readPos reads the `pos` global from the Wasm module
func (g *Grammar) readPos() uint32 {
	posGlobal := g.module.ExportedGlobal("pos")
	if posGlobal == nil {
		return 0
	}
	return uint32(posGlobal.Get())
}

// readRightmostFailurePos reads the `rightmostFailurePos` global (an i32) from
// the Wasm module. It returns -1 when the module does not export it.
func (g *Grammar) readRightmostFailurePos() int {
	global := g.module.ExportedGlobal("rightmostFailurePos")
	if global == nil {
		return -1
	}
	return int(int32(global.Get()))
}

// writePos writes to the `pos` global in the Wasm module
func (g *Grammar) writePos(val uint32) {
	posGlobal := g.module.ExportedGlobal("pos")
	if posGlobal == nil {
		return
	}
	posGlobal.(api.MutableGlobal).Set(uint64(val))
}

// fillInputBuffer writes UTF-16LE code units to the dest pointer provided by the Wasm module.
func (g *Grammar) fillInputBuffer(ctx context.Context, mod api.Module, dest, length uint32) uint32 {
	memory := mod.Memory()
	if memory == nil {
		panic("WebAssembly module has no memory")
	}
	// Write UTF-16LE code units
	numUnits := uint32(len(g.inputUTF16))
	if length < numUnits {
		numUnits = length
	}
	for i := uint32(0); i < numUnits; i++ {
		offset := dest + i*2
		memory.WriteUint16Le(offset, g.inputUTF16[i])
	}
	return numUnits
}

// unicodeCategoryBitmapMap maps bit positions in the category bitmap to
// Unicode categories and properties that the Ohm runtime can match.
var unicodeCategoryBitmapMap = map[int]func(rune) bool{
	0:  func(r rune) bool { return unicode.IsLetter(r) },       // Lu|Ll|Lt|Lm|Lo
	1:  func(r rune) bool { return unicode.Is(unicode.Nl, r) }, // Nl
	2:  func(r rune) bool { return unicode.Is(unicode.Mn, r) }, // Mn
	3:  func(r rune) bool { return unicode.Is(unicode.Mc, r) }, // Mc
	4:  func(r rune) bool { return unicode.Is(unicode.Nd, r) }, // Nd
	5:  func(r rune) bool { return unicode.Is(unicode.Pc, r) }, // Pc
	6:  func(r rune) bool { return unicode.IsUpper(r) },        // Lu
	7:  func(r rune) bool { return unicode.IsLower(r) },        // Ll
	8:  func(r rune) bool { return unicode.Is(unicode.Lt, r) }, // Lt
	9:  func(r rune) bool { return unicode.Is(unicode.Lm, r) }, // Lm
	10: func(r rune) bool { return unicode.Is(unicode.Lo, r) }, // Lo
}

// matchUnicodeChar matches a character at the current `pos` against a Unicode category bitmap.
// Reads `pos` from the Wasm global, advances it on success.
func (g *Grammar) matchUnicodeChar(ctx context.Context, mod api.Module, categoryBitmap uint32) uint32 {
	pos := g.readPos()
	if int(pos) >= len(g.inputUTF16) {
		return 0
	}
	// Decode the rune at pos (may be a surrogate pair)
	codeUnit := g.inputUTF16[pos]
	var r rune
	var advance uint32 = 1
	if utf16.IsSurrogate(rune(codeUnit)) && int(pos+1) < len(g.inputUTF16) {
		r = utf16.DecodeRune(rune(codeUnit), rune(g.inputUTF16[pos+1]))
		advance = 2
	} else {
		r = rune(codeUnit)
	}
	// Check each category bit
	for bit := 0; bit < 32; bit++ {
		if categoryBitmap&(1<<uint(bit)) != 0 {
			if fn, ok := unicodeCategoryBitmapMap[bit]; ok && fn(r) {
				g.writePos(pos + advance)
				return 1
			}
		}
	}
	return 0
}

// matchCaseInsensitive performs case-insensitive matching of the string at stringIdx
// against the input at the current `pos`.
func (g *Grammar) matchCaseInsensitive(ctx context.Context, mod api.Module, stringIdx uint32) uint32 {
	if int(stringIdx) >= len(g.strings) {
		return 0
	}
	str := g.strings[stringIdx]
	pos := g.readPos()
	// Build a regex for case-insensitive match
	pattern := "(?i)" + regexp.QuoteMeta(str)
	re := regexp.MustCompile(pattern)
	// Convert input from pos onward back to a Go string for matching
	remaining := g.inputUTF16[pos:]
	remainingStr := string(utf16.Decode(remaining))
	loc := re.FindStringIndex(remainingStr)
	if loc == nil || loc[0] != 0 {
		return 0
	}
	// Advance pos by the number of UTF-16 code units consumed
	matched := remainingStr[:loc[1]]
	matchedUTF16 := utf16.Encode([]rune(matched))
	g.writePos(pos + uint32(len(matchedUTF16)))
	return 1
}

// GetRuleId returns the ID for a rule name
func (g *Grammar) GetRuleId(ruleName string) (int, bool) {
	id, ok := g.ruleIds[ruleName]
	return id, ok
}

// Close releases all resources
func (g *Grammar) Close() error {
	if g.module != nil {
		if err := g.module.Close(g.ctx); err != nil {
			return err
		}
	}
	if g.runtime != nil {
		if err := g.runtime.Close(g.ctx); err != nil {
			return err
		}
	}
	return nil
}
