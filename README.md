# uri-template-expander-tools

Expands RFC 6570 URI templates up to level 3, supporting simple (`{var}`),
reserved (`{+var}`), and fragment (`{#var}`) expansions.

## Usage

```go
package main

import (
	"fmt"

	uri_template_expander_tools "github.com/yourname/uri-template-expander-tools"
)

func main() {
	tmpl := "https://api.example.org/users/{id}{#section}"
	vars := map[string]string{
		"id":      "42",
		"section": "profile",
	}
	out, err := uri_template_expander_tools.Expand(tmpl, vars)
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output: https://api.example.org/users/42#profile
}
```

## Why this library exists

Most URI template implementations either pull in a large dependency or
quietly drop variables that are missing from the input map. Dropping a
variable is convenient for optional query parameters, but it makes
debugging painful: a typo in a variable name produces a URL that looks
valid but points to the wrong resource. This library keeps the original
expression literal when a variable is absent, so the mistake is visible.
The trade-off is that callers who genuinely want optional parameters
must filter their map before calling `Expand`.

## API

- `Expand(template string, vars map[string]string) (string, error)` — main entry point.
- `ExpandQuery(template string, vars map[string]string) (string, error)` — sorts variable keys before expanding; useful when the same template is used to build cache keys.
- `Escape(s string) string` — percent-encodes a value using the simple-expansion rules.
- `EscapeReserved(s string) string` — percent-encodes a value but leaves RFC 3986 reserved characters intact.
- `JoinURL(base, path string) string` — joins a base URL and a path without creating double slashes.
- `ParseQuery(q string) map[string]string` — parses a query string into a map; invalid percent-encoding is left as-is.

## Edge cases

An unclosed brace (`{var`) is treated as literal text, and a variable name
that is not a simple identifier (for example `var-name`) causes the whole
expression to be kept literally. This is deliberate: the expander never
silently produces a partially expanded URL. If you need to pass a value
containing a hyphen, percent-encode it before putting it in the map.
