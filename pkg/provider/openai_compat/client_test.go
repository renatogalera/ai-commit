package openai_compat

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientLoopbackHTTP(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer key" {
			t.Errorf("unexpected request: %s, auth %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		if strings.Contains(string(body), `"stream":true`) {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = fmt.Fprint(w, `data: {"id":"1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":"feat: x"}}]}`+"\n\ndata: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"id":"1","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"feat: x"}}]}`)
	}))
	defer srv.Close()

	c := NewCompatClient("openai", "key", "m", srv.URL+"/v1/")
	if got, err := c.GetCommitMessage(context.Background(), "p"); err != nil || got != "feat: x" {
		t.Errorf("GetCommitMessage = %q, %v", got, err)
	}
	var deltas strings.Builder
	got, err := c.StreamCommitMessage(context.Background(), "p", func(s string) { deltas.WriteString(s) })
	if err != nil || got != "feat: x" || deltas.String() != got {
		t.Errorf("StreamCommitMessage = %q (deltas %q), %v", got, deltas.String(), err)
	}
}

func TestClientRefusesRemoteHTTP(t *testing.T) {
	t.Parallel()
	c := NewCompatClient("openai", "key", "m", "http://192.0.2.1/v1")
	if _, err := c.GetCommitMessage(context.Background(), "p"); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Errorf("error = %v, want HTTPS requirement", err)
	}
}
