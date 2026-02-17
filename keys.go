package keys

import "unsafe"

// Key is a type alias for string used as a key in context fields.
type Key string

// Segment is a type alias for string used to define segments in keys.
type Segment string

// Option defines a function that modifies the byte representation of an identifier.
type Option func(byte, []byte) []byte

// WithSegments appends segments that will appear before name,
// each separated by the separator provided to New/Factory.
// Empty segments are skipped.
func WithSegments(segments ...Segment) Option {
	return func(s byte, b []byte) []byte {
		for _, seg := range segments {
			if len(seg) == 0 {
				continue
			}
			if len(b) > 0 {
				b = append(b, s)
			}
			b = append(b, []byte(seg)...)
		}
		return b
	}
}

// New constructs a Key from optional segments, and the base name.
// The expected final form is:
//
//	[segment1[.segment2[...]]].name
//
// where segments are provided via options and `name` is the
// base argument. For example:
//
//	New("user", '.', WithSegments("org", "id"))
//
// produces:
//
//	org.id.user
func New(name string, separator byte, opts ...Option) Key {
	// Start with an empty buffer for segments.
	k := make([]byte, 0, len(name))
	for _, opt := range opts {
		k = opt(separator, k)
	}

	// Append the base name with a separator if we already have a prefix.
	if len(name) > 0 {
		if len(k) > 0 {
			k = append(k, separator)
		}
		k = append(k, name...)
	}

	if len(k) == 0 {
		return ""
	}
	return Key(unsafe.String(&k[0], len(k)))
}

// Factory returns a function that creates Keys with the specified
// segments. The returned function accepts a base name and produces keys of the form:
//
//	segment1.segment2....name
//
// Empty segments are skipped, and if both segments and name are
// empty, the resulting Key is "".
//
// For example:
//
//	databaseUserFactory := Factory('.', WithSegments("database", "user"))
//	databaseUserIDKey := databaseUserFactory("id")
//	// databaseUserIDKey == "database.user.id"
func Factory(separator byte, opts ...Option) func(name string) Key {
	return func(name string) Key {
		return New(name, separator, opts...)
	}
}
