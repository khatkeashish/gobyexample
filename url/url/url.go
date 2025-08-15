// Package url offers various functionalities or urls
package url

import (
	"errors"
	"strings"
)

// A URL represents a parsed URL.
type URL struct {
	Scheme string
	Host   string
	Path   string
	Opaque string
}

// Parse parses a URL string into a URL structure.
func Parse(rawURL string) (*URL, error) {
	scheme, rest, ok := strings.Cut(rawURL, ":")
	if !ok || scheme == "" {
		return nil, errors.New("missing scheme")
	}

	if !strings.HasPrefix(rest, "//") {
		return &URL{Scheme: scheme, Opaque: rest}, nil
	}

	host, path, _ := strings.Cut(rest[2:], "/")

	return &URL{
		Scheme: scheme,
		Host:   host,
		Path:   path,
	}, nil
}

// String reassembles the URL into a URL string.
// method with receiver *URL named String
func (u *URL) String() string {
	if u == nil {
		return ""
	}

	var s strings.Builder
	if u.Host != "" {

		const (
			lenSchemeSeparator = len("://")
			lenPathSeparator   = len("/")
		)
		lenURL := len(u.Scheme) + lenSchemeSeparator + len(u.Host) + lenPathSeparator + len(u.Path)

		s.Grow(lenURL)

		if sc := u.Scheme; sc != "" {
			s.WriteString(sc)
			s.WriteString("://")
		}
		if h := u.Host; h != "" {
			s.WriteString(h)
		}
		if p := u.Path; p != "" {
			s.WriteByte('/')
			s.WriteString(p)
		}

		return s.String()
	}
	if u.Opaque != "" {

		const lenSchemeSeparator = len(":")

		lenURL := len(u.Scheme) + lenSchemeSeparator + len(u.Opaque)

		s.Grow(lenURL)

		if sc := u.Scheme; sc != "" {
			s.WriteString(sc)
			s.WriteString(":")
		}
		if o := u.Opaque; o != "" {
			s.WriteString(o)
		}

		return s.String()
	}

	return s.String()
}
