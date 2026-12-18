package device

import (
	"context"
	"net/http"
)

type nodeKey struct{}

// withNode keeps the node of the request for its handler.
func withNode(r *http.Request, n Node) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), nodeKey{}, n))
}

// node returns the node of [withNode].
func node(r *http.Request) Node {
	n, _ := r.Context().Value(nodeKey{}).(Node)
	return n
}
