package url

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParse(t *testing.T) {
	const uri = "https://github.com/inancgumus"

	got, err := Parse(uri)
	if err != nil {
		t.Fatalf("Parse(%q) err = %q, want <nil>", uri, err)
	}
	want := &URL{
		Scheme: "https", Host: "github.com", Path: "inancgumus",
	}

	if *got != *want {
		t.Errorf("Parse(%q) \ngot		%#v\nwant	%#v", uri, got, want)
	}
}

func TestParseWithoutPath(t *testing.T) {
	const uri = "https://github.com"

	got, err := Parse(uri)
	if err != nil {
		t.Fatalf("Parse(%q) err = %q, want <nil>", uri, err)
	}

	want := &URL{
		Scheme: "https", Host: "github.com", Path: "",
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Parse(%q) mismatch (-want +got):\n%s", uri, diff)
	}
}

var parseTests = []struct {
	name string
	uri  string
	want *URL
}{
	{
		name: "with_data_scheme",
		uri:  "data:text/plain;base64,R28gYnkgRXhhbXBsZQ==",
		want: &URL{Scheme: "data", Opaque: "text/plain;base64,R28gYnkgRXhhbXBsZQ=="},
	},
	{
		name: "full",
		uri:  "https://github.com/khatkeashish",
		want: &URL{
			Scheme: "https",
			Host:   "github.com",
			Path:   "khatkeashish",
		},
	},
	{
		name: "without_path",
		uri:  "https://github.com",
		want: &URL{
			Scheme: "https",
			Host:   "github.com",
			Path:   "",
		},
	},
}

func TestParseTable(t *testing.T) {
	for _, tt := range parseTests {
		uri := tt.uri
		t.Logf("run %s", tt.name)

		got, err := Parse(uri)
		if err != nil {
			t.Fatalf("Parse(%q) err = %q, want <nil>", uri, err)
		}

		want := tt.want
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("Parse(%q) mismatch (-want +got):\n%s", uri, diff)
		}
	}
}

func TestParseSubtests(t *testing.T) {
	// Common test setup and teardown logic
	for _, tt := range parseTests {
		t.Run(tt.name, func(t *testing.T) {
			uri := tt.uri
			t.Logf("run %s", tt.name)

			got, err := Parse(uri)
			if err != nil {
				t.Fatalf("Parse(%q) err = %q, want <nil>", uri, err)
			}

			want := tt.want
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("Parse(%q) mismatch (-want +got):\n%s", uri, diff)
			}
		})
	}
}

func TestParseError(t *testing.T) {
	tests := []struct {
		name string
		uri  string
	}{
		{name: "without_scheme", uri: "github.com"},

		{name: "empty_scheme", uri: "://github.com"},
		/* we'll add more tests soon */
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.uri)
			if err == nil {
				t.Errorf("Parse(%q) err=nil; want an error", tt.uri)
			}
		})
	}
}

func TestURLString(t *testing.T) {
	tests := []struct {
		name string
		uri  *URL
		want string
	}{
		{
			name: "nil",
			uri:  nil,
			want: "",
		},
		{
			name: "empty",
			uri:  new(URL),
			want: "",
		},
		{
			name: "correct",
			uri: &URL{
				Scheme: "https",
				Host:   "github.com",
				Path:   "inancgumus",
			},
			want: "https://github.com/inancgumus",
		},
		{
			name: "data_opaque",
			uri:  &URL{Scheme: "data", Opaque: "text/plain;base64,R28gYnkgRXhhbXBsZQ=="},
			want: "data:text/plain;base64,R28gYnkgRXhhbXBsZQ==",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.uri.String()
			if got != tt.want {
				t.Errorf(
					"\ngot  %q\nwant %q\nfor  %#v",
					got, tt.want, tt.uri,
				)
			}
		})
	}
}

func BenchmarkURLString(b *testing.B) {
	u := &URL{
		Scheme: "https",
		Host:   "github.com",
		Path:   "inancgumus",
	}

	for b.Loop() {
		_ = u.String()
	}
}

func BenchmarkURLStringLong(b *testing.B) {
	for _, n := range []int{10, 100, 1_000} {
		u := &URL{
			Scheme: strings.Repeat("x", n),
			Host:   strings.Repeat("y", n),
			Path:   strings.Repeat("z", n),
		}
		b.Run(fmt.Sprintf("%d", n), func(b *testing.B) {
			for b.Loop() {
				_ = u.String()
			}
		})
	}
}
