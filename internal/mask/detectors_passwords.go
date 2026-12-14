package mask

import (
	"regexp"
	"strings"
	"unicode"
)

// Detector of common passwords (the ones gitleaks does not catch).

// "Human" passwords: gitleaks rules catch tokens with their own format and high-entropy values, but
// let through the common database password ("Ficticia@2024"), the word "senha" in Portuguese, the
// password inside a URL and that of "mysql -pXXX". These patterns cover that. The last group of
// each one is the password.
//
// Criterion: when in doubt, mask. A Kubernetes secret name ("secretRef: db-credentials") or a path
// also go out masked; that breaks nothing (the return path undoes it) and is better than letting a
// password through. Only what is clearly code or a marker stays out.
var (
	// key = value   (senha: X, DB_PASSWORD=X, "password": "X", pwd => X), also in markdown, as the
	// model and people write it in chat: **Senha**: X, **Password:** X
	rePasswordAttr = regexp.MustCompile("(?i)(?:senha|passw(?:or)?d|pwd|secret|segredo)([\\w.\\-]*)[\"'*]*\\s*(?:=>|:=|=|:)\\s*\\**\\s*[\"'`]?([^\\s\"'`,;]{4,})")
	// a markdown table row whose key cell names the password: | Senha do banco | X |
	rePasswordRow = regexp.MustCompile("(?im)^[ \\t]*\\|[^|\\n]*\\b(?:senha|passw(?:or)?d|pwd|secret|segredo)\\b[^|\\n]*\\|[ \\t]*\\**[\"'`]?([^\\s\"'`|]{4,})")
	// sentence (a senha do sistema é X, the password is X)
	rePasswordSentence = regexp.MustCompile("(?i)\\b(?:senha|password)\\b(?:[ \\t]+[\\p{L}_\\-]+){0,4}?[ \\t]+(?:é|eh|is|era|será)[ \\t]+[\"'`]?([^\\s\"'`,;]{6,})")
	// the value right after the word, in a sentence (a senha Xy9#k2, the password, Xy9#k2): only a
	// value with a digit or a symbol (looksLikePassword), "the password field" stays
	rePasswordNext = regexp.MustCompile("(?i)\\b(?:senha|password|passwd)\\b,?[ \\t]+[\"'`]?([^\\s\"'`,;]{6,})")
	// the same for an API or access key (your API key, 9f2c...): a long token with letters and digits
	reKeyNext = regexp.MustCompile("(?i)\\b(?:api|access|secret)[ _-]?key\\b,?:?[ \\t]+[\"'`]?([A-Za-z0-9][A-Za-z0-9_\\-+/=.]{15,})")
	// word and value between backticks or quotes, without ":" or "=" (senha `X`, password "X")
	reQuotedPassword = regexp.MustCompile("(?i)\\b(?:senha|password|passwd|pwd)\\b(?:[ \\t]+[\\p{L}_\\-]+){0,3}?[ \\t]+[`\"']([^\\s`\"']{4,})[`\"']")
	// user:password@ in a URL
	rePasswordURL = regexp.MustCompile("[a-zA-Z][a-zA-Z0-9+.\\-]*://[^\\s:/@]+:([^\\s@/]{3,})@")
	// command line
	rePasswordCLI = regexp.MustCompile("(?:\\b(?:mysql|mysqldump|mysqladmin|mariadb)\\b[^\\n|;&]*?\\s-p|\\bsshpass\\s+-p\\s*|--password[= ]+|\\bcurl\\b[^\\n|;&]*?\\s(?:-u|--user)\\s+[^\\s:]+:)[\"']?([^\\s\"'`]{4,})")
)

var reFileSuffix = regexp.MustCompile(`\.\w{1,5}$`)

// reCountKey: a key that holds a quantity about the password, not the password.
var reCountKey = regexp.MustCompile(`(?i)len|size|min|max|count|attempt|tentativa|retr|expir|day|dia|age|idade|histor|digit|` +
	`round|cost|iteration|iteracao|strength|forca|complex|polic|politica|timeout|ttl|version|versao|port|linha|line`)

// numericPassword: 4 to 12 digits and nothing else (a shorter number is a line, a port, a count).
func numericPassword(v string) bool {
	if len(v) < 4 || len(v) > 12 {
		return false
	}
	for i := 0; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return false
		}
	}
	return true
}

// passwordKey: the whole key around the password word (from the start of the identifier up to end).
func passwordKey(s string, ini, end int) string {
	for ini > 0 && (isWordByte(s[ini-1]) || s[ini-1] == '.' || s[ini-1] == '-') {
		ini--
	}
	return s[ini:end]
}

func isWordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

var notPassword = map[string]bool{"null": true, "none": true, "nil": true, "true": true, "false": true, "undefined": true,
	"string": true, "str": true, "varchar": true, "text": true, "required": true, "optional": true}

// looksLikePassword tells a literal value from a piece of code (variable, call, type). weak=true
// accepts any literal (positions where only a password fits, as in a URL).

func looksLikePassword(v string, weak bool) bool {
	if notPassword[strings.ToLower(v)] || strings.ContainsAny(v[:1], "$<{%*|=") || strings.ContainsAny(v, "()[]") {
		return false
	}
	if strings.HasPrefix(v, "SECRET-") || strings.HasPrefix(v, "SEGREDO-") || strings.Trim(v, "*x.#-") == "" {
		return false // already masked, or "*****"
	}
	if weak {
		return true
	}
	if d := digitsOnly(v); len(d) < 6 && len(strings.Trim(v, "0123456789-")) == 0 {
		return false // short number: file line, port, code
	}
	// at least one digit or symbol: "self.password", "args.senha" and "obrigatória" do not count
	for _, r := range v {
		if unicode.IsDigit(r) || (r < 128 && !unicode.IsLetter(r) && r != '_' && r != '.') {
			return true
		}
	}
	return false
}

func (m *Masker) findPasswords(s, lower string, add func(ini, end int, typ string)) {
	look := func(re *regexp.Regexp, weak bool) {
		for _, ix := range re.FindAllStringSubmatchIndex(s, -1) {
			ini, end := ix[len(ix)-2], ix[len(ix)-1]
			if re == rePasswordAttr && reFileSuffix.MatchString(s[ix[2]:ix[3]]) {
				continue // file name: "PasswordEncoder.java:123", "secrets.yaml: ..."
			}
			// a password of digits only ("SENHA_BANCO=4821", "pwd: 482913"), unless the key says it
			// is a quantity of the password ("password_min_length: 8", "senha_tentativas: 3")
			if re == rePasswordAttr && numericPassword(s[ini:ix[len(ix)-1]]) && !reCountKey.MatchString(passwordKey(s, ix[0], ix[3])) {
				add(ini, ix[len(ix)-1], "secret")
				continue
			}
			// sentence punctuation, not the password's. In a URL, no: the password goes up to the
			// "@" (Senha!@host)
			for re != rePasswordURL && end > ini && strings.ContainsRune(".,;:!?)]}", rune(s[end-1])) {
				end--
			}
			if re == reKeyNext && !hasLetterAndDigit(s[ini:end]) {
				continue
			}
			if end-ini >= 3 && looksLikePassword(s[ini:end], weak) {
				add(ini, end, "secret")
			}
		}
	}
	if strings.Contains(lower, "senha") || strings.Contains(lower, "passw") || strings.Contains(lower, "pwd") ||
		strings.Contains(lower, "secret") || strings.Contains(lower, "segredo") {
		look(rePasswordAttr, false)
		look(rePasswordSentence, false)
		look(reQuotedPassword, false)
		look(rePasswordNext, false)
		look(rePasswordRow, false)
		look(rePasswordCLI, false)
	} else if strings.Contains(s, " -p") || strings.Contains(s, " -u ") || strings.Contains(s, "--user ") {
		look(rePasswordCLI, false)
	}
	if strings.Contains(s, "://") {
		look(rePasswordURL, true)
	}
	if strings.Contains(lower, "key") {
		look(reKeyNext, false)
	}
}

func hasLetterAndDigit(v string) bool {
	return strings.IndexFunc(v, unicode.IsLetter) >= 0 && strings.IndexFunc(v, unicode.IsDigit) >= 0
}
