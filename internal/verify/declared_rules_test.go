package verify_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Spoloborota/selftracked/internal/verify"
)

// declaredRules reads the rule ids the §7 engine can emit out of the engine's
// own source, so that TestRuleFixtureCoverage's wantRules stops being a
// hand-kept list. A hand-kept list is exactly where a rule added to the
// engine without a fixture disappears — silently, because the gate that
// would have caught it is the one nobody extended. R17 proved that: it
// shipped, and this gate stayed green without it.
//
// The walker keys on the composite literal's TYPE (Violation or
// rules.Violation), never on the presence of a "Rule" field name. A
// field-name-keyed walker would also read internal/verify/verb.go's
// jsonFinding{Rule: v.Rule, ...} — a selector that names no rule at all —
// and fail the suite on a site that emits nothing.
//
// It fails closed. Every Violation composite it finds must yield a rule id
// through exactly one of three shapes; anything else is a t.Fatalf naming
// the file, the line and the expression. A walker that skipped what it
// could not read would report perfect agreement while missing a rule, which
// is the failure this gate exists to prevent.

// declRuleDirs are the two packages that construct Violation values — the
// whole of the engine's emission surface. Their non-test files are
// enumerated from disk at run time, never from a list in this file, so a
// source file added to either package is covered without anyone
// remembering to extend a slice here.
var declRuleDirs = []string{"internal/verify", "internal/rules"}

// declRuleAllowList maps a rule id the engine declares but the fixture gate
// deliberately does not carry, to the reviewed reason it is excluded. It
// quotes TestRuleFixtureCoverage's own header for the one entry that
// exists. ANY future entry must carry its own reviewed reason here the same
// way: an allow-list entry without a stated reason is how a rule loses its
// red fixture quietly.
var declRuleAllowList = map[string]string{
	"integrity": "integrity_check is excluded: its red state (a corrupt page) is not " +
		"constructible hermetically without risking an unopenable DB.",
}

// declaredRules is the set of rule ids the engine's non-test sources
// declare, minus the allow-list, sorted.
func declaredRules(t *testing.T) []string {
	t.Helper()
	root := declRepoRoot(t)
	set := map[string]bool{}
	for _, rel := range declRuleDirs {
		declParsePackage(t, root, rel).collect(t, set)
	}
	if len(set) == 0 {
		t.Fatal("the walker found no Violation composite at all; it is not reading the engine")
	}
	out := make([]string, 0, len(set))
	for id := range set {
		if _, excluded := declRuleAllowList[id]; excluded {
			continue
		}
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// declAdvisoryDir is the package whose own advisoryRules literal states §7's
// red/advisory partition, and declAdvisoryVar is the variable holding it.
// The walker keys on that NAME: a literal renamed or moved out of this
// package leaves zero declarations, which is fatal, rather than an empty
// advisory set reported as perfect agreement.
const (
	declAdvisoryDir = "internal/verify"
	declAdvisoryVar = "advisoryRules"
)

// declPartitions is this test's OWN statement of the three §7 partitions and
// of the Partition value each identifier names, against which the severity
// literal's partition names are checked and by which they are resolved. It is
// hand-typed for the reason wantRules is: a walker that read the partition
// names out of the same file it is auditing would agree with anything.
var declPartitions = map[string]verify.Partition{
	"Full": verify.Full, "Fast": verify.Fast, "Install": verify.Install,
}

// declPartitionList renders a partition list the way §7 and the report name
// the partitions, for the failure messages of the severity comparison.
func declPartitionList(ps []verify.Partition) string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.String())
	}
	return "[" + strings.Join(out, " ") + "]"
}

// declCanonicalPartitions puts a partition list into the one order the
// severity comparison compares in, and refuses an empty list or a repeated
// partition: an empty list says "advisory nowhere", which is stated by
// deleting the entry, and a repeat would let two lists of different length
// state the same set, which is how a partition silently goes missing.
func declCanonicalPartitions(t *testing.T, where, id string, ps []verify.Partition) []verify.Partition {
	t.Helper()
	if len(ps) == 0 {
		t.Fatalf("%s: %s lists no partition; a rule advisory nowhere is red everywhere, which is "+
			"stated by deleting the entry, never by an empty list", where, id)
	}
	out := slices.Clone(ps)
	slices.Sort(out)
	if len(slices.Compact(slices.Clone(out))) != len(out) {
		t.Fatalf("%s: %s names a partition twice (%s); the severity claim is a SET of partitions, and a "+
			"repeat lets a shorter set pass for a longer one", where, id, declPartitionList(out))
	}
	return out
}

// declaredAdvisoryRules is what internal/verify's own advisoryRules literal
// claims: for each rule id it marks advisory, the PARTITIONS it marks it
// advisory in, canonically ordered, with the repository-relative file:line the
// literal was read at. TestRuleFixtureCoverage keeps its own advisory map as
// an independent statement of what §7's Stage-1 table marks Advisory in which
// partition; this reads the engine's claim so the two can be compared.
//
// The partitions are carried through rather than flattened to a rule-id set
// because §7 makes exactly one rule's severity partition-dependent — R11 is
// advisory in full verify and RED in --install — and a comparison over ids
// alone reports perfect agreement while that dimension regresses (#267).
//
// It fails closed exactly as the rule walker does. A declaration count other
// than one, a value that is not a map composite literal, an element the
// walker cannot read, an entry whose value is not a non-empty composite
// literal of partition identifiers, a repeated partition, and an empty
// literal are each fatal, never skipped: a walker that skipped what it could
// not read would report perfect agreement while missing a severity, which is
// the drift this extractor exists to catch.
func declaredAdvisoryRules(t *testing.T) (map[string][]verify.Partition, string) {
	t.Helper()
	p := declParsePackage(t, declRepoRoot(t), declAdvisoryDir)

	type declAdvisoryHit struct {
		spec  *ast.ValueSpec
		value ast.Expr // nil when the spec declares the name without a value
	}
	var hits []declAdvisoryHit
	for _, f := range p.files {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, s := range gd.Specs {
				vs, ok := s.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, n := range vs.Names {
					if n.Name != declAdvisoryVar {
						continue
					}
					hit := declAdvisoryHit{spec: vs}
					if i < len(vs.Values) {
						hit.value = vs.Values[i]
					}
					hits = append(hits, hit)
				}
			}
		}
	}
	if len(hits) != 1 {
		t.Fatalf("%s declares %d package-level vars named %s; the severity gate needs exactly one — "+
			"a literal renamed or moved out of this package must fail here, not pass silently",
			declAdvisoryDir, len(hits), declAdvisoryVar)
	}
	cl, ok := hits[0].value.(*ast.CompositeLit)
	if !ok {
		t.Fatalf("%s: advisoryRules is not a map composite literal: %s",
			p.pos(hits[0].spec), p.src(hits[0].spec))
	}

	set := map[string][]verify.Partition{}
	for _, el := range cl.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			t.Fatalf("%s: advisoryRules holds an element the walker cannot read: %s — the walker "+
				"refuses to guess which rule it names", p.pos(el), p.src(el))
		}
		key, ok := kv.Key.(*ast.BasicLit)
		if !ok || key.Kind != token.STRING {
			t.Fatalf("%s: advisoryRules holds an element the walker cannot read: %s — the walker "+
				"refuses to guess which rule it names", p.pos(el), p.src(el))
		}
		id, err := strconv.Unquote(key.Value)
		if err != nil {
			t.Fatalf("%s: advisoryRules holds an element the walker cannot read: %s — the walker "+
				"refuses to guess which rule it names", p.pos(el), p.src(el))
		}
		// The value is the SET OF PARTITIONS in which the rule is advisory
		// (§7: R11's severity is partition-dependent, and it is the only
		// rule whose is). An empty list would read here as "advisory
		// nowhere", which is what a deleted entry means, so the walker
		// refuses it rather than treating it as advisory everywhere.
		parts, ok := kv.Value.(*ast.CompositeLit)
		if !ok || len(parts.Elts) == 0 {
			t.Fatalf("%s: the advisoryRules entry %s does not map to a non-empty partition list: %s — "+
				"list the partitions the rule is advisory in, or delete the entry; route reads a rule "+
				"absent from a partition's list as red there",
				p.pos(kv), id, p.src(kv.Value))
		}
		var in []verify.Partition
		for _, el := range parts.Elts {
			part, ok := el.(*ast.Ident)
			if !ok {
				t.Fatalf("%s: the advisoryRules entry %s names %s, which is not a partition — the walker "+
					"refuses to guess which partition it means", p.pos(kv), id, p.src(el))
			}
			known, ok := declPartitions[part.Name]
			if !ok {
				t.Fatalf("%s: the advisoryRules entry %s names %s, which is not a partition — the walker "+
					"refuses to guess which partition it means", p.pos(kv), id, p.src(el))
			}
			in = append(in, known)
		}
		set[id] = declCanonicalPartitions(t, p.pos(kv), id, in)
	}
	if len(set) == 0 {
		t.Fatalf("%s: advisoryRules is empty; the walker read no advisory key from advisoryRules", p.pos(cl))
	}
	return set, p.pos(cl)
}

// TestDeclaredRulesParserSeesTheEngine guards the parser itself: the
// completeness gate in TestRuleFixtureCoverage is only evidence while
// declaredRules actually reads the engine, and a parser returning nothing
// would report perfect agreement with an empty list.
func TestDeclaredRulesParserSeesTheEngine(t *testing.T) {
	t.Parallel()

	declared := declaredRules(t)
	if len(declared) < 15 {
		t.Fatalf("declaredRules found %d rules; the engine declares far more (nineteen today, "+
			"after the allow-list) — the parser is broken", len(declared))
	}
	// One known id per resolution shape, so a regression that dropped a
	// whole shape fails here and not only in the completeness gate: R1 is a
	// plain string literal, R11 a package-level const, R4 a parameter of the
	// collect helper resolved at its call sites.
	for _, want := range []string{"R1", "R11", "R4"} {
		if !slices.Contains(declared, want) {
			t.Errorf("declaredRules did not find %q; got %v", want, declared)
		}
	}
}

// TestDeclaredAdvisoryParserSeesTheLiteral guards the severity extractor for
// the reason above, one level down: the severity comparison in
// TestRuleFixtureCoverage is only evidence while declaredAdvisoryRules
// actually reads the engine's literal, and an extractor returning nothing
// would report perfect agreement with an empty set.
//
// Deliberately no hand-kept id list, unlike the guard above. That one needs
// one known id per resolution shape; this extractor has a single shape, keys
// on the variable name so it cannot read some other map, and is already
// fatal on an empty or missing literal. A hand-typed R10 here would be a
// third copy of the severity claim, buying nothing the subset check below
// does not already buy.
func TestDeclaredAdvisoryParserSeesTheLiteral(t *testing.T) {
	t.Parallel()

	byRule, at := declaredAdvisoryRules(t)
	if len(byRule) == 0 {
		t.Fatalf("declaredAdvisoryRules found no advisory rule id at %s; the extractor is not reading "+
			"the engine's literal", at)
	}
	if !strings.HasPrefix(at, declAdvisoryDir+"/") {
		t.Errorf("declaredAdvisoryRules read %s; the literal it must read lives in %s", at, declAdvisoryDir)
	}
	ids := make([]string, 0, len(byRule))
	for id := range byRule {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	declared := declaredRules(t)
	for _, id := range ids {
		if !slices.Contains(declared, id) {
			t.Errorf("declaredAdvisoryRules returned %q, which the engine declares no rule for; "+
				"got %v against declared %v", id, ids, declared)
		}
		if len(byRule[id]) == 0 {
			t.Errorf("declaredAdvisoryRules returned %q with no partition; the per-partition severity is "+
				"the thing the comparison in TestRuleFixtureCoverage rests on", id)
		}
	}
	// The extractor must not COLLAPSE the partition dimension either. §7 makes
	// exactly one rule's severity partition-dependent (R11: advisory in full
	// verify, red in --install), so at least one returned list is shorter than
	// the three partitions. An extractor that answered "all three" for every
	// rule would compare equal with a test map that had lost the same
	// distinction, which is the agreement-without-substance of #267.
	if !slices.ContainsFunc(ids, func(id string) bool { return len(byRule[id]) < len(declPartitions) }) {
		t.Errorf("declaredAdvisoryRules marks every rule advisory in all %d partitions; §7 makes exactly "+
			"one rule's severity partition-dependent, so the extractor is collapsing the dimension it "+
			"was given to carry (read at %s)", len(declPartitions), at)
	}
}

// declPackage is one parsed non-test package: its files, the package-level
// string consts a rule id can name, and every call by function name, which
// is how a rule id passed as a parameter is resolved.
type declPackage struct {
	rel    string
	fset   *token.FileSet
	files  []*ast.File
	consts map[string]string
	calls  map[string][]*ast.CallExpr
}

// declParsePackage parses every non-test .go file in root/rel.
func declParsePackage(t *testing.T, root, rel string) *declPackage {
	t.Helper()
	dir := filepath.Join(root, rel)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	p := &declPackage{
		rel:    rel,
		fset:   token.NewFileSet(),
		consts: map[string]string{},
		calls:  map[string][]*ast.CallExpr{},
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(p.fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s: %v", filepath.Join(rel, name), err)
		}
		p.files = append(p.files, f)
	}
	if len(p.files) == 0 {
		t.Fatalf("%s holds no non-test Go source; the walker is looking in the wrong place", rel)
	}
	for _, f := range p.files {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, s := range gd.Specs {
				vs, ok := s.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, n := range vs.Names {
					if i >= len(vs.Values) {
						continue
					}
					lit, ok := vs.Values[i].(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					if v, err := strconv.Unquote(lit.Value); err == nil {
						p.consts[n.Name] = v
					}
				}
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := call.Fun.(*ast.Ident); ok {
				p.calls[id.Name] = append(p.calls[id.Name], call)
			}
			return true
		})
	}
	return p
}

// collect adds every rule id this package's Violation composites name to
// set. The enclosing function declaration travels with the walk, because a
// rule id that is an identifier may be one of its parameters.
func (p *declPackage) collect(t *testing.T, set map[string]bool) {
	t.Helper()
	for _, f := range p.files {
		for _, d := range f.Decls {
			fn, _ := d.(*ast.FuncDecl)
			// A composite written as []Violation{{...}} elides the element
			// type; the outer literal is what names it, so the elements it
			// covers are marked as it is visited (ast.Inspect is pre-order).
			elided := map[*ast.CompositeLit]bool{}
			ast.Inspect(d, func(n ast.Node) bool {
				cl, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				switch {
				case declIsViolation(cl.Type):
				case declIsViolationSeq(cl.Type):
					for _, el := range cl.Elts {
						if inner, ok := el.(*ast.CompositeLit); ok && inner.Type == nil {
							elided[inner] = true
						}
					}
					return true
				case cl.Type == nil && elided[cl]:
				default:
					return true
				}
				for _, id := range p.ruleOf(t, cl, fn) {
					set[id] = true
				}
				return true
			})
		}
	}
}

// declIsViolation reports whether e names the Violation type, in either the
// package's own spelling or internal/verify's qualified one.
func declIsViolation(e ast.Expr) bool {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name == "Violation"
	case *ast.SelectorExpr:
		pkg, ok := t.X.(*ast.Ident)
		return ok && pkg.Name == "rules" && t.Sel.Name == "Violation"
	}
	return false
}

// declIsViolationSeq reports whether e is a slice or map OF Violation,
// whose elements may elide the type.
func declIsViolationSeq(e ast.Expr) bool {
	switch t := e.(type) {
	case *ast.ArrayType:
		return declIsViolation(t.Elt)
	case *ast.MapType:
		return declIsViolation(t.Value)
	}
	return false
}

// ruleOf reads the Rule field out of one Violation composite and resolves
// it. A positional composite and a composite naming no Rule field are both
// fatal: the walker will not guess what a site it cannot read emits.
func (p *declPackage) ruleOf(t *testing.T, cl *ast.CompositeLit, fn *ast.FuncDecl) []string {
	t.Helper()
	var rule ast.Expr
	for _, el := range cl.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			t.Fatalf("%s: a Violation composite with no field names: %s — the walker cannot read "+
				"its rule id", p.pos(cl), p.src(cl))
		}
		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Rule" {
			rule = kv.Value
		}
	}
	if rule == nil {
		t.Fatalf("%s: a Violation composite that names no Rule field: %s", p.pos(cl), p.src(cl))
	}
	return p.resolve(t, rule, fn)
}

// resolve turns a Rule expression into the rule ids it can carry, through
// exactly three shapes: a string literal, an identifier naming a
// package-level string const, and an identifier naming a parameter of the
// enclosing function, resolved at that function's call sites. Anything else
// is fatal.
func (p *declPackage) resolve(t *testing.T, e ast.Expr, fn *ast.FuncDecl) []string {
	t.Helper()
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind == token.STRING {
			s, err := strconv.Unquote(v.Value)
			if err == nil {
				return []string{s}
			}
		}
	case *ast.Ident:
		if s, ok := p.consts[v.Name]; ok {
			return []string{s}
		}
		if fn != nil {
			if idx, ok := declParamIndex(fn, v.Name); ok {
				return p.resolveParam(t, fn, idx)
			}
		}
	}
	t.Fatalf("%s: the Rule value %s is neither a string literal, a package-level string const, "+
		"nor a parameter of the enclosing function — the walker refuses to guess", p.pos(e), p.src(e))
	return nil
}

// resolveParam resolves the rule ids a helper's rule parameter can hold, by
// reading the argument every caller in this package passes at that
// position. A helper with no caller found is fatal: an unresolved helper is
// a rule the gate would never see.
func (p *declPackage) resolveParam(t *testing.T, fn *ast.FuncDecl, idx int) []string {
	t.Helper()
	calls := p.calls[fn.Name.Name]
	if len(calls) == 0 {
		t.Fatalf("%s: %s takes its rule id as a parameter, but the walker found no call to it in %s",
			p.pos(fn), fn.Name.Name, p.rel)
	}
	out := make([]string, 0, len(calls))
	for _, c := range calls {
		if idx >= len(c.Args) {
			t.Fatalf("%s: this call to %s passes %d arguments; the rule id is argument %d",
				p.pos(c), fn.Name.Name, len(c.Args), idx+1)
		}
		// fn is nil here: a caller's argument must itself be a literal or a
		// const, so the resolution cannot chain into another parameter.
		out = append(out, p.resolve(t, c.Args[idx], nil)...)
	}
	return out
}

// declParamIndex is the position of the named parameter in fn's flattened
// parameter list, grouped names counted one by one.
func declParamIndex(fn *ast.FuncDecl, name string) (int, bool) {
	if fn.Type == nil || fn.Type.Params == nil {
		return 0, false
	}
	i := 0
	for _, field := range fn.Type.Params.List {
		if len(field.Names) == 0 {
			i++
			continue
		}
		for _, n := range field.Names {
			if n.Name == name {
				return i, true
			}
			i++
		}
	}
	return 0, false
}

// pos is a repository-relative file:line for a node, so a failure names a
// place a reader can open.
func (p *declPackage) pos(n ast.Node) string {
	at := p.fset.Position(n.Pos())
	return fmt.Sprintf("%s:%d", filepath.ToSlash(filepath.Join(p.rel, filepath.Base(at.Filename))), at.Line)
}

// src renders a node back to source for a failure message.
func (p *declPackage) src(n ast.Node) string {
	var buf bytes.Buffer
	if err := format.Node(&buf, p.fset, n); err != nil {
		return fmt.Sprintf("<unprintable %T>", n)
	}
	return strings.Join(strings.Fields(buf.String()), " ")
}

// declRepoRoot walks up from the test's directory to go.mod.
func declRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above the test directory")
		}
		dir = parent
	}
}
