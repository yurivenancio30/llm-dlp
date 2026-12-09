package mask

import (
	"regexp"
	"strings"
	"testing"
)

// Each spelling of an e-mail comes back as it was, also when two spellings of the same address are
// in the same request (the catalog in lowercase and the registry with uppercase): with one pseudonym
// for both, the return gave every spelling the first one seen, and a case-sensitive filter found
// nothing. Made-up addresses.
func TestEmailSpellingRoundTrip(t *testing.T) {
	const low, mixed, upper = "fulano.tal@empresa-x9.com.br", "Fulano.Tal@Empresa-X9.com.br", "FULANO.TAL@EMPRESA-X9.COM.BR"
	pseudoOf := func(m *Masker, s string) string {
		_, es := m.Mask(s)
		for _, e := range es {
			if e.Type == "email" {
				return e.Pseudo
			}
		}
		t.Fatalf("no e-mail masked in %q", s)
		return ""
	}
	// the lowercase spelling keeps the usual pseudonym
	if p := pseudoOf(newTest(t), "dono: "+low); !regexp.MustCompile(`^p\.[a-z2-7]{8}@d[a-z2-7]{4}\.invalid$`).MatchString(p) {
		t.Errorf("lowercase spelling: pseudonym %q changed shape", p)
	}
	for _, order := range [][]string{{low, mixed, upper}, {mixed, low, upper}, {upper, mixed, low}} {
		m := newTest(t)
		var es []Entry
		ps := map[string]string{}
		for _, v := range order {
			_, e := m.Mask("dono: " + v)
			es = append(es, e...)
			ps[v] = pseudoOf(m, "dono: "+v)
		}
		if ps[low] == ps[mixed] || ps[mixed] == ps[upper] || ps[low] == ps[upper] {
			t.Errorf("order %v: two spellings share a pseudonym: %v", order, ps)
		}
		if !strings.EqualFold(ps[low], ps[mixed]) || !strings.EqualFold(ps[low], ps[upper]) {
			t.Errorf("order %v: the spellings no longer look like the same person: %v", order, ps)
		}
		tab := NewTable(es)
		for _, v := range order {
			if got := tab.Unmask("WHERE EMAIL = '"+ps[v]+"'", false); got != "WHERE EMAIL = '"+v+"'" {
				t.Errorf("order %v: %q came back as %q", order, v, got)
			}
		}
	}
	// the model writes the pseudonym in lowercase and the lowercase spelling never appeared
	m := newTest(t)
	_, es := m.Mask("dono: " + mixed)
	p := pseudoOf(m, "dono: "+mixed)
	if got := NewTable(es).Unmask(strings.ToLower(p), false); got != mixed {
		t.Errorf("pseudonym in lowercase came back as %q, expected %q", got, mixed)
	}
}
