**keys** is a small helper for constructing structured string keys with optional segments. Written by [ygrebnov](https://github.com/ygrebnov).

---

[![GoDoc](https://pkg.go.dev/badge/github.com/ygrebnov/keys)](https://pkg.go.dev/github.com/ygrebnov/keys)
[![Build Status](https://github.com/ygrebnov/keys/actions/workflows/build.yml/badge.svg)](https://github.com/ygrebnov/keys/actions/workflows/build.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/ygrebnov/keys)](https://goreportcard.com/report/github.com/ygrebnov/keys)

## Usage
### New
Use `New` to construct a key from a base name plus optional segments. Segments appear before the base name, separated by the provided separator byte.

```go
// user.id
userKey := keys.New(
    "id",
    '.',
    keys.WithSegments("user"),
)

fmt.Println(userKey) // user.id
```

Empty segments are skipped by `WithSegments`, and if both segments and base are empty, the result is an empty string.

```go
fmt.Println(keys.New("", '.', keys.WithSegments("", ""))) // ""
fmt.Println(keys.New("field", '.', keys.WithSegments("", ""))) // field
```

### WithSegments
`WithSegments` accepts segments only; the separator is defined once in `New` or `Factory`.

```go
key := keys.New("field", '-', keys.WithSegments("one", "two"))
fmt.Println(key) // one-two-field
```

### Factory
`Factory` returns a constructor function bound to specific segments and a separator.

```go
userKey := keys.Factory('.', keys.WithSegments("user"))

idKey := userKey("id")
emailKey := userKey("email")

fmt.Println(idKey)    // user.id
fmt.Println(emailKey) // user.email
```

You can combine multiple options; each option appends segments in order:

```go
k := keys.New("field", '.', keys.WithSegments("one"), keys.WithSegments("two", "three"))
fmt.Println(k) // one.two.three.field
```

## Use Cases
### Structured error keys (errorc)
If you are building structured error keys (for example in `github.com/ygrebnov/errorc`), `keys` can help you keep a stable, hierarchical naming scheme.

```go
// errorc-style key: auth.user.not_found
errKey := keys.New("not_found", '.', keys.WithSegments("auth", "user"))
fmt.Println(errKey) // auth.user.not_found
```

You can also build a factory for a subsystem to keep keys consistent:

```go
authKey := keys.Factory('.', keys.WithSegments("auth"))

fmt.Println(authKey("invalid_token")) // auth.invalid_token
fmt.Println(authKey("not_found"))     // auth.not_found
```

### Logging fields
Use `keys` to standardize structured logging field names.

```go
// log field key: http.request.id
fieldKey := keys.New("id", '.', keys.WithSegments("http", "request"))
logger.WithField(string(fieldKey), requestID).Info("request received")
```

### Other applications
- Metrics and tracing attribute keys (e.g. `db.query.duration`)
- Configuration key namespaces (e.g. `service.timeout.read`)
- Feature flag paths (e.g. `feature.search.enabled`)

## FAQ
### Why does `WithSegments` not take a separator?
The separator is defined once in `New`/`Factory` to keep configuration minimal and consistent.

### Are empty segments allowed?
Yes. Empty segments are skipped, so `WithSegments("", "user")` behaves the same as `WithSegments("user")`.

### What happens if both segments and base are empty?
The resulting key is an empty string.

### Can I use a non-dot separator?
Yes. Any byte value can be used as the separator, such as `'-'` or `'_'`.

## Testing
Run unit tests:

```shell
go test ./...
```

Run fuzz tests explicitly (Go 1.18+):

```shell
go test -run=^$ -fuzz=Fuzz ./...
```

## Installation

Compatible with Go 1.22 or later:

```shell
go get github.com/ygrebnov/keys
```

## Versioning
This library is pre-1.0; minor version bumps (e.g. 0.2.0) may include breaking changes. Once it reaches 1.0, semantic versioning will apply more strictly.

## Contributing

Contributions are welcome!
Please open an [issue](https://github.com/ygrebnov/keys/issues) or submit a [pull request](https://github.com/ygrebnov/keys/pulls).

## License

Distributed under the BSD 3-Clause License. See the [LICENSE](LICENSE) file for details.
