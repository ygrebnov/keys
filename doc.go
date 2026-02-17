// Copyright 2025 Yaroslav Grebnov. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package keys provides a helper for constructing structured string keys
// with optional segments.
//
// The [New] function builds a key from a base name plus optional segments.
// Segments form a prefix, and the base name is appended last. Empty segments
// are skipped.
//
//	// database.user.id
//	databaseUserIDKey := New("id", '.', WithSegments("database", "user"))
//
// The [WithSegments] option appends segments before the base name. It accepts
// segments only; the separator is defined once in [New] or [Factory].
//
//	key := New("field", '-', WithSegments("one", "two"))
//	// key == "one-two-field"
//
// When many keys share the same segments, [Factory] can pre-bind them and
// return a constructor function:
//
//	userKeyFactory := Factory('.', WithSegments("user"))
//	userIDKey := userKeyFactory("id")
//	userEmailKey := userKeyFactory("email")
//	// userIDKey == "user.id"
//	// userEmailKey == "user.email"
//
// Use cases include structured error keys (for example, in errorc), logging
// field names, tracing attributes, metrics, and configuration namespaces.
package keys
