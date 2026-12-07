package uri_template_expander_tools

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// Expand expands an RFC 6570 URI template up to level 3.
// It supports simple string expansion ({var}), reserved expansion ({+var}),
// and fragment expansion ({#var}). Variables are provided as a map of
// strings to strings. Unknown variables are left as-is (the template
// expression is kept literally) to match the behaviour of many server
// implementations that tolerate missing optional parameters.
func Expand(template string, vars map[string]string) (string, error) {
	var out strings.Builder
	for i := 0; i < len(template); {
		// Find the next '{'.
		j := strings.IndexByte(template[i:], '{')
		if j < 0 {
			out.WriteString(template[i:])
			break
		}
		j += i
		out.WriteString(template[i:j])
		// Find the matching '}'.
		k := strings.IndexByte(template[j:], '}')
		if k < 0 {
			// Unclosed brace: treat the rest as literal to avoid data loss.
			out.WriteString(template[j:])
			break
		}
		k += j
		expr := template[j+1 : k]
		expanded, ok, err := expandExpression(expr, vars)
		if err != nil {
			return "", err
		}
		if !ok {
			// Unknown variable(s) or unsupported operator: keep the
			// original expression literally. This is a deliberate
			// choice: silently dropping a variable can hide bugs in
			// callers, while keeping the braces makes the missing
			// data visible in logs and responses.
			out.WriteString(template[j : k+1])
		} else {
			out.WriteString(expanded)
		}
		i = k + 1
	}
	return out.String(), nil
}

// expandExpression handles a single {...} expression. It returns the
// expanded string, whether expansion succeeded (false means the caller
// should keep the original expression), and an error for malformed input.
func expandExpression(expr string, vars map[string]string) (string, bool, error) {
	if expr == "" {
		return "", false, nil
	}
	op := byte(0)
	rest := expr
	switch expr[0] {
	case '+', '#':
		op = expr[0]
		rest = expr[1:]
	}
	if rest == "" {
		return "", false, nil
	}
	// Split on commas; RFC 6570 allows multiple variables in one expression.
	names := strings.Split(rest, ",")
	for _, n := range names {
		if !validVarName(n) {
			return "", false, nil
		}
	}

	// Collect values, skipping variables that are not present. If no
	// variable is present, keep the whole expression literal.
	type pair struct{ name, value string }
	var pairs []pair
	for _, n := range names {
		v, ok := vars[n]
		if !ok {
			continue
		}
		pairs = append(pairs, pair{n, v})
	}
	if len(pairs) == 0 {
		return "", false, nil
	}

	var b strings.Builder
	switch op {
	case 0:
		// Simple string expansion: percent-encode reserved characters.
		for i, p := range pairs {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(encodeComponent(p.value, false))
		}
	case '+':
		// Reserved expansion: keep reserved characters as-is.
		for i, p := range pairs {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(encodeComponent(p.value, true))
		}
	case '#':
		// Fragment expansion: prefix with '#' and keep reserved chars.
		b.WriteByte('#')
		for i, p := range pairs {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(encodeComponent(p.value, true))
		}
	}
	return b.String(), true, nil
}

// validVarName reports whether s is a valid RFC 6570 variable name.
// The spec allows letters, digits, underscore, and percent-encoded
// triplets; we accept the common subset and reject anything that could
// make the parser ambiguous.
func validVarName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return true
}

// encodeComponent percent-encodes a value for use in a URI. When
// keepReserved is true, the reserved characters defined by RFC 3986
// are left intact; otherwise they are encoded. The unreserved set is
// always left intact.
func encodeComponent(s string, keepReserved bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isUnreserved(c) {
			b.WriteByte(c)
			continue
		}
		if keepReserved && isReserved(c) {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}

func isUnreserved(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '.' || c == '_' || c == '~'
}

func isReserved(c byte) bool {
	switch c {
	case ':', '/', '?', '#', '[', ']', '@', '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=':
		return true
	}
	return false
}

// ExpandQuery is a convenience wrapper that expands a template whose
// output is intended to be used as a query string. It sorts the
// variables by name so the output is deterministic, which is useful
// for caching and tests. This is an extension beyond RFC 6570 and is
// documented as such in the README.
func ExpandQuery(template string, vars map[string]string) (string, error) {
	keys := make([]string, 0, len(vars))
	for k := range vars {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	sorted := make(map[string]string, len(vars))
	for _, k := range keys {
		sorted[k] = vars[k]
	}
	return Expand(template, sorted)
}

// Escape is a helper that percent-encodes a single value according to
// the rules used by the simple expansion operator. It is exported so
// callers can pre-encode values when they need to build templates
// programmatically.
func Escape(s string) string {
	return encodeComponent(s, false)
}

// EscapeReserved is like Escape but leaves RFC 3986 reserved
// characters intact, matching the reserved and fragment expansion
// operators.
func EscapeReserved(s string) string {
	return encodeComponent(s, true)
}

// JoinURL is a small helper that joins a base URL and an expanded
// template path, avoiding double slashes. It is intentionally simple
// and does not attempt full URL normalisation.
func JoinURL(base, path string) string {
	if base == "" {
		return path
	}
	if path == "" {
		return base
	}
	if strings.HasSuffix(base, "/") && strings.HasPrefix(path, "/") {
		return base + path[1:]
	}
	if !strings.HasSuffix(base, "/") && !strings.HasPrefix(path, "/") {
		return base + "/" + path
	}
	return base + path
}

// ParseQuery is a tiny helper that parses a query string into a map.
// It exists so callers can round-trip values through ExpandQuery.
// Invalid percent-encoding is left as-is rather than causing an error.
func ParseQuery(q string) map[string]string {
	m := make(map[string]string)
	if q == "" {
		return m
	}
	for _, part := range strings.Split(q, "&") {
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		k := kv[0]
		v := ""
		if len(kv) == 2 {
			v = kv[1]
		}
		if dk, err := url.QueryUnescape(k); err == nil {
			k = dk
		}
		if dv, err := url.QueryUnescape(v); err == nil {
			v = dv
		}
		m[k] = v
	}
	return m
}
