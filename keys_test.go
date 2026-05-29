package keys

import (
	"strings"
	"testing"
	"testing/quick"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name string
		base string
		opts []Option
		want Key
	}{
		{
			name: "no options, non-empty base",
			base: "field1",
			want: Key("field1"),
		},
		{
			name: "no options, empty base",
			base: "",
			want: Key(""),
		},
		{
			name: "two segments, non-empty base",
			base: "field",
			opts: []Option{WithSegments("one", "two")},
			want: Key("one.two.field"),
		},
		{
			name: "empty segment skipped",
			base: "field",
			opts: []Option{WithSegments("", "x")},
			want: Key("x.field"),
		},
		{
			name: "options with empty segments only",
			base: "",
			opts: []Option{WithSegments("", "")},
			want: Key(""),
		},
		{
			name: "options with empty segments only and non-empty base",
			base: "field",
			opts: []Option{WithSegments("", "")},
			want: Key("field"),
		},
		{
			name: "mixed empty/non-empty segments, empty base",
			base: "",
			opts: []Option{WithSegments("", "one", "", "two", "")},
			want: Key("one.two"),
		},
		{
			name: "mixed empty/non-empty segments, non-empty base",
			base: "field",
			opts: []Option{WithSegments("", "one", "", "two", "")},
			want: Key("one.two.field"),
		},
		{
			name: "WithSegments() with zero arguments",
			base: "field",
			opts: []Option{WithSegments()},
			want: Key("field"),
		},
		{
			name: "multiple Option combinations",
			base: "field",
			opts: []Option{WithSegments("one"), WithSegments("two", "three")},
			want: Key("one.two.three.field"),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got := New(tt.base, tt.opts...)
			if got != tt.want {
				t.Fatalf("New(%q, ...) = %q, want %q", tt.base, got, tt.want)
			}
		})
	}
}

func TestNew_DifferentSeparators(t *testing.T) {
	tests := []struct {
		name      string
		separator byte
		base      string
		segments  []Segment
		want      Key
	}{
		{
			name:      "dash separator",
			separator: '-',
			base:      "field",
			segments:  []Segment{"one", "two"},
			want:      Key("one-two-field"),
		},
		{
			name:      "underscore separator",
			separator: '_',
			base:      "field",
			segments:  []Segment{"one", "two"},
			want:      Key("one_two_field"),
		},
		{
			name:      "slash separator",
			separator: '/',
			base:      "field",
			segments:  []Segment{"one", "two"},
			want:      Key("one/two/field"),
		},
		{
			name:      "colon separator",
			separator: ':',
			base:      "field",
			segments:  []Segment{"one", "two"},
			want:      Key("one:two:field"),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got := New(tt.base, WithSeparator(tt.separator), WithSegments(tt.segments...))
			if got != tt.want {
				t.Fatalf("New(%q, WithSeparator(%q), ...) = %q, want %q", tt.base, tt.separator, got, tt.want)
			}
		})
	}
}

func TestNew_WithSeparatorOrderIndependence(t *testing.T) {
	gotBefore := New("field", WithSeparator('-'), WithSegments("one", "two"))
	gotAfter := New("field", WithSegments("one", "two"), WithSeparator('-'))
	want := Key("one-two-field")

	if gotBefore != want {
		t.Fatalf("New with separator before segments = %q, want %q", gotBefore, want)
	}
	if gotAfter != want {
		t.Fatalf("New with separator after segments = %q, want %q", gotAfter, want)
	}
}

func TestFactory(t *testing.T) {
	tests := []struct {
		name     string
		base     string
		segments []Segment
		want     Key
	}{
		{
			name:     "single segment",
			base:     "field",
			segments: []Segment{"user"},
			want:     Key("user.field"),
		},
		{
			name:     "multiple segments",
			base:     "field",
			segments: []Segment{"user", "id"},
			want:     Key("user.id.field"),
		},
		{
			name:     "empty segments are skipped",
			base:     "field",
			segments: []Segment{"", "user", ""},
			want:     Key("user.field"),
		},
		{
			name: "no segments",
			base: "field",
			want: Key("field"),
		},
		{
			name:     "empty base name with segments",
			base:     "",
			segments: []Segment{"user", "id"},
			want:     Key("user.id"),
		},
		{
			name:     "empty everything yields empty key",
			base:     "",
			segments: nil,
			want:     Key(""),
		},
		{
			name:     "segments all empty, empty base",
			base:     "",
			segments: []Segment{"", ""},
			want:     Key(""),
		},
		{
			name:     "segments all empty, non-empty base",
			base:     "field",
			segments: []Segment{"", ""},
			want:     Key("field"),
		},
		{
			name:     "mixed empty/non-empty segments, empty base",
			base:     "",
			segments: []Segment{"", "user", "", "id", ""},
			want:     Key("user.id"),
		},
		{
			name:     "mixed empty/non-empty segments, non-empty base",
			base:     "field",
			segments: []Segment{"", "user", "", "id", ""},
			want:     Key("user.id.field"),
		},
		{
			name:     "WithSegments() with zero arguments",
			base:     "field",
			segments: []Segment{},
			want:     Key("field"),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			factory := Factory(WithSegments(tt.segments...))
			got := factory(tt.base)
			if got != tt.want {
				t.Fatalf("Factory(%v)(%q) = %q, want %q", tt.segments, tt.base, got, tt.want)
			}
		})
	}
}

func TestFactory_DifferentSeparators(t *testing.T) {
	tests := []struct {
		name      string
		separator byte
		base      string
		segments  []Segment
		want      Key
	}{
		{
			name:      "dash separator",
			separator: '-',
			base:      "field",
			segments:  []Segment{"user", "id"},
			want:      Key("user-id-field"),
		},
		{
			name:      "underscore separator",
			separator: '_',
			base:      "field",
			segments:  []Segment{"user", "id"},
			want:      Key("user_id_field"),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			factory := Factory(WithSeparator(tt.separator), WithSegments(tt.segments...))
			got := factory(tt.base)
			if got != tt.want {
				t.Fatalf("Factory(WithSeparator(%q), %v)(%q) = %q, want %q", tt.separator, tt.segments, tt.base, got, tt.want)
			}
		})
	}
}

func TestFactory_WithSeparatorOrderIndependence(t *testing.T) {
	factoryBefore := Factory(WithSeparator('_'), WithSegments("user", "id"))
	factoryAfter := Factory(WithSegments("user", "id"), WithSeparator('_'))
	want := Key("user_id_field")

	if got := factoryBefore("field"); got != want {
		t.Fatalf("Factory with separator before segments = %q, want %q", got, want)
	}
	if got := factoryAfter("field"); got != want {
		t.Fatalf("Factory with separator after segments = %q, want %q", got, want)
	}
}

func TestNew_Property(t *testing.T) {
	prop := func(separator byte, base string, segments []string) bool {
		want := buildExpected(base, separator, segments)
		got := New(base, WithSegments(toSegments(segments)...), WithSeparator(separator))
		return got == Key(want)
	}

	if err := quick.Check(prop, nil); err != nil {
		t.Fatalf("property check failed: %v", err)
	}
}

func TestFactory_Property(t *testing.T) {
	prop := func(separator byte, base string, segments []string) bool {
		want := buildExpected(base, separator, segments)
		factory := Factory(WithSegments(toSegments(segments)...), WithSeparator(separator))
		got := factory(base)
		return got == Key(want)
	}

	if err := quick.Check(prop, nil); err != nil {
		t.Fatalf("property check failed: %v", err)
	}
}

func FuzzNew(f *testing.F) {
	f.Add(byte('.'), "field", "one\ntwo")
	f.Add(byte('-'), "", "")
	f.Add(byte('_'), "field", "\none\n\ntwo\n")

	f.Fuzz(func(t *testing.T, separator byte, base string, segmentsRaw string) {
		segments := parseSegments(segmentsRaw, 20)
		want := buildExpected(base, separator, segments)
		got := New(base, WithSegments(toSegments(segments)...), WithSeparator(separator))
		if got != Key(want) {
			t.Fatalf("New(%q, WithSeparator(%q), ...) = %q, want %q", base, separator, got, want)
		}
	})
}

func FuzzFactory(f *testing.F) {
	f.Add(byte('.'), "field", "user\nid")
	f.Add(byte('/'), "", "one\n\n")

	f.Fuzz(func(t *testing.T, separator byte, base string, segmentsRaw string) {
		segments := parseSegments(segmentsRaw, 20)
		want := buildExpected(base, separator, segments)
		factory := Factory(WithSegments(toSegments(segments)...), WithSeparator(separator))
		got := factory(base)
		if got != Key(want) {
			t.Fatalf("Factory(WithSeparator(%q), ...)(%q) = %q, want %q", separator, base, got, want)
		}
	})
}

func buildExpected(base string, separator byte, segments []string) string {
	filtered := make([]string, 0, len(segments))
	for _, seg := range segments {
		if seg == "" {
			continue
		}
		filtered = append(filtered, seg)
	}

	if base != "" {
		filtered = append(filtered, base)
	}

	if len(filtered) == 0 {
		return ""
	}

	separatorStr := string([]byte{separator})
	return strings.Join(filtered, separatorStr)
}

func toSegments(segments []string) []Segment {
	out := make([]Segment, 0, len(segments))
	for _, seg := range segments {
		out = append(out, Segment(seg))
	}
	return out
}

func parseSegments(raw string, max int) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, "\n")
	if len(parts) > max {
		parts = parts[:max]
	}
	return parts
}
