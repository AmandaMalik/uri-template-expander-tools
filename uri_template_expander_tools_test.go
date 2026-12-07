package uri_template_expander_tools

import (
	"testing"
)

func TestExpandSimple(t *testing.T) {
	got, err := Expand("http://example.org/{var}", map[string]string{"var": "value"})
	if err != nil {
		t.Fatal(err)
	}
	want := "http://example.org/value"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandReserved(t *testing.T) {
	got, err := Expand("http://example.org/{+path}", map[string]string{"path": "/foo/bar"})
	if err != nil {
		t.Fatal(err)
	}
	want := "http://example.org//foo/bar"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandFragment(t *testing.T) {
	got, err := Expand("http://example.org/{#frag}", map[string]string{"frag": "section"})
	if err != nil {
		t.Fatal(err)
	}
	want := "http://example.org/#section"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandMissingVarKeepsExpression(t *testing.T) {
	got, err := Expand("http://example.org/{var}", map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	want := "http://example.org/{var}"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandMultipleVars(t *testing.T) {
	got, err := Expand("{x,y}", map[string]string{"x": "1", "y": "2"})
	if err != nil {
		t.Fatal(err)
	}
	want := "1,2"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandMultipleVarsPartial(t *testing.T) {
	got, err := Expand("{x,y}", map[string]string{"y": "2"})
	if err != nil {
		t.Fatal(err)
	}
	want := "2"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandEncodesReservedInSimple(t *testing.T) {
	got, err := Expand("{var}", map[string]string{"var": "a/b?c"})
	if err != nil {
		t.Fatal(err)
	}
	want := "a%2Fb%3Fc"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandKeepsReservedInReserved(t *testing.T) {
	got, err := Expand("{+var}", map[string]string{"var": "a/b?c"})
	if err != nil {
		t.Fatal(err)
	}
	want := "a/b?c"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandUnclosedBraceIsLiteral(t *testing.T) {
	got, err := Expand("http://example.org/{var", map[string]string{"var": "value"})
	if err != nil {
		t.Fatal(err)
	}
	want := "http://example.org/{var"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandInvalidVarNameKeepsExpression(t *testing.T) {
	got, err := Expand("{var-name}", map[string]string{"var-name": "value"})
	if err != nil {
		t.Fatal(err)
	}
	want := "{var-name}"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandQuerySortsVariables(t *testing.T) {
	got, err := ExpandQuery("{b,a}", map[string]string{"a": "1", "b": "2"})
	if err != nil {
		t.Fatal(err)
	}
	// ExpandQuery only sorts the map keys before calling Expand; the
	// template order is still respected, so the output is "2,1".
	want := "2,1"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEscape(t *testing.T) {
	got := Escape("a b/c")
	want := "a%20b%2Fc"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEscapeReserved(t *testing.T) {
	got := EscapeReserved("a b/c")
	want := "a%20b/c"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestJoinURL(t *testing.T) {
	cases := []struct {
		base, path, want string
	}{
		{"http://example.org", "/foo", "http://example.org/foo"},
		{"http://example.org/", "/foo", "http://example.org/foo"},
		{"http://example.org", "foo", "http://example.org/foo"},
		{"http://example.org/", "foo", "http://example.org/foo"},
		{"", "/foo", "/foo"},
		{"http://example.org", "", "http://example.org"},
	}
	for _, c := range cases {
		got := JoinURL(c.base, c.path)
		if got != c.want {
			t.Errorf("JoinURL(%q, %q) = %q, want %q", c.base, c.path, got, c.want)
		}
	}
}

func TestParseQuery(t *testing.T) {
	got := ParseQuery("a=1&b=hello%20world&c")
	want := map[string]string{"a": "1", "b": "hello world", "c": ""}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("key %q: got %q, want %q", k, got[k], v)
		}
	}
}
