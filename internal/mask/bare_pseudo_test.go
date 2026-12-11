package mask

import (
	"strings"
	"testing"
)

// The model cites a pseudonym without its ".invalid" ("o domínio @dabcd", "falta o host
// habcdefgh"): it comes back as the real value, and one that does not is noted as left over.
// Made-up values.
func TestBarePseudonymComesBack(t *testing.T) {
	const email, host = "fulano.tal@empresa-x9.com.br", "srv-app01.empresa-x9.com.br"
	m := newTest(t)
	pe, ph := m.Pseudonym("email", email), m.Pseudonym("host", host)
	es := entryOf(entryOf(nil, pe, email, "email"), ph, host, "host")
	dom := pe[strings.LastIndexByte(pe, '@')+1:]
	bareDom, bareEmail, bareHost := strings.TrimSuffix(dom, ".invalid"), strings.TrimSuffix(pe, ".invalid"), strings.TrimSuffix(ph, ".invalid")
	tab := NewTable(es)
	for in, want := range map[string]string{
		"com o domínio @" + bareDom + ".":    "com o domínio @empresa-x9.com.br.",
		"o e-mail " + bareEmail + ", certo?": "o e-mail " + email + ", certo?",
		"no host " + bareHost + " roda":      "no host " + host + " roda",
		"o domínio @" + dom + " e " + pe:     "o domínio @empresa-x9.com.br e " + email,
		"inteiros: " + ph + " / " + dom:      "inteiros: " + host + " / empresa-x9.com.br",
		"palavra " + bareDom + " solta fica": "palavra " + bareDom + " solta fica", // too short without the "@"
	} {
		if got := tab.Unmask(in, false); got != want {
			t.Errorf("%q came back as %q, expected %q", in, got, want)
		}
	}
	// streamed in two chunks, cut anywhere: the short spelling never comes out before the rest of the
	// long one arrives ("@empresa-x9.com.br" + ".invalid")
	for _, s := range []string{"o domínio @" + dom + " e " + pe + " no host " + ph + ".", "sem sufixo: @" + bareDom + " e " + bareHost} {
		want := tab.Unmask(s, false)
		for i := 1; i < len(s); i++ {
			st := tab.NewStream(false)
			if got := st.Push(s[:i]) + st.Push(s[i:]) + st.Close(); got != want {
				t.Errorf("cut at %d: %q, expected %q", i, got, want)
			}
		}
	}
	// a user whose name is an e-mail, cited by the person alone ("p.SOWoBcGg usa a role")
	const user = "E0123456@EMPRESA-X9.COM.BR"
	pu := m.Pseudonym("email", user)
	who := pu[:strings.IndexByte(pu, '@')]
	ut := NewTable(entryOf(nil, pu, user, "email"))
	for in, want := range map[string]string{
		"só " + who + " usa a role":             "só " + user + " usa a role",
		"na tabela " + pu + ", no texto " + who: "na tabela " + user + ", no texto " + user,
	} {
		if got := ut.Unmask(in, false); got != want {
			t.Errorf("%q came back as %q, expected %q", in, got, want)
		}
		for i := 1; i < len(in); i++ {
			st := ut.NewStream(false)
			if got := st.Push(in[:i]) + st.Push(in[i:]) + st.Close(); got != want {
				t.Errorf("cut at %d: %q, expected %q", i, got, want)
			}
		}
	}
	// the same person with two e-mails (the people registry gives both the same id): which one is
	// not known, so the person alone stays
	two := NewTable([]Entry{{"p.abcdefgh@dbbbb.invalid", "x@empresa-a.com", "email"}, {"p.abcdefgh@dcccc.invalid", "x@empresa-b.com", "email"}})
	if got := two.Unmask("o p.abcdefgh", false); got != "o p.abcdefgh" {
		t.Errorf("a person with two e-mails came back as %q", got)
	}
	// one the table does not have (another conversation) is noted, also without the suffix
	other := NewTable(nil)
	other.noteLeftovers("o domínio @" + bareDom + " e o host " + bareHost + ", o usuário " + who)
	if nd := other.NotUndone(); len(nd) != 3 {
		t.Errorf("left over without the suffix not noted: %v", nd)
	}
}
