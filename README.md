**keys** is a small helper for constructing structured string keys with optional segments. Written by [ygrebnov](https://github.com/ygrebnov).

---

[![GoDoc](https://pkg.go.dev/badge/github.com/ygrebnov/keys)](https://pkg.go.dev/github.com/ygrebnov/keys)
[![Build Status](https://github.com/ygrebnov/keys/actions/workflows/build.yml/badge.svg)](https://github.com/ygrebnov/keys/actions/workflows/build.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/ygrebnov/keys)](https://goreportcard.com/report/github.com/ygrebnov/keys)

## Usage
### New
Use `New` to construct a key from a base name plus optional segments. Segments appear before the base name. By default, keys use `'.'` as the separator.

```go
// user.id
userKey := keys.New(
    "id",
    keys.WithSegments("user"),
)

fmt.Println(userKey) // user.id
```

Empty segments are skipped by `WithSegments`, and if both segments and base are empty, the result is an empty string.

```go
fmt.Println(keys.New("", keys.WithSegments("", ""))) // ""
fmt.Println(keys.New("field", keys.WithSegments("", ""))) // field
```

### WithSegments
`WithSegments` accepts segments only. Empty segments are ignored.

```go
key := keys.New("field", keys.WithSegments("one", "two"))
fmt.Println(key) // one.two.field
```

### WithSeparator
Use `WithSeparator` to override the default `'.'` separator once for the entire key.

```go
key := keys.New("field", keys.WithSegments("one", "two"), keys.WithSeparator('-'))
fmt.Println(key) // one-two-field
```

### Factory
`Factory` returns a constructor function bound to specific options.

```go
userKey := keys.Factory(keys.WithSegments("user"))

idKey := userKey("id")
emailKey := userKey("email")

fmt.Println(idKey)    // user.id
fmt.Println(emailKey) // user.email
```

You can combine multiple options; each option appends segments in order:

```go
k := keys.New("field", keys.WithSegments("one"), keys.WithSegments("two", "three"))
fmt.Println(k) // one.two.three.field
```

## Migration note
If you are upgrading from an earlier version of `keys`, note that the separator is no longer passed as a positional argument to `New` or `Factory`.

- `'.'` is now the default separator.
- Use `WithSeparator(...)` when you want a non-dot separator.
- `WithSegments(...)` now only accepts segments.

### `New`

Old API:

```go
key := keys.New("id", '.', keys.WithSegments("user"))
key := keys.New("id", '-', keys.WithSegments("http", "request"))
```

New API:

```go
key := keys.New("id", keys.WithSegments("user"))
key := keys.New("id", keys.WithSegments("http", "request"), keys.WithSeparator('-'))
```

### `Factory`

Old API:

```go
userKey := keys.Factory('.', keys.WithSegments("user"))
metricKey := keys.Factory('_', keys.WithSegments("db", "query"))
```

New API:

```go
userKey := keys.Factory(keys.WithSegments("user"))
metricKey := keys.Factory(keys.WithSegments("db", "query"), keys.WithSeparator('_'))
```

### Why this changed
This keeps separator configuration in one place, makes `'.'` the ergonomic default for common structured-key use cases, and keeps option-based customization consistent across both `New` and `Factory`.

## Use Cases
### Structured error keys (errorc)
If you are building structured error keys (for example in `github.com/ygrebnov/errorc`), `keys` can help you keep a stable, hierarchical naming scheme.

```go
// errorc-style key: auth.user.not_found
errKey := keys.New("not_found", keys.WithSegments("auth", "user"))
fmt.Println(errKey) // auth.user.not_found
```

You can also build a factory for a subsystem to keep keys consistent:

```go
authKey := keys.Factory(keys.WithSegments("auth"))

fmt.Println(authKey("invalid_token")) // auth.invalid_token
fmt.Println(authKey("not_found"))     // auth.not_found
```

### Logging fields
Use `keys` to standardize structured logging field names.

```go
// log field key: http.request.id
fieldKey := keys.New("id", keys.WithSegments("http", "request"))
logger.WithField(string(fieldKey), requestID).Info("request received")
```

When a system prefers a different naming convention, override the separator explicitly:

```go
metricKey := keys.New("duration_ms", keys.WithSegments("db", "query"), keys.WithSeparator('_'))
fmt.Println(metricKey) // db_query_duration_ms
```

### Other applications
- Metrics and tracing attribute keys (e.g. `db.query.duration`)
- Configuration key namespaces (e.g. `service.timeout.read`)
- Feature flag paths (e.g. `feature.search.enabled`)

## FAQ
### Why does `WithSegments` not take a separator?
Because the separator is configured once for the whole key. By default it is `'.'`, and you can override it with `WithSeparator(...)` when needed.

### Why is `'.'` the default separator?
Dot-separated names are a common convention for structured logging fields, error keys, metrics, config namespaces, and tracing attributes.

### Are empty segments allowed?
Yes. Empty segments are skipped, so `WithSegments("", "user")` behaves the same as `WithSegments("user")`.

### What happens if both segments and base are empty?
The resulting key is an empty string.

### Can I use a non-dot separator?
Yes. Use `WithSeparator(...)` to override the default separator for a key or factory.

```go
httpHeaderKey := keys.New("request_id", keys.WithSegments("http", "header"), keys.WithSeparator('-'))
fmt.Println(httpHeaderKey) // http-header-request_id
```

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
