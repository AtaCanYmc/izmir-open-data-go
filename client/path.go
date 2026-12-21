package client

import (
	"fmt"
	"net/url"
)

// PathSegment escapes s for use as one segment of a request path. Characters
// such as "/", "?" and "#" are percent-encoded, so caller input cannot change
// the route or add a query. Empty, "." and ".." segments are rejected because
// servers and proxies may resolve them to a different route.
func PathSegment(s string) (string, error) {
	switch s {
	case "", ".", "..":
		return "", fmt.Errorf("client: invalid path segment %q", s)
	}
	return url.PathEscape(s), nil
}
