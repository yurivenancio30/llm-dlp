package mask

import (
	"strings"
	"testing"
)

// The label of a machine is its name, in any layout. Made-up names.
func TestMachineLabel(t *testing.T) {
	for _, text := range []string{
		"- VENDASX: 10.20.30.41, SQL Server, porta 1433/TCP",
		"- **VENDASX**: 10.20.30.41",
		"- `VENDASX`: `10.20.30.41:1433`",
		"VENDASX (Banco/TCP): 10.20.30.41, PostgreSQL",
		"1. VENDASX -> 10.20.30.41",
		"VENDASX → 10.20.30.41",
		"VENDASX - 10.20.30.41",
		"VENDASX\t10.20.30.41\t1433",
		"VENDASX    10.20.30.41",
		"VENDASX (10.20.30.41)",
		"| VENDASX | 10.20.30.41 | SQL Server |",
		"| Sistema | IP |\n|---|---|\n| VENDASX | 10.20.30.41 |",
		"\"VENDASX\": \"10.20.30.41\"",
		"VENDASX: jdbc:postgresql://10.20.30.41:5432/x",
		"Servidor VENDASX: 10.20.30.41",
		"vendasx: 10.20.30.41",
		"srv-vendasx: 10.20.30.41",
		"VENDASX: db1.empresa-ficticia.intra, SQL Server",
		"VENDASX = 10.20.30.41\nCOBRANX = 10.20.30.42\nFATURX = 10.20.30.43",
		"while read n h p; do nc -z $h $p; done <<EOF\nVENDASX 10.20.30.41 1433\nCOBRANX 10.20.30.42 1433\nFATURX 10.20.30.43 5432\nEOF",
		"10.20.30.41 (VENDASX)\n10.20.30.42 (COBRANX)\n10.20.30.43 (FATURX)",
		"10.20.30.41;VENDASX;prod\n10.20.30.42;COBRANX;prod\n10.20.30.43;FATURX;dev",
	} {
		if out, _ := newTest(t).Mask(text); strings.Contains(strings.ToLower(out), "vendasx") {
			t.Errorf("name next to the address went through: %q -> %q", text, out)
		}
	}
	// a dictionary word is a name in a list of names
	list := "- VENDASX: 10.20.30.41\n- COBRANCA: 10.20.30.42\n- FATURX: 10.20.30.43\n- Gateway: 10.20.30.1\n"
	out, _ := newTest(t).Mask(list)
	if strings.Contains(out, "COBRANCA") || !strings.Contains(out, "Gateway") {
		t.Errorf("list of names: %q", out)
	}
	// a host that only the conversation memory knows (it was proven in another text) names its label too
	b := newTest(t).NewBatch()
	b.Mask("DB_HOST=quzwex01\nssh deploy@quzwex01 uptime\n", false, posA)
	out, _ = b.Mask("- VENDASX: quzwex01, SQL Server, porta 1433/TCP\n", false, posB)
	if strings.Contains(out, "quzwex01") || strings.Contains(out, "VENDASX") {
		t.Errorf("host known from another text: %q", out)
	}
	// what says what the address is stays
	for _, text := range []string{
		"Servidor: 10.20.30.41", "host: 10.20.30.41", "DB_HOST=10.20.30.41", "vendas_db_host: 10.20.30.41",
		"Produção: 10.20.30.41", "Homologação: 10.20.30.42", "PostgreSQL: 10.20.30.41", "redis: 10.20.30.41",
		"gateway: 10.20.30.1\ndns: 10.20.30.2\nbroadcast: 10.20.30.255", "eth0: 10.20.30.41",
		"o servidor 10.20.30.41 caiu", "INFO  10.20.30.41", "Address: 10.20.30.41", "clusterIP: 10.20.30.41",
		"podIP: 10.20.30.41", "nameserver 10.20.30.2", "| Servidor | 10.20.30.41 |", "2026-12-22 14:41:03: 10.20.30.41",
		"bind_address = 10.20.30.41", "endpoint: http://10.20.30.41:8080/health", "Reply from 10.20.30.41: bytes=32",
		"kafka:\n  bootstrap: 10.20.30.41:9092", "server 10.20.30.1 iburst\nserver 10.20.30.2 iburst\npeer 10.20.30.3", "Ping 10.20.30.41", "server_ip = \"10.20.30.41\"", "loadBalancerIP: 10.20.30.41",
		"GigabitEthernet0/1   10.20.30.41   up", "IPv4 Address......: 10.20.30.41", "ssh_host: 10.20.30.41",
	} {
		out, es := newTest(t).Mask(text)
		for _, e := range es {
			if !isMachine(e.Type) || !strings.Contains(e.Real, "10.20.30") {
				t.Errorf("label of a field masked: %q -> %q", text, out)
			}
		}
	}
}

func TestAWSAccountGlued(t *testing.T) {
	for _, text := range []string{
		"export AWS_PROFILE=Xq_Leitor_dev-123456789012", "aws sts get-caller-identity --profile Leitor-123456789012",
		"[profile Leitor-123456789012]", "s3://logs-123456789012-us-east-1 no aws", "aws s3 ls s3://123456789012_logs",
		"\"AWS_PROFILE\": \"Leitor-123456789012\"",
	} {
		if out, _ := newTest(t).Mask(text); strings.Contains(out, "123456789012") {
			t.Errorf("account went through: %q -> %q", text, out)
		}
	}
	if out, _ := newTest(t).Mask("export AWS_PROFILE=Xq_Leitor_dev-123456789012"); strings.Contains(out, "Xq_Leitor") {
		t.Errorf("role glued to the account went through: %q", out)
	}
	for _, text := range []string{"pedido 123456789012 enviado", "aws logs 1734890000123 0.123456789012", "aws id 111122223333", "aws s3 cp a123456789012b ."} {
		if out, _ := newTest(t).Mask(text); out != text {
			t.Errorf("a number that is not an account: %q -> %q", text, out)
		}
	}
}

func TestAWSIDByFormat(t *testing.T) {
	for _, id := range []string{"fs-0a1b2c3d4e5f60718", "fsap-0a1b2c3d4e5f60718", "sgr-0a1b2c3d4e5f60718", "newsvc-0a1b2c3d4e5f60718", "vpc-0a1b2c3d"} {
		if out, _ := newTest(t).Mask("id " + id + " ok"); strings.Contains(out, id) {
			t.Errorf("AWS id went through: %q", out)
		}
	}
	for _, id := range []string{"ami-0a1b2c3d4e5f60718", "pl-0a1b2c3d4e5f60718", "commit-0a1b2c3d", "x-0a1b2c3d4e5f6071"} {
		if out, _ := newTest(t).Mask("id " + id + " ok"); !strings.Contains(out, id) {
			t.Errorf("not an account's AWS id: %q", out)
		}
	}
}

func TestMailboxName(t *testing.T) {
	for _, name := range []string{"Joana_Tavares Ribeiro", "Joana Tavares", "\"Tavares, Joana\"", "Joana Tavares (TI)", "JOANA D'AVILA TAVARES", "Joana M. Tavares", "\"Joana Tavares | Dados\""} {
		in := "De: " + name + " <jt91@acmex.com.br>"
		out, es := newTest(t).Mask(in)
		if strings.Contains(strings.ToLower(out), "joana") || strings.Contains(strings.ToLower(out), "tavares") {
			t.Errorf("name before the address went through: %q -> %q", in, out)
		}
		if back := NewTable(es).Unmask(out, false); back != in {
			t.Errorf("came back as %q", back)
		}
	}
	in := "Para: Joana Tavares <a1@acmex.com.br>, Marcos Teixeira <b2@acmex.com.br>; Rui Prado <c3@acmex.com.br>"
	if out, _ := newTest(t).Mask(in); strings.Contains(out, "Marcos") || strings.Contains(out, "Prado") || !strings.HasPrefix(out, "Para: ") {
		t.Errorf("list of recipients: %q", out)
	}
	for _, in := range []string{"From: Dependabot Bot <noreply@github.com>", "veja <a1@acmex.com.br>", "Suporte Tecnico <support@acmex.com.br>"} {
		out, es := newTest(t).Mask(in)
		for _, e := range es {
			if e.Type == "name" {
				t.Errorf("not a person: %q -> %q", in, out)
			}
		}
	}
}
