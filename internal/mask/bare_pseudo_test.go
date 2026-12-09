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
	// one the table does not have (another conversation) is noted, also without the suffix
	other := NewTable(nil)
	other.noteLeftovers("o domínio @" + bareDom + " e o host " + bareHost)
	if nd := other.NotUndone(); len(nd) != 2 {
		t.Errorf("left over without the suffix not noted: %v", nd)
	}
}
