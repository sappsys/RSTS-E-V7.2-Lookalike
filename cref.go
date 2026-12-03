package rsts

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// basicCrossRef prints a cross-reference listing for a BASIC-PLUS program.
// For each variable (scalar and array) it lists the line numbers where it appears.
func basicCrossRef(prog map[int]string, name string, out io.Writer) {
	refs := map[string][]int{} // normalised variable name → line numbers (sorted, unique)

	nums := sortedKeys(prog)
	extend := false
	for _, n := range nums {
		stmts, err := parseSourceLine(prog[n], extend)
		if err != nil {
			continue
		}
		for _, s := range stmts {
			collectStmt(s, n, refs)
		}
		extend = applyExtendMode(extend, stmts)
	}

	if len(refs) == 0 {
		return
	}
	vars := make([]string, 0, len(refs))
	for v := range refs {
		vars = append(vars, v)
	}
	sort.Strings(vars)

	title := strings.ToUpper(name)
	if title == "" {
		title = "program"
	}
	fmt.Fprintf(out, "Cross-Reference for %s\n\n", title)
	fmt.Fprintf(out, "%-18s  %-7s  %s\n", "Variable", "Type", "Line numbers")
	fmt.Fprintf(out, "%-18s  %-7s  %s\n", "--------", "----", "------------")
	for _, v := range vars {
		fmt.Fprintf(out, "%-18s  %-7s  %s\n", v, crefType(v), joinInts(refs[v]))
	}
}

func sortedKeys(m map[int]string) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

func crefType(name string) string {
	arr := strings.HasSuffix(name, "()")
	base := strings.TrimSuffix(name, "()")
	switch {
	case strings.HasSuffix(base, "%"):
		if arr {
			return "Int[]"
		}
		return "Int"
	case strings.HasSuffix(base, "$"):
		if arr {
			return "Str[]"
		}
		return "Str"
	default:
		if arr {
			return "Real[]"
		}
		return "Real"
	}
}

func joinInts(ns []int) string {
	parts := make([]string, len(ns))
	for i, n := range ns {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, " ")
}

// addRef adds lineNum to refs[var], deduplicating. Array references use "NAME()"
func addRef(name string, arrRef bool, lineNum int, refs map[string][]int) {
	key := strings.ToUpper(name)
	if arrRef {
		key = strings.TrimRight(key, "(") + "()"
	}
	for _, n := range refs[key] {
		if n == lineNum {
			return
		}
	}
	refs[key] = append(refs[key], lineNum)
}

func collectExpr(e expr, lineNum int, refs map[string][]int) {
	if e == nil {
		return
	}
	switch v := e.(type) {
	case varRef:
		addRef(v.name, len(v.indices) > 0, lineNum, refs)
		for _, idx := range v.indices {
			collectExpr(idx, lineNum, refs)
		}
	case callExpr:
		for _, a := range v.args {
			collectExpr(a, lineNum, refs)
		}
	case unaryExpr:
		collectExpr(v.x, lineNum, refs)
	case binExpr:
		collectExpr(v.l, lineNum, refs)
		collectExpr(v.r, lineNum, refs)
	}
}

func collectExprs(exprs []expr, lineNum int, refs map[string][]int) {
	for _, e := range exprs {
		collectExpr(e, lineNum, refs)
	}
}

func collectStmt(s stmt, lineNum int, refs map[string][]int) {
	if s.target != nil {
		addRef(s.target.name, len(s.target.indices) > 0, lineNum, refs)
		collectExprs(s.target.indices, lineNum, refs)
	}
	for _, t := range s.targets {
		if t != nil {
			addRef(t.name, len(t.indices) > 0, lineNum, refs)
			collectExprs(t.indices, lineNum, refs)
		}
	}
	collectExpr(s.expr, lineNum, refs)
	collectExpr(s.cond, lineNum, refs)
	collectExpr(s.channel, lineNum, refs)
	collectExpr(s.start, lineNum, refs)
	collectExpr(s.end, lineNum, refs)
	collectExpr(s.step, lineNum, refs)
	collectExpr(s.path, lineNum, refs)
	collectExpr(s.seed, lineNum, refs)
	collectExpr(s.using, lineNum, refs)
	collectExpr(s.recSize, lineNum, refs)
	collectExpr(s.record, lineNum, refs)
	collectExpr(s.modeN, lineNum, refs)
	collectExpr(s.clusSize, lineNum, refs)
	collectExpr(s.fileSize, lineNum, refs)
	collectExprs(s.lines, lineNum, refs)
	collectExprs(s.channels, lineNum, refs)
	for _, item := range s.items {
		collectExpr(item.expr, lineNum, refs)
	}
	for _, f := range s.fields {
		addRef(f.name, len(f.indices) > 0, lineNum, refs)
		collectExpr(f.length, lineNum, refs)
		collectExprs(f.indices, lineNum, refs)
	}
	for _, d := range s.arrays {
		addRef(d.name, true, lineNum, refs)
		collectExprs(d.bounds, lineNum, refs)
		collectExpr(d.channel, lineNum, refs)
		collectExpr(d.strLen, lineNum, refs)
	}
	for _, m := range s.mods {
		collectExpr(m.cond, lineNum, refs)
		collectExpr(m.start, lineNum, refs)
		collectExpr(m.end, lineNum, refs)
		collectExpr(m.step, lineNum, refs)
		if m.forVar != "" {
			addRef(m.forVar, false, lineNum, refs)
		}
	}
	if s.forVar != "" {
		addRef(s.forVar, false, lineNum, refs)
	}
	if s.fnExpr != nil {
		collectExpr(s.fnExpr, lineNum, refs)
	}
	collectBranch(s.thenPart, lineNum, refs)
	collectBranch(s.elsePart, lineNum, refs)
}

func collectBranch(b *branch, lineNum int, refs map[string][]int) {
	if b == nil {
		return
	}
	collectExpr(b.line, lineNum, refs)
	for _, s := range b.stmts {
		collectStmt(s, lineNum, refs)
	}
}
