# uritemplate

Zero-dependency Go 1.24 command-line URI Template expander implementing
RFC 6570 Level 1 (`{var}`), Level 2 (`{+var}`, `{#var}`), literal text with
`%HH` preservation, and strict syntax validation.

## Build

Requires Go 1.24+ (zero external dependencies):

```sh
go build -o uritemplate ./cmd/uritemplate
```

Run the test suite:

```sh
go test -v -count=1 ./...
```

## Usage

Print the CLI version:

```sh
./uritemplate --version
```

Expand a URI template with optional `key=value` variable bindings:

```sh
./uritemplate <template> [key=value ...]
```

Behavior:
- On success, prints the expanded URI followed by a single newline (`\n`) to
  `stdout` and exits with status `0`.
- On invalid template syntax, unsupported Level 3/4 operators, or malformed
  `key=value` arguments, prints nothing to `stdout`, writes a diagnostic to
  `stderr`, and exits with status `1`.

Examples:

```sh
# Level 1 simple expansion (percent-encodes reserved characters and UTF-8)
./uritemplate "https://api.example.com/users/{user}/items/{item}" "user=alice smith" "item=café"
# -> https://api.example.com/users/alice%20smith/items/caf%C3%A9

# Level 2 reserved ({+var}) and fragment ({#var}) expansion
./uritemplate "https://example.com{+path}{#frag}" "path=/docs/v1/intro" "frag=getting started"
# -> https://example.com/docs/v1/intro#getting%20started

# Strict syntax refusal (exits 1, empty stdout)
./uritemplate "https://example.com/{unclosed"
```
