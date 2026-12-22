package mask

import (
	"strings"
	"unicode"
)

// The label of a machine is its name. An inventory writes what each address is next to it, in any
// layout: "- VENDASX: 10.1.2.3, SQL Server", "VENDASX (Banco/TCP): db1.acme.intra", "| VENDASX |
// 10.1.2.3 |", "VENDASX<tab>10.1.2.3", "10.1.2.3 (VENDASX)". Masking the address and leaving the
// label gives the address away: the label is often the first piece of the host itself.
//
// So the rule does not read layouts: it starts from a machine already found (an internal IP, a host)
// and takes the neighboring cell of the same record. What tells a name from a field ("host: x",
// "DB_HOST=x", "Servidor: x") is the vocabulary the other rules already use.

func init() {
	registerDecider(Decider{Name: "machine-label", Decide: decideMachineLabels})
}

// machineLabel: the neighboring cell of a machine.
type machineLabel struct {
	words  [][2]int // its words that are not vocabulary
	common [][2]int // its words that are dictionary words: a name only by the company of the others
	weak   bool     // an assignment, a single space or a cell after the machine: a name only in a list
}

func isMachine(typ string) bool { return typ == "ip" || typ == "host" || typ == objTypePrefix+"server" }

func decideMachineLabels(c *TextCtx) {
	var ms ranges
	for _, f := range c.Findings {
		if isMachine(f.Type) {
			ms = append(ms, [2]int{f.Start, f.End})
		}
	}
	for _, w := range machineLabels(c.S, ms, coverage(c.Findings)) {
		c.Decide(w[0], w[1], knownEnt(c, c.S[w[0]:w[1]], "server"), "machine-label")
	}
}

// machineLabels: the same rule over the pieces of the conversation memory (ts): a host known from
// another text of the conversation is only found there, after the deciders.
func (l *Batch) machineLabels(s string, ts []snippet) []snippet {
	var ms, cov ranges
	for _, t := range ts {
		cov = append(cov, [2]int{t.Start, t.End})
		if isMachine(t.Type) {
			ms = append(ms, [2]int{t.Start, t.End})
		}
	}
	if len(ms) == 0 || !l.m.objMask("server") {
		return ts
	}
	out := ts
	for _, w := range machineLabels(s, ms, coverageOf(cov)) {
		v := s[w[0]:w[1]]
		if !wholeValue(s, w[0], w[1]) || publicSystem(v) || isPseudoObj(v) {
			continue
		}
		ent, ok := l.m.learnedEnt(v)
		if !ok {
			ent = "server"
		}
		if len(out) == len(ts) {
			out = append([]snippet{}, ts...)
		}
		trace("memory", "machine-label", ent, s, w[0], w[1], "masked")
		out = append(out, snippet{Start: w[0], End: w[1], Type: objTypePrefix + ent})
	}
	sortSnippets(out)
	return out
}

// machineLabels: the words of s that name the machines ms (see above), without the ones in cov.
func machineLabels(s string, ms, cov ranges) (out ranges) {
	if len(ms) == 0 || len(s) > maxCallText {
		return nil
	}
	var block []machineLabel
	flush := func() {
		named := 0
		for _, l := range block {
			if len(l.words) > 0 {
				named++
			}
		}
		// a list where most labels are names is a list of names: the ones that are also a
		// dictionary word ("COBRANCA" between "VENDASX" and "FATURX2") are names too
		list := len(block) >= minList && named*2 > len(block)
		for _, l := range block {
			if l.weak && !list {
				continue
			}
			ws := l.words
			if list && len(ws) == 0 && len(l.common) == 1 {
				ws = l.common
			}
			for _, w := range ws {
				if !cov.covers(w[0], w[1]) {
					out = append(out, w)
				}
			}
		}
		block = block[:0]
	}
	last := -1 // end of the line of the previous machine
	for _, m := range coverageOf(ms) {
		if m[0] < last {
			continue // the record is of its first machine
		}
		ini := lineStartJ(s, m[0])
		if last >= 0 && strings.TrimSpace(s[last:ini]) != "" {
			flush() // another line in between: another list
		}
		last = lineEndIn(s, m[1])
		if l, ok := labelBefore(s, ini, m[0]); ok {
			block = append(block, l)
		} else if l, ok := labelAfter(s, m[1], last); ok && strings.Trim(s[ini:m[0]], " \t|-*•`\"'0123456789.)") == "" {
			block = append(block, l)
		}
	}
	flush()
	return out
}

// labelBefore: the cell that ends right before the machine at s[a], in the line that starts at
// s[ini].
func labelBefore(s string, ini, a int) (machineLabel, bool) {
	l := s[ini:a]
	// the address may be inside a URL or a DSN: the cell ends where the value starts
	if k := strings.LastIndexAny(l, " \t|=\"'`("); k >= 0 && strings.Contains(l[k+1:], "://") {
		l = l[:k+1]
	}
	open := strings.TrimRight(l, " \t\"'`*[(<")
	sp := l[len(open):]
	weak := false
	switch {
	case open == "":
		return machineLabel{}, false
	case strings.HasSuffix(open, ":"), strings.HasSuffix(open, "|"):
		open = open[:len(open)-1]
	case strings.HasSuffix(open, "=>"), strings.HasSuffix(open, "->"):
		open = open[:len(open)-2]
	case strings.HasSuffix(open, "→"), strings.HasSuffix(open, "–"), strings.HasSuffix(open, "—"):
		open = open[:len(open)-3]
	case strings.HasSuffix(open, "="):
		open, weak = open[:len(open)-1], true
	case strings.HasSuffix(open, " -"):
		open = open[:len(open)-2]
	case strings.Contains(sp, "\t"), strings.Contains(sp, "  "), strings.Contains(sp, "("):
	default:
		// "VENDASX 10.1.2.3 1433": the first word of the line, one line after the other (a script's
		// list); on its own it may be a sentence
		if strings.ContainsAny(strings.TrimLeft(open, " \t"), " \t") {
			return machineLabel{}, false
		}
		weak = true
	}
	open = strings.TrimRight(open, " \t\"'`*")
	// an explanation between the name and the address: "VENDASX (Banco/TCP): "
	if strings.HasSuffix(open, ")") {
		if k := strings.LastIndexByte(open, '('); k > 0 {
			open = strings.TrimRight(open[:k], " \t\"'`*")
		}
	}
	// the cell starts after the previous separator
	b := 0
	for _, sep := range []string{"|", "\t", "  ", ",", ";", "{", ": ", " - "} {
		if k := strings.LastIndex(open, sep); k >= 0 && k+len(sep) > b {
			b = k + len(sep)
		}
	}
	return labelWords(s, ini+b, ini+len(open), weak)
}

// labelAfter: the cell right after the machine that ends at s[b], when the machine comes first.
func labelAfter(s string, b, end int) (machineLabel, bool) {
	l := s[b:end]
	k := 0
	for k < len(l) && (isDig(l[k]) || strings.IndexByte("/:\"'`*]", l[k]) >= 0) {
		k++ // mask or port, closing quotes
	}
	t := strings.TrimLeft(l[k:], " \t")
	gap := len(l[k:]) - len(t)
	n := len(t)
	t = strings.TrimLeft(t, "|(-=>→–—:[,;")
	if n == len(t) && gap < 2 && !strings.Contains(l[k:k+gap], "\t") {
		return machineLabel{}, false
	}
	t = strings.TrimLeft(t, " \t\"'`*")
	a := end - len(t)
	if e := strings.IndexAny(t, "|\t,;:()[]{}="); e >= 0 {
		t = t[:e]
	}
	if e := strings.Index(t, "  "); e >= 0 {
		t = t[:e]
	}
	return labelWords(s, a, a+len(strings.TrimRight(t, " \"'`*")), true)
}

// labelWords: the words of the cell s[a:b], told apart by the vocabulary. ok=false: the cell is not
// a label (empty, a sentence, the name of a field).
func labelWords(s string, a, b int, weak bool) (machineLabel, bool) {
	r := machineLabel{weak: weak}
	if b <= a || b-a > 80 || strings.ContainsAny(s[a:b], "={}<>$") {
		return r, false // empty, a sentence, or a piece of code ("Server=tcp:10.1.2.3")
	}
	n := 0
	for i := a; i < b; {
		for i < b && !isAlnum(s[i]) && s[i] < 0x80 && s[i] != '_' {
			i++
		}
		j := i
		for j < b && s[j] != ' ' && s[j] != '\t' && s[j] != '/' {
			j++
		}
		e := i + len(strings.TrimRight(s[i:j], ".,;:!?\"'`*)]}#"))
		if e > i {
			if n++; n > 5 {
				return r, false // a sentence
			}
			switch v := s[i:e]; {
			case labelVocabulary(v):
			case dictionaryWord(v):
				r.common = append(r.common, [2]int{i, e})
			default:
				r.words = append(r.words, [2]int{i, e})
			}
		}
		i = max(j, i+1)
	}
	return r, len(r.words)+len(r.common) > 0
}

// labelVocabulary: v says what the address is (its kind, its role, the environment, the software),
// not whose: "host", "DB_HOST", "srv01", "Produção", "PostgreSQL". Piece by piece, so that a name with
// one piece of its own ("srv-vendasx") is still a name; a key that ends in a type word
// ("vendas_db_host") is a field.
func labelVocabulary(v string) bool {
	if strings.IndexFunc(v, unicode.IsLetter) < 0 || len(v) < 3 || !decidableWord(v) || publicName(v) || logLevels[strings.ToLower(v)] {
		return true
	}
	if ent, _ := entKey(v); ent != "" {
		return true
	}
	ps := valuePieces(v)
	if strings.IndexFunc(v, func(r rune) bool { return r >= 0x80 }) >= 0 {
		ps = labelTokens(v) // "Homologação": without the accents
	}
	own := false
	for i, p := range ps {
		known := isDigit(p[0]) || len(p) < 3 || roleVocab[p] || typeVocab[p] || keyAttribute[p] || pluralType[p] || typeWord(p) || publicDev(p) || publicRef[p]
		if known && i == len(ps)-1 && (keyAttribute[p] || typeWord(p) || p == "ip" || p == "addr") && len(ps) > 1 && strings.IndexByte(v, '-') < 0 {
			return true
		}
		own = own || !known
	}
	return !own
}
