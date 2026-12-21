package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// The token goes into the URL path. If a token holding "/" or ".." were joined in unescaped, the
// path would be cleaned and the request would go to a different endpoint than the one named, so
// the token must always arrive as exactly one segment, followed by the method.
func TestTheTokenStaysOnePathSegment(t *testing.T) {
	const token = "123:abc/../../evil"

	seen := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		seen <- request.URL.EscapedPath()
		_, _ = writer.Write([]byte(`{"ok":true,"result":{"id":1,"is_bot":true,"username":"lac_test_bot"}}`))
	}))
	t.Cleanup(server.Close)

	client := newClient(server.URL, token, 5*time.Second)
	if _, err := client.getMe(context.Background()); err != nil {
		t.Fatalf("getMe: %v", err)
	}

	const want = "/bot123:abc%2F..%2F..%2Fevil/getMe"
	if got := <-seen; got != want {
		t.Fatalf("request path = %q, want %q", got, want)
	}
}
