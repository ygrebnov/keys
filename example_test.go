package keys

import "fmt"

func ExampleNew() {
	// Compose a structured key using segments, with the
	// base name coming last.
	userKey := New("id", '.', WithSegments("database", "user"))

	fmt.Println(userKey)
	// Output: database.user.id
}

func ExampleNew_noSegments() {
	fmt.Println(New("field", '.'))
	// Output: field
}

func ExampleNew_emptyInputs() {
	fmt.Println(New("", '.', WithSegments("", "")))
	// Output:
}

func ExampleWithSegments_skipEmpty() {
	key := New("field", '.', WithSegments("", "one", "", "two", ""))
	fmt.Println(key)
	// Output: one.two.field
}

func ExampleNew_withDifferentSeparator() {
	key := New("id", '-', WithSegments("http", "request"))
	fmt.Println(key)
	// Output: http-request-id
}

func ExampleNew_withUnderscoreSeparator() {
	key := New("timeout", '_', WithSegments("service", "read"))
	fmt.Println(key)
	// Output: service_read_timeout
}

func ExampleFactory() {
	// Create a user key factory prepending "user" segment (prefix) to keys.
	userKeyFactory := Factory('.', WithSegments("user"))

	// Build structured keys using segments.
	userIDKey := userKeyFactory("id")
	userEmailKey := userKeyFactory("email")

	fmt.Println(userIDKey)
	fmt.Println(userEmailKey)
	// Output:
	// user.id
	// user.email
}

func ExampleFactory_withSubsystem() {
	storageKey := Factory('.', WithSegments("storage"))

	fmt.Println(storageKey("read_failed"))
	fmt.Println(storageKey("write_failed"))
	// Output:
	// storage.read_failed
	// storage.write_failed
}

func Example_usageForStructuredErrors() {
	// errorc-style key: auth.user.not_found
	errKey := New("not_found", '.', WithSegments("auth", "user"))
	fmt.Println(errKey)
	// Output: auth.user.not_found
}

func Example_usageForLoggingFields() {
	// log field key: http.request.id
	fieldKey := New("id", '.', WithSegments("http", "request"))
	fmt.Println(fieldKey)
	// Output: http.request.id
}

func Example_usageForMetrics() {
	// metric key: db.query.duration_ms
	metricKey := New("duration_ms", '.', WithSegments("db", "query"))
	fmt.Println(metricKey)
	// Output: db.query.duration_ms
}

func Example_usageForConfigNamespace() {
	// config key: service.timeout.read
	cfgKey := New("read", '.', WithSegments("service", "timeout"))
	fmt.Println(cfgKey)
	// Output: service.timeout.read
}

func Example_usageForTracingAttributes() {
	// tracing attribute key: http.client.duration_ms
	attrKey := New("duration_ms", '.', WithSegments("http", "client"))
	fmt.Println(attrKey)
	// Output: http.client.duration_ms
}

func Example_usageForOpenTelemetryAttributes() {
	// OpenTelemetry attribute key: http.client.request.body.size
	attrKey := New("size", '.', WithSegments("http", "client", "request", "body"))
	fmt.Println(attrKey)
	// Output: http.client.request.body.size
}
