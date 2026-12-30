package ollama

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetCommitMessage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		status  int
		body    string
		want    string
		wantErr string
	}{
		{name: "success", status: 200, body: `{"response":" feat: add x\n","done":true}`, want: "feat: add x"},
		{name: "server error message", status: 404, body: `{"error":"model not found"}`, wantErr: "model not found"},
		{name: "non-JSON error", status: 502, body: `bad gateway`, wantErr: "502"},
		{name: "invalid JSON", status: 200, body: `nope`, wantErr: "decoding failed"},
		{name: "empty response", status: 200, body: `{"response":"  "}`, wantErr: "empty response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req map[string]any
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Errorf("decode request: %v", err)
				}
				if r.Method != http.MethodPost || r.URL.Path != "/base/api/generate" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				if req["model"] != "llama2" || req["prompt"] != "hi" || req["stream"] != false {
					t.Errorf("unexpected body: %v", req)
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			c, err := NewOllamaClient("ollama", srv.URL+"/base/", "llama2")
			if err != nil {
				t.Fatal(err)
			}
			got, err := c.GetCommitMessage(context.Background(), "hi")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}
