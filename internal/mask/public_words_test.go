package mask

import (
	"strings"
	"testing"
)

// Public words that were masked as resources, found by measuring public code and configuration
// (agent sessions on public repositories, infrastructure files): each one stays, and the internal
// name next to it, when there is one, is still masked. Made-up names.
func TestPublicWordsStay(t *testing.T) {
	cases := []struct{ text, stays, masked string }{
		// a piece of a masked name that is public software on its own does not spread
		{"[File: /srv/python-fastjsonschema/x.py]\n.. code-block:: python\n", ".. code-block:: python", ""},
		{"  File \"/app/tests.py\", line 38, in test_werkzeug_handles_it\n    import werkzeug\nModuleNotFoundError: No module named 'werkzeug'\n",
			"No module named 'werkzeug'", ""},
		// a class by its package is code, not a server; a log level is not a name
		{"spring.jpa.database-platform=org.hibernate.dialect.H2Dialect\nspring.datasource.url=jdbc:postgresql://srv-db01.empresa-ficticia.intra:5432/vendas\n",
			"org.hibernate.dialect.H2Dialect", "srv-db01"},
		{"logging.level.org.springframework.web=INFO\n", "=INFO", ""},
		// a qualified table with a capitalized name has the same shape, and is still a table
		{"source_table: dw.vendas.Clientes\n", "source_table: ", "Clientes"},
		// SQL keywords, types and storage engines (MySQL keywords, PostgreSQL types)
		{"CREATE TABLE t_pedidos_x9 (\n  id INT,\n  criado TIMESTAMPTZ,\n  FOREIGN KEY (cliente_id) REFERENCES t_clientes_x9(id)\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n",
			"REFERENCES", "t_pedidos_x9"},
		{"CREATE TABLE t_pedidos_x9 (id INT) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;\n", "ENGINE=InnoDB DEFAULT CHARSET=utf8mb4", "t_pedidos_x9"},
		// the default files of ~/.ssh are files, not folders
		{"Host bastion\n  IdentityFile ~/.ssh/id_ed25519\n", "~/.ssh/id_ed25519", ""},
		// a type by name in a subscript and the parameters of a definition are not arguments
		{"x = load_schema(Type['BaseModel'], 'vendas_diarias_x9')\n", "Type['BaseModel']", "vendas_diarias_x9"},
		{"def load_schema(model: Type['BaseModel'], name: str = 'padrao'):\n    pass\n", "Type['BaseModel']", ""},
	}
	for _, c := range cases {
		out, _ := newTest(t).Mask(c.text)
		if !strings.Contains(out, c.stays) {
			t.Errorf("public word masked: %q -> %q", c.text, out)
		}
		if c.masked != "" && strings.Contains(out, c.masked) {
			t.Errorf("internal name went through: %q -> %q", c.text, out)
		}
	}
}
