package rsts

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// BasicError is a BASIC-PLUS error. Code is the ERR number when set;
// Line is 0 when the error is not tied to a program line.
type BasicError struct {
	Msg  string
	Line int // 0 means no line
	Code int
}

func (e *BasicError) Error() string {
	if e.Line != 0 {
		return fmt.Sprintf("?%s at line %d", e.Msg, e.Line)
	}
	return "?" + e.Msg
}

func basicErr(msg string) error { return &BasicError{Msg: msg} }

func basicErrAt(msg string, line int) error { return &BasicError{Msg: msg, Line: line} }

func basicErrCode(msg string, code int) error {
	return &BasicError{Msg: msg, Code: code}
}

func attachLine(err error, line int) error {
	if err == nil {
		return nil
	}
	if be, ok := err.(*BasicError); ok && be.Line == 0 && line != 0 {
		return &BasicError{Msg: be.Msg, Line: line, Code: be.Code}
	}
	return err
}

var keywords = map[string]bool{
	"PRINT": true, "INPUT": true, "LET": true, "GOTO": true, "GOSUB": true,
	"RETURN": true, "IF": true, "THEN": true, "ELSE": true, "FOR": true,
	"TO": true, "STEP": true, "NEXT": true, "WHILE": true, "UNTIL": true,
	"DIM": true, "DATA": true, "READ": true, "RESTORE": true, "END": true,
	"STOP": true, "REM": true, "RUN": true, "LIST": true, "NEW": true,
	"OLD": true, "SAVE": true, "DELETE": true, "OPEN": true, "CLOSE": true,
	"AS": true, "FILE": true, "OUTPUT": true, "APPEND": true, "RANDOMIZE": true, "RANDOM": true,
	"ON": true, "DEF": true, "AND": true, "OR": true, "NOT": true, "MOD": true,
	"GO": true, "TAB": true, "SPC": true, "LINE": true, "REPLACE": true,
	"CLEAR": true, "CHAIN": true, "NAME": true, "KILL": true, "SLEEP": true,
	"ERROR": true, "RESUME": true,
	"CHANGE": true, "USING": true, "GET": true, "PUT": true, "FIELD": true,
	"LSET": true, "RSET": true, "RECORD": true, "RECORDSIZE": true, "UNLESS": true,
	"MAT": true, "MAP": true, "ORGANIZATION": true, "VIRTUAL": true,
	"FNEND": true, "FNEXIT": true,
	"EXTEND": true, "NOEXTEND": true, "COMMON": true, "WAIT": true, "UNLOCK": true,
	"SCALE": true, "XOR": true, "EQV": true, "IMP": true,
}

var statementStarters = map[string]bool{
	"PRINT": true, "INPUT": true, "LET": true, "GOTO": true, "GOSUB": true,
	"RETURN": true, "IF": true, "FOR": true, "NEXT": true, "WHILE": true,
	"DIM": true, "DATA": true, "READ": true, "RESTORE": true, "END": true,
	"STOP": true, "REM": true, "OPEN": true, "CLOSE": true, "RANDOMIZE": true,
	"ON": true, "DEF": true, "CHANGE": true, "LINE": true, "UNTIL": true,
	"GET": true, "PUT": true, "FIELD": true, "LSET": true, "RSET": true,
	"RESUME": true, "MAT": true, "MAP": true,
	"CHAIN": true, "SLEEP": true, "KILL": true, "NAME": true,
	"FNEND": true, "FNEXIT": true,
	"EXTEND": true, "NOEXTEND": true, "COMMON": true, "WAIT": true, "UNLOCK": true,
	"SCALE": true,
}

var builtins = map[string]bool{
	"ABS": true, "INT": true, "SGN": true, "SQR": true, "SIN": true, "COS": true,
	"TAN": true, "ATN": true, "LOG": true, "EXP": true, "RND": true, "LEN": true,
	"LEFT$": true, "RIGHT$": true, "MID$": true, "INSTR": true, "CHR$": true,
	"ASC": true, "ASCII": true, "STR$": true, "VAL": true, "TAB": true, "SPC": true, "DATE$": true,
	"TIME$": true, "SPACE$": true, "STRING$": true, "POS": true, "FIX": true,
	"LOG10": true, "PI": true, "SYS": true, "ERR": true, "ERL": true,
	"CVT%$": true, "CVT$%": true, "CVTF$": true, "CVT$F": true, "CVT$$": true,
	"XLATE": true, "XLATE$": true, "SPEC%": true,
	"PEEK": true, "SWAP%": true, "TIME": true, "DATE": true,
	"NUM1$": true, "NUM$": true,
	// String arithmetic: exact decimal held as characters.
	"SUM$": true, "DIF$": true, "PROD$": true, "QUO$": true,
	"COMP%": true, "PLACE$": true, "RAD$": true,
	// Set by the last operation rather than called with arguments.
	"RECOUNT": true, "STATUS": true, "DET": true, "NUM": true, "NUM2": true,
}

// keywordsByLen is every reserved word, longest first, so GOTO wins over GO
// and RANDOMIZE over RANDOM when the letters are jammed against the next token.
var keywordsByLen []string

func init() {
	for kw := range keywords {
		keywordsByLen = append(keywordsByLen, kw)
	}
	sort.Slice(keywordsByLen, func(i, j int) bool {
		if len(keywordsByLen[i]) != len(keywordsByLen[j]) {
			return len(keywordsByLen[i]) > len(keywordsByLen[j])
		}
		return keywordsByLen[i] < keywordsByLen[j]
	})
}

type tokKind int

const (
	tokEOF tokKind = iota
	tokEOL
	tokNumber
	tokString
	tokIdent
	tokKeyword
	tokOp
	tokLParen
	tokRParen
	tokComma
	tokSemi
	tokHash
	tokBackslash
	tokColon
)

type token struct {
	kind  tokKind
	num   float64
	isInt bool
	text  string
	pos   int
}

func tokenize(text string) ([]token, error) {
	t := tokenizer{text: text}
	return t.run()
}

type tokenizer struct {
	text string
	i    int
}

func (t *tokenizer) run() ([]token, error) {
	var tokens []token
	n := len(t.text)
	for t.i < n {
		ch := t.text[t.i]
		if ch == ' ' || ch == '\t' || ch == '\r' || (ch < ' ' && ch != '\n') {
			t.i++
			continue
		}
		if ch == '&' {
			j := t.i + 1
			for j < n && (t.text[j] == ' ' || t.text[j] == '\t') {
				j++
			}
			if j < n && t.text[j] == '\r' {
				j++
			}
			if j >= n || t.text[j] == '\n' {
				t.i = j
				if t.i < n && t.text[t.i] == '\n' {
					t.i++
				}
				continue
			}
			tokens = append(tokens, token{kind: tokKeyword, text: "PRINT", pos: t.i})
			t.i++
			continue
		}
		if ch == '\n' {
			tokens = append(tokens, token{kind: tokEOL, text: "\n", pos: t.i})
			t.i++
			continue
		}
		if ch == '!' {
			t.skipComment()
			continue
		}
		if ch == '"' || ch == '\'' {
			tok, err := t.readString()
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, tok)
			continue
		}
		if unicode.IsDigit(rune(ch)) || (ch == '.' && t.i+1 < n && unicode.IsDigit(rune(t.text[t.i+1]))) {
			tok, err := t.readNumber()
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, tok)
			continue
		}
		if unicode.IsLetter(rune(ch)) {
			tokens = append(tokens, t.readIdent())
			continue
		}
		pos := t.i
		if t.i+1 < n {
			two := t.text[t.i : t.i+2]
			switch two {
			case "<>", "<=", ">=", "==", "**":
				op := two
				if two == "**" {
					op = "^"
				}
				tokens = append(tokens, token{kind: tokOp, text: op, pos: pos})
				t.i += 2
				continue
			}
		}
		switch ch {
		case '=', '+', '-', '*', '/', '^', '<', '>':
			tokens = append(tokens, token{kind: tokOp, text: string(ch), pos: pos})
			t.i++
		case '\\':
			tokens = append(tokens, token{kind: tokBackslash, text: `\`, pos: pos})
			t.i++
		case '(':
			tokens = append(tokens, token{kind: tokLParen, text: "(", pos: pos})
			t.i++
		case ')':
			tokens = append(tokens, token{kind: tokRParen, text: ")", pos: pos})
			t.i++
		case ',':
			tokens = append(tokens, token{kind: tokComma, text: ",", pos: pos})
			t.i++
		case ';':
			tokens = append(tokens, token{kind: tokSemi, text: ";", pos: pos})
			t.i++
		case '#':
			tokens = append(tokens, token{kind: tokHash, text: "#", pos: pos})
			t.i++
		case ':':
			tokens = append(tokens, token{kind: tokColon, text: ":", pos: pos})
			t.i++
		default:
			return nil, basicErr(fmt.Sprintf("Illegal character '%c'", ch))
		}
	}
	tokens = append(tokens, token{kind: tokEOF, pos: t.i})
	return tokens, nil
}

func (t *tokenizer) readString() (token, error) {
	pos := t.i
	quote := t.text[t.i]
	t.i++
	var b strings.Builder
	n := len(t.text)
	for t.i < n {
		ch := t.text[t.i]
		if ch == quote {
			if t.i+1 < n && t.text[t.i+1] == quote {
				b.WriteByte(quote)
				t.i += 2
				continue
			}
			t.i++
			return token{kind: tokString, text: b.String(), pos: pos}, nil
		}
		if ch == '\n' {
			return token{kind: tokString, text: b.String(), pos: pos}, nil
		}
		b.WriteByte(ch)
		t.i++
	}
	return token{kind: tokString, text: b.String(), pos: pos}, nil
}

func (t *tokenizer) readNumber() (token, error) {
	pos := t.i
	n := len(t.text)
	rawStart := t.i
	for t.i < n && (unicode.IsDigit(rune(t.text[t.i])) || t.text[t.i] == '.') {
		t.i++
	}
	if t.i < n && (t.text[t.i] == 'e' || t.text[t.i] == 'E') {
		j := t.i + 1
		for j < n && (t.text[j] == ' ' || t.text[j] == '\t') {
			j++
		}
		if j < n && (t.text[j] == '+' || t.text[j] == '-') {
			j++
			for j < n && (t.text[j] == ' ' || t.text[j] == '\t') {
				j++
			}
		}
		k := j
		for k < n && unicode.IsDigit(rune(t.text[k])) {
			k++
		}
		if k > j {
			t.i = k
		}
	}
	raw := t.text[rawStart:t.i]
	raw = strings.ReplaceAll(strings.ReplaceAll(raw, " ", ""), "\t", "")
	integer := false
	if t.i < n && t.text[t.i] == '%' {
		integer = true
		t.i++
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return token{}, basicErr("Illegal number")
	}
	if integer {
		v = float64(int(v))
	}
	return token{kind: tokNumber, num: v, isInt: integer, pos: pos}, nil
}

func (t *tokenizer) readIdent() token {
	pos := t.i
	n := len(t.text)
	start := t.i
	for t.i < n {
		ch := t.text[t.i]
		if unicode.IsLetter(rune(ch)) || unicode.IsDigit(rune(ch)) || ch == '_' {
			t.i++
			continue
		}
		break
	}
	// $ and % are type suffixes and end the name, so N$S0 is N$ then S0.
	for t.i < n && (t.text[t.i] == '$' || t.text[t.i] == '%') {
		t.i++
	}
	// CVT$F and friends put $ in the middle of letters. Take the longer
	// token only when that whole spelling is a built-in.
	j := t.i
	for j < n {
		ch := t.text[j]
		if unicode.IsLetter(rune(ch)) || unicode.IsDigit(rune(ch)) || ch == '_' || ch == '$' || ch == '%' {
			j++
			continue
		}
		break
	}
	if j > t.i && builtins[strings.ToUpper(t.text[start:j])] {
		t.i = j
	}
	name := strings.ToUpper(t.text[start:t.i])
	if strings.HasPrefix(name, "REM") {
		t.i = start + 3
		t.skipComment()
		return token{kind: tokKeyword, text: "REM", pos: pos}
	}
	if name == "RANDOM" {
		return token{kind: tokKeyword, text: "RANDOMIZE", pos: pos}
	}
	if name == "GO" && t.peekWord() == "TO" {
		t.skipWS()
		t.i += 2
		return token{kind: tokKeyword, text: "GOTO", pos: pos}
	}
	if keywords[name] {
		if name == "RANDOM" {
			name = "RANDOMIZE"
		}
		return token{kind: tokKeyword, text: name, pos: pos}
	}
	if builtins[name] {
		return token{kind: tokIdent, text: name, pos: pos}
	}
	best := ""
	for _, kw := range keywordsByLen {
		if len(kw) >= len(name) || !strings.HasPrefix(name, kw) {
			continue
		}
		if kw == "TAB" || kw == "SPC" || kw == "AND" || kw == "OR" || kw == "NOT" || kw == "MOD" || kw == "XOR" || kw == "EQV" || kw == "IMP" {
			continue
		}
		rest := name[len(kw):]
		if !jammedKeywordRest(kw, rest) {
			continue
		}
		best = kw
		break
	}
	if best != "" {
		t.i = start + len(best)
		if best == "RANDOM" {
			best = "RANDOMIZE"
		}
		if best == "GO" && t.peekWord() == "TO" {
			t.skipWS()
			t.i += 2
			best = "GOTO"
		}
		return token{kind: tokKeyword, text: best, pos: pos}
	}
	return token{kind: tokIdent, text: name, pos: pos}
}

func jammedKeywordRest(kw, rest string) bool {
	if kw == "GO" {
		return false
	}
	if rest == "" {
		return false
	}
	if strings.HasSuffix(rest, "$") || strings.HasSuffix(rest, "%") {
		rest = rest[:len(rest)-1]
		if rest == "" {
			return false
		}
	}
	digit := true
	for i := 0; i < len(rest); i++ {
		if rest[i] < '0' || rest[i] > '9' {
			digit = false
			break
		}
	}
	if digit {
		return true
	}
	if keywords[rest] {
		return true
	}
	if strings.HasPrefix(rest, "FN") {
		return true
	}
	if rest[0] < 'A' || rest[0] > 'Z' {
		return false
	}
	rest = rest[1:]
	if rest == "" {
		return true
	}
	return len(rest) == 1 && rest[0] >= '0' && rest[0] <= '9'
}

var builtinAlias = map[string]string{
	"LEFT": "LEFT$", "RIGHT": "RIGHT$", "MID": "MID$",
	"CHR": "CHR$", "STR": "STR$", "SPACE": "SPACE$", "STRING": "STRING$",
	"NUM1": "NUM1$", "XLATE": "XLATE$",
}

func (t *tokenizer) skipComment() {
	n := len(t.text)
	for t.i < n && t.text[t.i] != '\\' && t.text[t.i] != '\n' {
		t.i++
	}
}

func (t *tokenizer) skipWS() {
	for t.i < len(t.text) && (t.text[t.i] == ' ' || t.text[t.i] == '\t') {
		t.i++
	}
}

func (t *tokenizer) peekWord() string {
	j := t.i
	n := len(t.text)
	for j < n && (t.text[j] == ' ' || t.text[j] == '\t') {
		j++
	}
	k := j
	for k < n && unicode.IsLetter(rune(t.text[k])) {
		k++
	}
	return strings.ToUpper(t.text[j:k])
}
