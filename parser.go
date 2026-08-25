package rsts

import (
	"strconv"
	"strings"
)

type expr interface{ exprNode() }

type numLit struct {
	v     float64
	isInt bool
}
type strLit struct{ v string }
type varRef struct {
	name    string
	indices []expr
}
type callExpr struct {
	name string
	args []expr
}
type unaryExpr struct {
	op string
	x  expr
}
type binExpr struct {
	op string
	l  expr
	r  expr
}

func (numLit) exprNode()    {}
func (strLit) exprNode()    {}
func (varRef) exprNode()    {}
func (callExpr) exprNode()  {}
func (unaryExpr) exprNode() {}
func (binExpr) exprNode()   {}

type stmtKind int

const (
	stRem stmtKind = iota
	stLet
	stPrint
	stInput
	stLineInput
	stGoto
	stGosub
	stReturn
	stIf
	stFor
	stNext
	stWhile
	stDim
	stData
	stRead
	stRestore
	stEnd
	stStop
	stOpen
	stClose
	stRandomize
	stOnGoto
	stOnGosub
	stOnError
	stResume
	stDef
	stUntil
	stChange
	stGet
	stPut
	stField
	stLset
	stRset
	stMat
	stMap
	stDefMulti
	stFnEnd
	stFnExit
	stChain
	stSleep
	stKill
	stName
	stExtend
	stCommon
	stWait
	stUnlock
	stMid
	stScale
)

type printItem struct {
	sep  string // "", "TAB", "NONE" — if set, this is a separator
	expr expr
}

type branch struct {
	isLine bool
	line   expr
	stmts  []stmt
}

type modifier struct {
	kind    string // IF UNLESS WHILE UNTIL FOR
	cond    expr
	forVar  string
	forCond string
	start   expr
	end     expr
	step    expr
}

type fieldItem struct {
	length  expr
	name    string
	indices []expr
}

type mapField struct {
	typ  string
	name string
	size expr
}

type dimItem struct {
	name    string
	bounds  []expr
	channel expr
	strLen  expr
}

type value struct {
	isStr bool
	isInt bool
	num   float64
	str   string
}

type stmt struct {
	kind      stmtKind
	target    *varRef
	expr      expr
	channel   expr
	items     []printItem
	trailing  string
	prompt    *string
	targets   []*varRef
	cond      expr
	thenPart  *branch
	elsePart  *branch
	forVar    string
	forCond   string // "", "WHILE", or "UNTIL" (FOR without TO)
	start     expr
	end       expr
	step      expr
	nextVar   string
	arrays    []dimItem
	data      []value
	path      expr
	mode      string
	seed      expr
	lines     []expr
	fnName    string
	params    []string
	fnExpr    expr
	hasChan   bool
	hasSeed   bool
	hasPrompt bool
	hasUsing  bool
	using     expr
	recSize   expr
	hasRec    bool
	record    expr
	channels  []expr // CLOSE 1,2,3
	resumeNxt bool
	fromName  string
	toName    string
	fromExpr  expr
	fields    []fieldItem
	mods      []modifier
	matKind   string
	matDest   string
	matLeft   string
	matRight  string
	matNames  []string
	matBounds []expr
	org       string
	mapName   string
	mapFields []mapField
	modeN     expr
	clusSize  expr
	fileSize  expr
}

type parser struct {
	tokens  []token
	i       int
	markRef bool
	refs    []int // byte offsets of line numbers used as references
	extend  bool
}

func parseSourceLine(text string, extend bool) ([]stmt, error) {
	toks, err := tokenize(text)
	if err != nil {
		return nil, err
	}
	p := parser{tokens: toks, extend: extend}
	return p.parseLine()
}

// applyExtendMode returns the EXTEND state after executing stmts in order.
// Default is NOEXTEND; a later EXTEND on the same line (NOEXTEND \ EXTEND)
// restores long names for statements that follow.
func applyExtendMode(extend bool, stmts []stmt) bool {
	for _, s := range stmts {
		if s.kind == stExtend {
			extend = s.fromName != "NOEXTEND"
		}
	}
	return extend
}

// lineRefOffsets returns where in the text each line number reference
// begins: the targets of GOTO, GOSUB, ON ... GOTO/GOSUB, THEN, ELSE,
// RESUME, RESTORE, ON ERROR GOTO, and CHAIN LINE. RENUM rewrites exactly
// these, which is why it asks the grammar rather than guessing at the text.
func lineRefOffsets(text string) ([]int, error) {
	toks, err := tokenize(text)
	if err != nil {
		return nil, err
	}
	p := parser{tokens: toks, markRef: true, extend: true}
	if _, err := p.parseLine(); err != nil {
		return nil, err
	}
	return p.refs, nil
}

func (p *parser) tok() token { return p.tokens[p.i] }

func (p *parser) peek() token {
	j := p.i + 1
	if j >= len(p.tokens) {
		j = len(p.tokens) - 1
	}
	return p.tokens[j]
}

func (p *parser) acceptKind(k tokKind) bool {
	if p.tok().kind == k {
		p.i++
		return true
	}
	return false
}

func (p *parser) acceptOp(op string) bool {
	if p.tok().kind == tokOp && p.tok().text == op {
		p.i++
		return true
	}
	return false
}

func (p *parser) acceptKw(kw string) bool {
	if p.tok().kind == tokKeyword && p.tok().text == kw {
		p.i++
		return true
	}
	return false
}

func (p *parser) expectKind(k tokKind) error {
	if p.acceptKind(k) {
		return nil
	}
	return basicErr("Syntax error")
}

func (p *parser) expectOp(op string) error {
	if p.acceptOp(op) {
		return nil
	}
	return basicErr("Syntax error")
}

func (p *parser) expectKw(kw string) error {
	if p.acceptKw(kw) {
		return nil
	}
	return basicErr("Syntax error")
}

func (p *parser) parseLine() ([]stmt, error) {
	var stmts []stmt
	for p.tok().kind != tokEOF && p.tok().kind != tokEOL {
		if p.tok().kind == tokKeyword && p.tok().text == "REM" {
			p.i++
			stmts = append(stmts, stmt{kind: stRem})
			if p.acceptKind(tokBackslash) || p.acceptKind(tokColon) {
				continue
			}
			break
		}
		s, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, s)
		if p.acceptKind(tokBackslash) || p.acceptKind(tokColon) {
			continue
		}
		break
	}
	return stmts, nil
}

func (p *parser) parseStatement() (stmt, error) {
	s, err := p.parseBareStatement()
	if err != nil {
		return s, err
	}
	if err := p.parseModifiers(&s); err != nil {
		return s, err
	}
	return s, nil
}

func (p *parser) parseBareStatement() (stmt, error) {
	t := p.tok()
	if t.kind == tokKeyword {
		switch t.text {
		case "PRINT":
			return p.parsePrint()
		case "INPUT":
			return p.parseInput()
		case "LET":
			if err := p.expectKw("LET"); err != nil {
				return stmt{}, err
			}
			return p.parseAssignment()
		case "GOTO":
			p.i++
			line, err := p.lineRef()
			if err != nil {
				return stmt{}, err
			}
			return stmt{kind: stGoto, expr: line}, nil
		case "GOSUB":
			p.i++
			line, err := p.lineRef()
			if err != nil {
				return stmt{}, err
			}
			return stmt{kind: stGosub, expr: line}, nil
		case "RETURN":
			p.i++
			return stmt{kind: stReturn}, nil
		case "IF":
			return p.parseIf()
		case "FOR":
			return p.parseFor()
		case "NEXT":
			return p.parseNext()
		case "WHILE":
			return p.parseWhile()
		case "UNTIL":
			return p.parseUntil()
		case "DIM":
			return p.parseDim()
		case "DATA":
			return p.parseData()
		case "READ":
			return p.parseRead()
		case "RESTORE":
			return p.parseRestore()
		case "END":
			p.i++
			return stmt{kind: stEnd}, nil
		case "STOP":
			p.i++
			return stmt{kind: stStop}, nil
		case "OPEN":
			return p.parseOpen()
		case "CLOSE":
			return p.parseClose()
		case "RANDOMIZE":
			return p.parseRandomize()
		case "ON":
			return p.parseOn()
		case "DEF":
			return p.parseDef()
		case "FNEND":
			p.i++
			return stmt{kind: stFnEnd}, nil
		case "FNEXIT":
			p.i++
			return stmt{kind: stFnExit}, nil
		case "LINE":
			return p.parseLineInput()
		case "CHANGE":
			return p.parseChange()
		case "GET":
			return p.parseGetPut(stGet)
		case "PUT":
			return p.parseGetPut(stPut)
		case "FIELD":
			return p.parseField()
		case "LSET":
			return p.parseLRset(stLset)
		case "RSET":
			return p.parseLRset(stRset)
		case "RESUME":
			return p.parseResume()
		case "MAT":
			return p.parseMat()
		case "MAP":
			return p.parseMap()
		case "CHAIN":
			return p.parseChain()
		case "SLEEP":
			return p.parseSleep()
		case "KILL":
			return p.parseKill()
		case "NAME":
			return p.parseName()
		case "EXTEND", "NOEXTEND":
			kw := p.tok().text
			p.i++
			p.extend = kw != "NOEXTEND"
			return stmt{kind: stExtend, fromName: kw}, nil
		case "COMMON":
			return p.parseCommon()
		case "WAIT":
			return p.parseWait()
		case "UNLOCK":
			return p.parseUnlock()
		case "SCALE":
			return p.parseScale()
		default:
			return stmt{}, basicErr("Syntax error")
		}
	}
	if t.kind == tokIdent {
		return p.parseAssignment()
	}
	return stmt{}, basicErr("Syntax error")
}

func (p *parser) atStop() bool {
	k := p.tok().kind
	return k == tokEOF || k == tokEOL || k == tokBackslash || k == tokColon
}

func (p *parser) canStartPrintItem() bool {
	if p.atStop() || p.modifierStart() {
		return false
	}
	t := p.tok()
	if t.kind == tokKeyword && t.text == "ELSE" {
		return false
	}
	switch t.kind {
	case tokNumber, tokString, tokIdent, tokLParen:
		return true
	case tokOp:
		return t.text == "+" || t.text == "-"
	case tokKeyword:
		return t.text == "TAB" || t.text == "SPC" || t.text == "NOT"
	}
	return false
}

func (p *parser) openClause() bool {
	t := p.tok()
	if t.kind != tokKeyword && t.kind != tokIdent {
		return false
	}
	switch t.text {
	case "RECORDSIZE", "ORGANIZATION", "MAP", "MODE", "CLUSTERSIZE", "FILESIZE":
		return true
	}
	return false
}

func (p *parser) acceptName(name string) bool {
	if (p.tok().kind == tokIdent || p.tok().kind == tokKeyword) && p.tok().text == name {
		p.i++
		return true
	}
	return false
}

func (p *parser) backslashStartsStatement() bool {
	j := p.i + 1
	if j >= len(p.tokens) {
		return true
	}
	nxt := p.tokens[j]
	if nxt.kind == tokEOF || nxt.kind == tokEOL {
		return true
	}
	if nxt.kind == tokKeyword && (statementStarters[nxt.text] || nxt.text == "ELSE") {
		return true
	}
	if nxt.kind != tokIdent {
		return false
	}
	j = p.skipLetLHS(j)
	if j < 0 {
		return false
	}
	// T2%,T4%=0% is a multi-LET, not integer division of the previous expr.
	for j < len(p.tokens) && p.tokens[j].kind == tokComma {
		j++
		if j >= len(p.tokens) || p.tokens[j].kind != tokIdent {
			return false
		}
		j = p.skipLetLHS(j)
		if j < 0 {
			return false
		}
	}
	return j < len(p.tokens) && p.tokens[j].kind == tokOp && p.tokens[j].text == "="
}

// skipLetLHS starts on an identifier and skips a LET left-hand side
// (optional subscripts). Returns -1 if a parenthesis is unclosed.
func (p *parser) skipLetLHS(j int) int {
	j++
	if j >= len(p.tokens) || p.tokens[j].kind != tokLParen {
		return j
	}
	depth := 1
	j++
	for j < len(p.tokens) && depth > 0 {
		switch p.tokens[j].kind {
		case tokLParen:
			depth++
		case tokRParen:
			depth--
		case tokEOF, tokEOL:
			return -1
		}
		j++
	}
	if depth != 0 {
		return -1
	}
	return j
}

func (p *parser) parsePrint() (stmt, error) {
	if err := p.expectKw("PRINT"); err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stPrint, trailing: "NL"}
	if p.acceptKind(tokHash) {
		ch, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.channel = ch
		s.hasChan = true
		p.acceptKind(tokComma)
	}
	if p.acceptKw("USING") {
		u, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.hasUsing = true
		s.using = u
		p.acceptKind(tokComma)
	}
	for {
		if p.atStop() {
			break
		}
		if p.tok().kind == tokKeyword && p.tok().text == "ELSE" {
			break
		}
		if p.modifierStart() {
			break
		}
		if p.tok().kind == tokComma || p.tok().kind == tokSemi {
			if p.tok().kind == tokComma {
				s.items = append(s.items, printItem{sep: "TAB"})
				s.trailing = "TAB"
			} else {
				s.items = append(s.items, printItem{sep: "NONE"})
				s.trailing = "NONE"
			}
			p.i++
			if p.atStop() || (p.tok().kind == tokKeyword && (statementStarters[p.tok().text] || p.tok().text == "ELSE")) {
				break
			}
			continue
		}
		if p.tok().kind == tokKeyword && statementStarters[p.tok().text] && p.tok().text != "TAB" && p.tok().text != "SPC" {
			break
		}
		e, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.items = append(s.items, printItem{expr: e})
		s.trailing = "NL"
		if p.acceptKind(tokComma) {
			s.items = append(s.items, printItem{sep: "TAB"})
			s.trailing = "TAB"
		} else if p.acceptKind(tokSemi) {
			s.items = append(s.items, printItem{sep: "NONE"})
			s.trailing = "NONE"
		} else if p.canStartPrintItem() {
			s.items = append(s.items, printItem{sep: "NONE"})
			s.trailing = "NONE"
			continue
		} else {
			break
		}
	}
	return s, nil
}

func (p *parser) parseInput() (stmt, error) {
	if err := p.expectKw("INPUT"); err != nil {
		return stmt{}, err
	}
	if p.acceptKw("LINE") {
		return p.parseLineInputBody()
	}
	s := stmt{kind: stInput}
	if p.acceptKind(tokHash) {
		ch, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.channel = ch
		s.hasChan = true
		p.acceptKind(tokComma)
	}
	if p.tok().kind == tokString {
		pr := p.tok().text
		s.prompt = &pr
		s.hasPrompt = true
		p.i++
		if !p.acceptKind(tokSemi) && !p.acceptKind(tokComma) {
			if p.tok().kind != tokIdent {
				return stmt{}, basicErr("Syntax error")
			}
		}
	}
	v, err := p.parseVarRef()
	if err != nil {
		return stmt{}, err
	}
	s.targets = []*varRef{v}
	for p.acceptKind(tokComma) {
		v, err := p.parseVarRef()
		if err != nil {
			return stmt{}, err
		}
		s.targets = append(s.targets, v)
	}
	return s, nil
}

func (p *parser) parseLineInput() (stmt, error) {
	if err := p.expectKw("LINE"); err != nil {
		return stmt{}, err
	}
	if err := p.expectKw("INPUT"); err != nil {
		return stmt{}, err
	}
	return p.parseLineInputBody()
}

func (p *parser) parseLineInputBody() (stmt, error) {
	s := stmt{kind: stLineInput}
	if p.acceptKind(tokHash) {
		ch, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.channel = ch
		s.hasChan = true
		p.acceptKind(tokComma)
	}
	v, err := p.parseVarRef()
	if err != nil {
		return stmt{}, err
	}
	s.target = v
	return s, nil
}

func (p *parser) parseAssignment() (stmt, error) {
	if p.tok().kind == tokIdent && p.tok().text == "MID$" && p.peek().kind == tokLParen {
		return p.parseMidAssign()
	}
	v, err := p.parseVarRef()
	if err != nil {
		return stmt{}, err
	}
	var extra []*varRef
	for p.acceptKind(tokComma) {
		v2, err := p.parseVarRef()
		if err != nil {
			return stmt{}, err
		}
		extra = append(extra, v2)
	}
	if err := p.expectOp("="); err != nil {
		return stmt{}, err
	}
	e, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stLet, target: v, expr: e, targets: extra}, nil
}

func (p *parser) parseMidAssign() (stmt, error) {
	if err := p.expectKind(tokIdent); err != nil {
		return stmt{}, err
	}
	if err := p.expectKind(tokLParen); err != nil {
		return stmt{}, err
	}
	v, err := p.parseVarRef()
	if err != nil {
		return stmt{}, err
	}
	if !strings.HasSuffix(v.name, "$") {
		return stmt{}, basicErr("Type mismatch")
	}
	if err := p.expectKind(tokComma); err != nil {
		return stmt{}, err
	}
	start, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stMid, target: v, start: start}
	if p.acceptKind(tokComma) {
		ln, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.end = ln
	}
	if err := p.expectKind(tokRParen); err != nil {
		return stmt{}, err
	}
	if err := p.expectOp("="); err != nil {
		return stmt{}, err
	}
	e, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	s.expr = e
	return s, nil
}

func (p *parser) parseIf() (stmt, error) {
	if err := p.expectKw("IF"); err != nil {
		return stmt{}, err
	}
	if p.acceptKw("END") {
		return p.parseIfEnd()
	}
	cond, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	// BASIC-PLUS allows IF cond GOTO n and IF cond GOSUB n without THEN.
	if !p.acceptKw("THEN") {
		if p.tok().kind != tokKeyword || (p.tok().text != "GOTO" && p.tok().text != "GOSUB") {
			return stmt{}, basicErr("Syntax error")
		}
	}
	thenPart, err := p.parseBranch(true)
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stIf, cond: cond, thenPart: thenPart}
	if p.acceptKw("ELSE") {
		elsePart, err := p.parseBranch(false)
		if err != nil {
			return stmt{}, err
		}
		s.elsePart = elsePart
	}
	hoistIfLoopMods(&s)
	return s, nil
}

func (p *parser) parseIfEnd() (stmt, error) {
	p.acceptKind(tokHash)
	ch, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	if err := p.expectKw("THEN"); err != nil {
		return stmt{}, err
	}
	thenPart, err := p.parseBranch(true)
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stIf, hasChan: true, channel: ch, thenPart: thenPart}
	if p.acceptKw("ELSE") {
		elsePart, err := p.parseBranch(false)
		if err != nil {
			return stmt{}, err
		}
		s.elsePart = elsePart
	}
	hoistIfLoopMods(&s)
	return s, nil
}

// hoistIfLoopMods moves a trailing FOR/WHILE/UNTIL from the THEN/ELSE body
// onto the IF. BASIC-PLUS applies end-of-line modifiers to the whole
// statement, so IF B(I)=0 THEN K=K+1 FOR I=1 TO 9 must set I before B(I).
func hoistIfLoopMods(s *stmt) {
	if s == nil || s.kind != stIf {
		return
	}
	var src *stmt
	switch {
	case s.elsePart != nil && !s.elsePart.isLine && len(s.elsePart.stmts) == 1:
		src = &s.elsePart.stmts[0]
	case s.elsePart == nil && s.thenPart != nil && !s.thenPart.isLine && len(s.thenPart.stmts) == 1:
		src = &s.thenPart.stmts[0]
	default:
		return
	}
	var keep, hoist []modifier
	for _, m := range src.mods {
		switch m.kind {
		case "FOR", "WHILE", "UNTIL":
			hoist = append(hoist, m)
		default:
			keep = append(keep, m)
		}
	}
	if len(hoist) == 0 {
		return
	}
	src.mods = keep
	s.mods = append(s.mods, hoist...)
}

func (p *parser) parseBranch(stopElse bool) (*branch, error) {
	if p.tok().kind == tokNumber {
		line, err := p.lineRef()
		if err != nil {
			return nil, err
		}
		return &branch{isLine: true, line: line}, nil
	}
	var stmts []stmt
	for p.tok().kind != tokEOF && p.tok().kind != tokEOL {
		if stopElse && p.tok().kind == tokKeyword && p.tok().text == "ELSE" {
			break
		}
		if p.tok().kind == tokBackslash || p.tok().kind == tokColon {
			p.i++
			continue
		}
		st, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, st)
	}
	return &branch{stmts: stmts}, nil
}

func (p *parser) parseFor() (stmt, error) {
	if err := p.expectKw("FOR"); err != nil {
		return stmt{}, err
	}
	name, err := p.identName()
	if err != nil {
		return stmt{}, err
	}
	if err := p.expectOp("="); err != nil {
		return stmt{}, err
	}
	start, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stFor, forVar: name, start: start}
	if err := p.parseForBound(&s.end, &s.cond, &s.forCond, &s.step); err != nil {
		return stmt{}, err
	}
	return s, nil
}

// parseForBound reads TO y [STEP z], or WHILE/UNTIL expr [STEP z].
func (p *parser) parseForBound(end *expr, cond *expr, kind *string, step *expr) error {
	switch {
	case p.acceptKw("TO"):
		e, err := p.parseExpr()
		if err != nil {
			return err
		}
		*end = e
	case p.acceptKw("WHILE"):
		e, err := p.parseExpr()
		if err != nil {
			return err
		}
		*cond = e
		*kind = "WHILE"
	case p.acceptKw("UNTIL"):
		e, err := p.parseExpr()
		if err != nil {
			return err
		}
		*cond = e
		*kind = "UNTIL"
	default:
		return basicErr("Syntax error")
	}
	if p.acceptKw("STEP") {
		e, err := p.parseExpr()
		if err != nil {
			return err
		}
		*step = e
	}
	return nil
}

func (p *parser) parseNext() (stmt, error) {
	if err := p.expectKw("NEXT"); err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stNext}
	if p.tok().kind == tokIdent {
		name, err := p.identName()
		if err != nil {
			return stmt{}, err
		}
		s.nextVar = name
	}
	return s, nil
}

func (p *parser) parseWhile() (stmt, error) {
	if err := p.expectKw("WHILE"); err != nil {
		return stmt{}, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stWhile, cond: cond}, nil
}

func (p *parser) parseUntil() (stmt, error) {
	if err := p.expectKw("UNTIL"); err != nil {
		return stmt{}, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stUntil, cond: cond}, nil
}

func (p *parser) parseDim() (stmt, error) {
	if err := p.expectKw("DIM"); err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stDim}
	var ch expr
	for {
		if p.acceptKind(tokHash) {
			c, err := p.parseExpr()
			if err != nil {
				return stmt{}, err
			}
			ch = c
			if err := p.expectKind(tokComma); err != nil {
				return stmt{}, err
			}
		}
		item, err := p.parseDimItem()
		if err != nil {
			return stmt{}, err
		}
		item.channel = ch
		// Virtual arrays need =len. Core string arrays on DECUS listings
		// use the same syntax (DIM C$(13)=12,Z(13)); we must consume it
		// or the rest of the DIM list is dropped.
		if strings.HasSuffix(item.name, "$") && p.acceptOp("=") {
			ln, err := p.parseExpr()
			if err != nil {
				return stmt{}, err
			}
			item.strLen = ln
		}
		s.arrays = append(s.arrays, item)
		if !p.acceptKind(tokComma) {
			break
		}
	}
	return s, nil
}

func (p *parser) parseDimItem() (dimItem, error) {
	name, err := p.identName()
	if err != nil {
		return dimItem{}, err
	}
	if err := p.expectKind(tokLParen); err != nil {
		return dimItem{}, err
	}
	b, err := p.parseExpr()
	if err != nil {
		return dimItem{}, err
	}
	item := dimItem{name: name, bounds: []expr{b}}
	for p.acceptKind(tokComma) {
		b, err := p.parseExpr()
		if err != nil {
			return dimItem{}, err
		}
		item.bounds = append(item.bounds, b)
	}
	if err := p.expectKind(tokRParen); err != nil {
		return dimItem{}, err
	}
	return item, nil
}

func (p *parser) parseData() (stmt, error) {
	if err := p.expectKw("DATA"); err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stData}
	if p.atStop() {
		return s, nil
	}
	for {
		s.data = append(s.data, p.parseDataItem())
		if !p.acceptKind(tokComma) {
			break
		}
	}
	return s, nil
}

// parseDataItem is one DATA field. Empty fields (DATA 1,,3) are 0.
// Unquoted text is kept as a string, so T- in COSAP is "T-" not T minus.
func (p *parser) parseDataItem() value {
	if p.atStop() || p.tok().kind == tokComma {
		return value{}
	}
	if p.tok().kind == tokString {
		v := p.tok().text
		p.i++
		return value{isStr: true, str: v}
	}
	save := p.i
	sign := 1.0
	if p.tok().kind == tokOp && (p.tok().text == "+" || p.tok().text == "-") && p.peek().kind == tokNumber {
		if p.tok().text == "-" {
			sign = -1
		}
		p.i++
	}
	if p.tok().kind == tokNumber {
		v := sign * p.tok().num
		isInt := p.tok().isInt
		p.i++
		if p.atStop() || p.tok().kind == tokComma {
			return value{num: v, isInt: isInt}
		}
		p.i = save
	}
	var b strings.Builder
	for !p.atStop() && p.tok().kind != tokComma {
		b.WriteString(dataTokenText(p.tok()))
		p.i++
	}
	return value{isStr: true, str: b.String()}
}

func dataTokenText(t token) string {
	switch t.kind {
	case tokNumber:
		if t.num == float64(int64(t.num)) {
			return strconv.FormatInt(int64(t.num), 10)
		}
		return strconv.FormatFloat(t.num, 'g', -1, 64)
	case tokLParen:
		return "("
	case tokRParen:
		return ")"
	case tokHash:
		return "#"
	case tokSemi:
		return ";"
	default:
		return t.text
	}
}

func (p *parser) parseRestore() (stmt, error) {
	if err := p.expectKw("RESTORE"); err != nil {
		return stmt{}, err
	}
	if p.atStop() || p.modifierStart() {
		return stmt{kind: stRestore}, nil
	}
	n, err := p.lineRef()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stRestore, expr: n}, nil
}

func (p *parser) parseRead() (stmt, error) {
	if err := p.expectKw("READ"); err != nil {
		return stmt{}, err
	}
	v, err := p.parseVarRef()
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stRead, targets: []*varRef{v}}
	for p.acceptKind(tokComma) {
		v, err := p.parseVarRef()
		if err != nil {
			return stmt{}, err
		}
		s.targets = append(s.targets, v)
	}
	return s, nil
}

func (p *parser) parseOpen() (stmt, error) {
	if err := p.expectKw("OPEN"); err != nil {
		return stmt{}, err
	}
	path, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	mode := "RANDOM"
	if p.acceptKw("FOR") {
		if p.tok().kind == tokKeyword && (p.tok().text == "INPUT" || p.tok().text == "OUTPUT" || p.tok().text == "APPEND" || p.tok().text == "RANDOMIZE") {
			mode = p.tok().text
			if mode == "RANDOMIZE" {
				mode = "RANDOM"
			}
			p.i++
		} else if p.tok().kind == tokIdent && p.tok().text == "RANDOM" {
			mode = "RANDOM"
			p.i++
		} else {
			return stmt{}, basicErr("Syntax error")
		}
	}
	if err := p.expectKw("AS"); err != nil {
		return stmt{}, err
	}
	p.acceptKw("FILE")
	p.acceptKind(tokHash)
	ch, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stOpen, path: path, mode: mode, channel: ch, hasChan: true}
	for {
		if p.atStop() || p.modifierStart() {
			break
		}
		if p.tok().kind == tokComma {
			p.i++
			if p.atStop() || p.modifierStart() {
				break
			}
		} else if !p.openClause() {
			break
		}
		switch {
		case p.acceptKw("RECORDSIZE"):
			rs, err := p.parseExpr()
			if err != nil {
				return stmt{}, err
			}
			s.recSize = rs
		case p.acceptKw("ORGANIZATION"):
			if !p.acceptKw("VIRTUAL") && !p.acceptName("VIRTUAL") {
				return stmt{}, basicErr("Syntax error")
			}
			s.org = "VIRTUAL"
		case p.acceptKw("MAP"):
			name, err := p.identName()
			if err != nil {
				return stmt{}, err
			}
			s.mapName = name
		case p.acceptName("MODE"):
			n, err := p.parseExpr()
			if err != nil {
				return stmt{}, err
			}
			s.modeN = n
		case p.acceptName("CLUSTERSIZE"):
			n, err := p.parseExpr()
			if err != nil {
				return stmt{}, err
			}
			s.clusSize = n
		case p.acceptName("FILESIZE"):
			n, err := p.parseExpr()
			if err != nil {
				return stmt{}, err
			}
			s.fileSize = n
		default:
			return stmt{}, basicErr("Syntax error")
		}
	}
	return s, nil
}

func (p *parser) parseClose() (stmt, error) {
	if err := p.expectKw("CLOSE"); err != nil {
		return stmt{}, err
	}
	p.acceptKw("FILE")
	s := stmt{kind: stClose}
	if p.atStop() {
		return s, nil
	}
	p.acceptKind(tokHash)
	ch, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	s.channel = ch
	s.hasChan = true
	s.channels = []expr{ch}
	for p.acceptKind(tokComma) {
		p.acceptKind(tokHash)
		ch, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.channels = append(s.channels, ch)
	}
	return s, nil
}

func (p *parser) parseRandomize() (stmt, error) {
	if err := p.expectKw("RANDOMIZE"); err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stRandomize}
	if !p.atStop() && p.tok().kind != tokKeyword {
		e, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.seed = e
		s.hasSeed = true
	}
	return s, nil
}

func (p *parser) parseOn() (stmt, error) {
	if err := p.expectKw("ON"); err != nil {
		return stmt{}, err
	}
	if p.acceptKw("ERROR") {
		if err := p.expectKw("GOTO"); err != nil {
			return stmt{}, err
		}
		line, err := p.lineRef()
		if err != nil {
			return stmt{}, err
		}
		return stmt{kind: stOnError, expr: line}, nil
	}
	e, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	kind := stOnGoto
	if p.acceptKw("GOTO") {
		kind = stOnGoto
	} else if p.acceptKw("GOSUB") {
		kind = stOnGosub
	} else {
		return stmt{}, basicErr("Syntax error")
	}
	line, err := p.lineRef()
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: kind, expr: e, lines: []expr{line}}
	for p.acceptKind(tokComma) {
		line, err := p.lineRef()
		if err != nil {
			return stmt{}, err
		}
		s.lines = append(s.lines, line)
	}
	return s, nil
}

func (p *parser) parseDef() (stmt, error) {
	if err := p.expectKw("DEF"); err != nil {
		return stmt{}, err
	}
	if p.tok().kind != tokIdent || !stringsHasPrefix(p.tok().text, "FN") {
		return stmt{}, basicErr("Syntax error")
	}
	name, err := p.identName()
	if err != nil {
		return stmt{}, err
	}
	var params []string
	if p.acceptKind(tokLParen) {
		if p.tok().kind == tokIdent {
			n, err := p.identName()
			if err != nil {
				return stmt{}, err
			}
			params = append(params, n)
			for p.acceptKind(tokComma) {
				n, err := p.identName()
				if err != nil {
					return stmt{}, err
				}
				params = append(params, n)
			}
		}
		if err := p.expectKind(tokRParen); err != nil {
			return stmt{}, err
		}
	}
	// With no = the definition runs on over the following lines until
	// FNEND, and the value is whatever the body last assigned to the
	// function's own name.
	if !p.acceptOp("=") {
		return stmt{kind: stDefMulti, fnName: name, params: params}, nil
	}
	body, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stDef, fnName: name, params: params, fnExpr: body}, nil
}

func stringsHasPrefix(s, pfx string) bool {
	return len(s) >= len(pfx) && s[:len(pfx)] == pfx
}

func stringsHasSuffix(s, sfx string) bool {
	return len(s) >= len(sfx) && s[len(s)-len(sfx):] == sfx
}

func (p *parser) lineRef() (expr, error) {
	if p.tok().kind == tokNumber {
		v := p.tok().num
		if p.markRef {
			p.refs = append(p.refs, p.tok().pos)
		}
		p.i++
		return numLit{v: v}, nil
	}
	return p.parseExpr()
}

// identRaw consumes an identifier without EXTEND/NOEXTEND rules.
// MAT ZER/CON/IDN/TRN/INV use this because they are verbs, not names.
func (p *parser) identRaw() (string, error) {
	if p.tok().kind != tokIdent {
		return "", basicErr("Syntax error")
	}
	name := p.tok().text
	p.i++
	return name, nil
}

func (p *parser) identName() (string, error) {
	name, err := p.identRaw()
	if err != nil {
		return "", err
	}
	if err := p.checkIdent(name); err != nil {
		return "", err
	}
	return name, nil
}

// checkIdent enforces V7 name rules. NOEXTEND is a letter, optional digit,
// and optional $ or % (A, A1, A$, A1$; FN plus the same: FNA, FNR1$).
// EXTEND allows up to 29 characters after the type suffix is stripped.
// Built-ins are exempt.
func (p *parser) checkIdent(name string) error {
	n := name
	if strings.HasSuffix(n, "$") || strings.HasSuffix(n, "%") {
		n = n[:len(n)-1]
	}
	if p.extend {
		if len(n) == 0 || len(n) > 29 {
			return basicErr("Syntax error")
		}
		return nil
	}
	if builtins[name] {
		return nil
	}
	if strings.HasPrefix(n, "FN") {
		n = n[2:]
	}
	if len(n) == 0 || n[0] < 'A' || n[0] > 'Z' {
		return basicErr("Syntax error")
	}
	n = n[1:]
	if len(n) == 0 {
		return nil
	}
	if len(n) == 1 && n[0] >= '0' && n[0] <= '9' {
		return nil
	}
	return basicErr("Syntax error")
}

func (p *parser) parseVarRef() (*varRef, error) {
	name, err := p.identName()
	if err != nil {
		return nil, err
	}
	v := &varRef{name: name}
	if p.acceptKind(tokLParen) {
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		v.indices = append(v.indices, e)
		for p.acceptKind(tokComma) {
			e, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			v.indices = append(v.indices, e)
		}
		if err := p.expectKind(tokRParen); err != nil {
			return nil, err
		}
	}
	return v, nil
}

func (p *parser) parseExpr() (expr, error) { return p.parseOr() }

func (p *parser) parseOr() (expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for {
		op := ""
		switch {
		case p.acceptKw("OR"):
			op = "OR"
		case p.acceptKw("XOR"):
			op = "XOR"
		case p.acceptKw("EQV"):
			op = "EQV"
		case p.acceptKw("IMP"):
			op = "IMP"
		default:
			return left, nil
		}
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = binExpr{op: op, l: left, r: right}
	}
}

func (p *parser) parseAnd() (expr, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.acceptKw("AND") {
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = binExpr{op: "AND", l: left, r: right}
	}
	return left, nil
}

func (p *parser) parseNot() (expr, error) {
	if p.acceptKw("NOT") {
		x, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return unaryExpr{op: "NOT", x: x}, nil
	}
	return p.parseRel()
}

func (p *parser) parseRel() (expr, error) {
	left, err := p.parseAdd()
	if err != nil {
		return nil, err
	}
	for p.tok().kind == tokOp {
		op := p.tok().text
		switch op {
		case "=", "<>", "<", ">", "<=", ">=", "==":
			p.i++
			right, err := p.parseAdd()
			if err != nil {
				return nil, err
			}
			left = binExpr{op: op, l: left, r: right}
			continue
		}
		break
	}
	return left, nil
}

func (p *parser) parseAdd() (expr, error) {
	left, err := p.parseMul()
	if err != nil {
		return nil, err
	}
	for p.tok().kind == tokOp && (p.tok().text == "+" || p.tok().text == "-") {
		op := p.tok().text
		p.i++
		right, err := p.parseMul()
		if err != nil {
			return nil, err
		}
		left = binExpr{op: op, l: left, r: right}
	}
	return left, nil
}

func (p *parser) parseMul() (expr, error) {
	left, err := p.parsePow()
	if err != nil {
		return nil, err
	}
	for {
		if p.tok().kind == tokOp && (p.tok().text == "*" || p.tok().text == "/") {
			op := p.tok().text
			p.i++
			right, err := p.parsePow()
			if err != nil {
				return nil, err
			}
			left = binExpr{op: op, l: left, r: right}
			continue
		}
		if p.acceptKw("MOD") {
			right, err := p.parsePow()
			if err != nil {
				return nil, err
			}
			left = binExpr{op: "MOD", l: left, r: right}
			continue
		}
		if p.tok().kind == tokBackslash {
			if p.backslashStartsStatement() {
				break
			}
			p.i++
			right, err := p.parsePow()
			if err != nil {
				return nil, err
			}
			left = binExpr{op: `\`, l: left, r: right}
			continue
		}
		break
	}
	return left, nil
}

func (p *parser) parsePow() (expr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	if p.tok().kind == tokOp && p.tok().text == "^" {
		p.i++
		right, err := p.parsePow()
		if err != nil {
			return nil, err
		}
		return binExpr{op: "^", l: left, r: right}, nil
	}
	return left, nil
}

func (p *parser) parseUnary() (expr, error) {
	if p.tok().kind == tokOp && (p.tok().text == "+" || p.tok().text == "-") {
		op := p.tok().text
		p.i++
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return unaryExpr{op: op, x: x}, nil
	}
	return p.parsePrimary()
}

func (p *parser) parsePrimary() (expr, error) {
	if p.acceptKind(tokLParen) {
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if err := p.expectKind(tokRParen); err != nil {
			return nil, err
		}
		return e, nil
	}
	if p.tok().kind == tokNumber {
		v := p.tok().num
		isInt := p.tok().isInt
		p.i++
		return numLit{v: v, isInt: isInt}, nil
	}
	if p.tok().kind == tokString {
		v := p.tok().text
		p.i++
		return strLit{v: v}, nil
	}
	if p.tok().kind == tokKeyword && (p.tok().text == "TAB" || p.tok().text == "SPC") {
		name := p.tok().text
		p.i++
		if err := p.expectKind(tokLParen); err != nil {
			return nil, err
		}
		a, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if err := p.expectKind(tokRParen); err != nil {
			return nil, err
		}
		return callExpr{name: name, args: []expr{a}}, nil
	}
	if p.tok().kind == tokIdent {
		name := p.tok().text
		p.i++
		if p.acceptKind(tokLParen) {
			var args []expr
			if p.tok().kind != tokRParen {
				a, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				args = append(args, a)
				for p.acceptKind(tokComma) {
					a, err := p.parseExpr()
					if err != nil {
						return nil, err
					}
					args = append(args, a)
				}
			}
			if err := p.expectKind(tokRParen); err != nil {
				return nil, err
			}
			if alias, ok := builtinAlias[name]; ok {
				name = alias
			} else if !builtins[name] && builtins[name+"$"] {
				name = name + "$"
			}
			if builtins[name] || stringsHasPrefix(name, "FN") {
				if stringsHasPrefix(name, "FN") {
					if err := p.checkIdent(name); err != nil {
						return nil, err
					}
				}
				return callExpr{name: name, args: args}, nil
			}
			if err := p.checkIdent(name); err != nil {
				return nil, err
			}
			return varRef{name: name, indices: args}, nil
		}
		if name == "DATE$" || name == "TIME$" || name == "DATE" || name == "TIME" || name == "PI" || builtins[name] {
			return callExpr{name: name}, nil
		}
		if err := p.checkIdent(name); err != nil {
			return nil, err
		}
		return varRef{name: name}, nil
	}
	return nil, basicErr("Syntax error")
}

func (p *parser) modifierStart() bool {
	if p.tok().kind != tokKeyword {
		return false
	}
	switch p.tok().text {
	case "IF", "UNLESS", "WHILE", "UNTIL", "FOR":
		return true
	}
	return false
}

func canModify(k stmtKind) bool {
	switch k {
	case stRem, stData, stFor, stNext, stWhile, stUntil, stDef, stOnError, stResume,
		stDefMulti, stFnEnd:
		return false
	}
	return true
}

func (p *parser) parseModifiers(s *stmt) error {
	if !canModify(s.kind) {
		return nil
	}
	for p.modifierStart() {
		kw := p.tok().text
		p.i++
		mod := modifier{kind: kw}
		switch kw {
		case "IF", "UNLESS", "WHILE", "UNTIL":
			cond, err := p.parseExpr()
			if err != nil {
				return err
			}
			mod.cond = cond
		case "FOR":
			name, err := p.identName()
			if err != nil {
				return err
			}
			if err := p.expectOp("="); err != nil {
				return err
			}
			start, err := p.parseExpr()
			if err != nil {
				return err
			}
			mod.forVar = name
			mod.start = start
			if err := p.parseForBound(&mod.end, &mod.cond, &mod.forCond, &mod.step); err != nil {
				return err
			}
		}
		s.mods = append(s.mods, mod)
	}
	return nil
}

func (p *parser) parseChange() (stmt, error) {
	if err := p.expectKw("CHANGE"); err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stChange}
	if p.tok().kind == tokIdent {
		next := tokEOF
		if p.i+1 < len(p.tokens) {
			next = p.tokens[p.i+1].kind
		}
		if next == tokLParen {
			e, err := p.parseExpr()
			if err != nil {
				return stmt{}, err
			}
			s.fromExpr = e
		} else {
			name, err := p.identName()
			if err != nil {
				return stmt{}, err
			}
			s.fromName = name
			if stringsHasSuffix(name, "$") {
				s.fromExpr = varRef{name: name}
			}
		}
	} else {
		e, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.fromExpr = e
	}
	if err := p.expectKw("TO"); err != nil {
		return stmt{}, err
	}
	to, err := p.identName()
	if err != nil {
		return stmt{}, err
	}
	s.toName = to
	return s, nil
}

func (p *parser) parseGetPut(kind stmtKind) (stmt, error) {
	p.i++ // GET or PUT already matched
	p.acceptKind(tokHash)
	ch, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: kind, channel: ch, hasChan: true}
	if p.tok().kind == tokComma {
		p.i++
	}
	if p.acceptKw("RECORD") {
		rec, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.record = rec
		s.hasRec = true
	}
	return s, nil
}

func (p *parser) parseField() (stmt, error) {
	if err := p.expectKw("FIELD"); err != nil {
		return stmt{}, err
	}
	p.acceptKind(tokHash)
	ch, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stField, channel: ch, hasChan: true}
	if !p.acceptKind(tokComma) {
		return stmt{}, basicErr("Syntax error")
	}
	for {
		length, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		if err := p.expectKw("AS"); err != nil {
			return stmt{}, err
		}
		v, err := p.parseVarRef()
		if err != nil {
			return stmt{}, err
		}
		s.fields = append(s.fields, fieldItem{length: length, name: v.name, indices: v.indices})
		if !p.acceptKind(tokComma) {
			break
		}
	}
	return s, nil
}

func (p *parser) parseLRset(kind stmtKind) (stmt, error) {
	p.i++
	v, err := p.parseVarRef()
	if err != nil {
		return stmt{}, err
	}
	if err := p.expectOp("="); err != nil {
		return stmt{}, err
	}
	e, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: kind, target: v, expr: e}, nil
}

func (p *parser) parseResume() (stmt, error) {
	if err := p.expectKw("RESUME"); err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stResume}
	if p.acceptKw("NEXT") {
		s.resumeNxt = true
		return s, nil
	}
	if !p.atStop() && !p.modifierStart() {
		line, err := p.lineRef()
		if err != nil {
			return stmt{}, err
		}
		s.expr = line
	}
	return s, nil
}

func (p *parser) parseMat() (stmt, error) {
	if err := p.expectKw("MAT"); err != nil {
		return stmt{}, err
	}
	if p.acceptKw("READ") {
		return p.parseMatList("READ")
	}
	if p.acceptKw("PRINT") {
		return p.parseMatPrint()
	}
	if p.acceptKw("INPUT") {
		return p.parseMatList("INPUT")
	}
	dest, err := p.identName()
	if err != nil {
		return stmt{}, err
	}
	if err := p.expectOp("="); err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stMat, matDest: dest}
	if p.acceptKind(tokLParen) {
		sc, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		if err := p.expectKind(tokRParen); err != nil {
			return stmt{}, err
		}
		if err := p.expectOp("*"); err != nil {
			return stmt{}, err
		}
		src, err := p.identName()
		if err != nil {
			return stmt{}, err
		}
		s.matKind = "SCALE"
		s.expr = sc
		s.matLeft = src
		return s, nil
	}
	name, err := p.identRaw()
	if err != nil {
		return stmt{}, err
	}
	switch name {
	case "ZER", "CON", "IDN":
		s.matKind = name
		if p.acceptKind(tokLParen) {
			if !p.acceptKind(tokRParen) {
				b, err := p.parseExpr()
				if err != nil {
					return stmt{}, err
				}
				s.matBounds = []expr{b}
				for p.acceptKind(tokComma) {
					b, err := p.parseExpr()
					if err != nil {
						return stmt{}, err
					}
					s.matBounds = append(s.matBounds, b)
				}
				if err := p.expectKind(tokRParen); err != nil {
					return stmt{}, err
				}
			}
		}
		return s, nil
	case "TRN", "INV":
		if err := p.expectKind(tokLParen); err != nil {
			return stmt{}, err
		}
		src, err := p.identName()
		if err != nil {
			return stmt{}, err
		}
		if err := p.expectKind(tokRParen); err != nil {
			return stmt{}, err
		}
		s.matKind = name
		s.matLeft = src
		return s, nil
	}
	if err := p.checkIdent(name); err != nil {
		return stmt{}, err
	}
	if p.acceptOp("+") {
		right, err := p.identName()
		if err != nil {
			return stmt{}, err
		}
		s.matKind = "ADD"
		s.matLeft = name
		s.matRight = right
		return s, nil
	}
	if p.acceptOp("-") {
		right, err := p.identName()
		if err != nil {
			return stmt{}, err
		}
		s.matKind = "SUB"
		s.matLeft = name
		s.matRight = right
		return s, nil
	}
	if p.acceptOp("*") {
		right, err := p.identName()
		if err != nil {
			return stmt{}, err
		}
		s.matKind = "MUL"
		s.matLeft = name
		s.matRight = right
		return s, nil
	}
	s.matKind = "COPY"
	s.matLeft = name
	return s, nil
}

func (p *parser) parseMatList(kind string) (stmt, error) {
	s := stmt{kind: stMat, matKind: kind}
	name, err := p.identName()
	if err != nil {
		return stmt{}, err
	}
	s.matNames = []string{name}
	if p.acceptKind(tokLParen) {
		bounds, err := p.parseMatBounds()
		if err != nil {
			return stmt{}, err
		}
		s.matBounds = bounds
		s.matDest = name
	}
	for p.acceptKind(tokComma) {
		name, err := p.identName()
		if err != nil {
			return stmt{}, err
		}
		s.matNames = append(s.matNames, name)
		if p.acceptKind(tokLParen) {
			if _, err := p.parseMatBounds(); err != nil {
				return stmt{}, err
			}
		}
	}
	return s, nil
}

func (p *parser) parseMatBounds() ([]expr, error) {
	b, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	bounds := []expr{b}
	for p.acceptKind(tokComma) {
		b, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		bounds = append(bounds, b)
	}
	if err := p.expectKind(tokRParen); err != nil {
		return nil, err
	}
	return bounds, nil
}

func (p *parser) parseMatPrint() (stmt, error) {
	s := stmt{kind: stMat, matKind: "PRINT", trailing: "NL"}
	name, err := p.identName()
	if err != nil {
		return stmt{}, err
	}
	s.matNames = []string{name}
	for {
		if p.acceptKind(tokComma) {
			s.trailing = "TAB"
			if p.atStop() || p.modifierStart() {
				break
			}
			name, err := p.identName()
			if err != nil {
				return stmt{}, err
			}
			s.matNames = append(s.matNames, name)
			continue
		}
		if p.acceptKind(tokSemi) {
			s.trailing = "NONE"
			if p.atStop() || p.modifierStart() {
				break
			}
			name, err := p.identName()
			if err != nil {
				return stmt{}, err
			}
			s.matNames = append(s.matNames, name)
			continue
		}
		break
	}
	return s, nil
}

func (p *parser) parseChain() (stmt, error) {
	if err := p.expectKw("CHAIN"); err != nil {
		return stmt{}, err
	}
	path, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stChain, path: path}
	if p.acceptKw("LINE") {
		line, err := p.lineRef()
		if err != nil {
			return stmt{}, err
		}
		s.expr = line
	} else if p.chainLineOK() {
		line, err := p.parseExpr()
		if err != nil {
			return stmt{}, err
		}
		s.expr = line
	}
	return s, nil
}

func (p *parser) chainLineOK() bool {
	if p.atStop() || p.modifierStart() {
		return false
	}
	t := p.tok()
	if t.kind == tokKeyword {
		return false
	}
	return t.kind == tokNumber || t.kind == tokIdent || t.kind == tokLParen
}

func (p *parser) parseSleep() (stmt, error) {
	if err := p.expectKw("SLEEP"); err != nil {
		return stmt{}, err
	}
	n, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stSleep, expr: n}, nil
}

func (p *parser) parseKill() (stmt, error) {
	if err := p.expectKw("KILL"); err != nil {
		return stmt{}, err
	}
	path, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stKill, path: path}, nil
}

func (p *parser) parseName() (stmt, error) {
	if err := p.expectKw("NAME"); err != nil {
		return stmt{}, err
	}
	old, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	if err := p.expectKw("AS"); err != nil {
		return stmt{}, err
	}
	newp, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stName, fromExpr: old, expr: newp}, nil
}

func (p *parser) parseCommon() (stmt, error) {
	if err := p.expectKw("COMMON"); err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stCommon}
	for {
		name, err := p.identName()
		if err != nil {
			return stmt{}, err
		}
		item := dimItem{name: name}
		if p.acceptKind(tokLParen) {
			b, err := p.parseExpr()
			if err != nil {
				return stmt{}, err
			}
			item.bounds = []expr{b}
			for p.acceptKind(tokComma) {
				b, err := p.parseExpr()
				if err != nil {
					return stmt{}, err
				}
				item.bounds = append(item.bounds, b)
			}
			if err := p.expectKind(tokRParen); err != nil {
				return stmt{}, err
			}
			if strings.HasSuffix(name, "$") && p.acceptOp("=") {
				ln, err := p.parseExpr()
				if err != nil {
					return stmt{}, err
				}
				item.strLen = ln
			}
		}
		s.arrays = append(s.arrays, item)
		if !p.acceptKind(tokComma) {
			break
		}
	}
	return s, nil
}

func (p *parser) parseWait() (stmt, error) {
	if err := p.expectKw("WAIT"); err != nil {
		return stmt{}, err
	}
	n, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stWait, expr: n}, nil
}

func (p *parser) parseUnlock() (stmt, error) {
	if err := p.expectKw("UNLOCK"); err != nil {
		return stmt{}, err
	}
	p.acceptKw("FILE")
	p.acceptKind(tokHash)
	ch, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stUnlock, channel: ch, hasChan: true}, nil
}

func (p *parser) parseScale() (stmt, error) {
	if err := p.expectKw("SCALE"); err != nil {
		return stmt{}, err
	}
	n, err := p.parseExpr()
	if err != nil {
		return stmt{}, err
	}
	return stmt{kind: stScale, expr: n}, nil
}

func (p *parser) parseMap() (stmt, error) {
	if err := p.expectKw("MAP"); err != nil {
		return stmt{}, err
	}
	if err := p.expectKind(tokLParen); err != nil {
		return stmt{}, err
	}
	name, err := p.identName()
	if err != nil {
		return stmt{}, err
	}
	if err := p.expectKind(tokRParen); err != nil {
		return stmt{}, err
	}
	field, err := p.parseMapField()
	if err != nil {
		return stmt{}, err
	}
	s := stmt{kind: stMap, mapName: name, mapFields: []mapField{field}}
	for p.acceptKind(tokComma) {
		field, err := p.parseMapField()
		if err != nil {
			return stmt{}, err
		}
		s.mapFields = append(s.mapFields, field)
	}
	return s, nil
}

func (p *parser) parseMapField() (mapField, error) {
	f := mapField{}
	if p.tok().kind == tokIdent || p.tok().kind == tokKeyword {
		if mapTypeName(p.tok().text) {
			f.typ = p.tok().text
			p.i++
		}
	}
	name, err := p.identName()
	if err != nil {
		return mapField{}, err
	}
	f.name = name
	if f.typ == "" {
		if strings.HasSuffix(name, "$") {
			f.typ = "STRING"
		} else {
			f.typ = "INTEGER"
		}
	}
	if p.acceptOp("=") {
		sz, err := p.parseExpr()
		if err != nil {
			return mapField{}, err
		}
		f.size = sz
	}
	return f, nil
}

func mapTypeName(s string) bool {
	switch s {
	case "LONG", "STRING", "WORD", "BYTE", "INTEGER", "SINGLE", "DOUBLE", "FLOAT":
		return true
	}
	return false
}
