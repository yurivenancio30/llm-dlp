package mask

import (
	"strings"
	"unicode"
)

// mailboxName: the name of the owner of the mailbox whose address is s[a:b]. RFC 5322 (3.4) writes a
// mailbox as display-name "<" address ">", in e-mail headers, git and lists of recipients: what comes
// before the "<" is the owner's name by position, however it is spelled ("Ana_Lima Souza", "Souza,
// Ana (TI)", "ANA LIMA"). It is not a person's when the mailbox is of a role (support@) or of a public
// organization (noreply@github.com). A team ("Equipe de Dados <dados@...>") has the shape of a name
// and is masked too: in doubt, mask.
func mailboxName(s string, a, b int) (int, int, bool) {
	if a == 0 || s[a-1] != '<' || b >= len(s) || s[b] != '>' {
		return 0, 0, false
	}
	at := a + strings.LastIndexByte(s[a:b], '@')
	dom := strings.ToLower(s[at+1 : b])
	if roleMailboxes[strings.ToLower(s[a:at])] || publicMailDomain(dom) && !personalMail[dom] {
		return 0, 0, false
	}
	ini := lineStartJ(s, a)
	e := ini + len(strings.TrimRight(s[ini:a-1], " \t"))
	x := e
	if e > ini && s[e-1] == '"' { // quoted string: anything inside it, a comma too ("Souza, Ana")
		e--
		x = strings.LastIndexByte(s[ini:e], '"')
		if x < 0 {
			return 0, 0, false
		}
		x += ini + 1
	} else {
		for x > ini && strings.IndexByte(",;:<>\"\t|=", s[x-1]) < 0 {
			x--
		}
		for x < e && (s[x] == ' ' || s[x] == '-' || s[x] == '*') {
			x++
		}
	}
	if e <= x || e-x > 80 {
		return 0, 0, false
	}
	v := s[x:e]
	if reReadyPseudo.MatchString(v) || isPseudoLabel(v) {
		return 0, 0, false
	}
	// two or more words, the first with a capital letter
	ws := strings.FieldsFunc(v, func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' })
	if len(ws) < 2 || len(ws) > 8 || !unicode.IsUpper([]rune(ws[0])[0]) {
		return 0, 0, false
	}
	for _, w := range ws {
		if roleMailboxes[strings.ToLower(w)] {
			return 0, 0, false
		}
	}
	return x, e, true
}
