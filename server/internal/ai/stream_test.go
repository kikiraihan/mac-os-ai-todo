package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestChatStream(t *testing.T) {
	var got map[string]any
	r := testRegistry(t, func(w http.ResponseWriter, req *http.Request) {
		b, _ := io.ReadAll(req.Body)
		json.Unmarshal(b, &got)
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, ": OPENROUTER PROCESSING\n\n")
		for _, d := range []string{`{\"reply\":\"Ha`, `lo`, `\"}`} {
			io.WriteString(w, `data: {"choices":[{"delta":{"content":"`+d+`"}}]}`+"\n\n")
			w.(http.Flusher).Flush()
		}
		io.WriteString(w, `data: {"choices":[{"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":5,"completion_tokens":3}}`+"\n\ndata: [DONE]\n\n")
	})
	var deltas []string
	res, err := r.ChatStream(context.Background(), ChatRequest{Provider: ProviderOpenRouter, Model: "m", MaxTokens: 100,
		ExtraBody: `{"stream":false}`, Messages: []Message{{"user", "hai"}}}, func(d string) { deltas = append(deltas, d) })
	if err != nil {
		t.Fatal(err)
	}
	if res.Content != `{"reply":"Halo"}` || len(deltas) != 3 || res.Usage.CompletionTokens != 3 {
		t.Fatalf("content %q deltas %q usage %+v", res.Content, deltas, res.Usage)
	}
	if got["stream"] != true {
		t.Fatalf("stream tidak diminta / ditimpa katalog: %v", got)
	}
}

func TestChatStreamFallbackJSONAndErrors(t *testing.T) {
	// Provider yang mengabaikan stream: JSON biasa → satu delta.
	r := testRegistry(t, func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, `{"choices":[{"message":{"content":"{\"reply\":\"hai\"}"}}]}`)
	})
	var all strings.Builder
	res, err := r.ChatStream(context.Background(), ChatRequest{Provider: ProviderKenari, Model: "m"}, func(d string) { all.WriteString(d) })
	if err != nil || res.Content != `{"reply":"hai"}` || all.String() != res.Content {
		t.Fatalf("fallback: %v %q %q", err, res.Content, all.String())
	}

	// Error di tengah stream.
	r = testRegistry(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, `data: {"error":{"message":"Rate limit"}}`+"\n\n")
	})
	if _, err := r.ChatStream(context.Background(), ChatRequest{Provider: ProviderKenari, Model: "m"}, nil); err == nil || !strings.Contains(err.Error(), "Rate limit") {
		t.Fatalf("err %v", err)
	}

	// HTTP 429.
	r = testRegistry(t, func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(w, `{"error":{"message":"penuh"}}`)
	})
	if _, err := r.ChatStream(context.Background(), ChatRequest{Provider: ProviderKenari, Model: "m"}, nil); err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("err %v", err)
	}

	// Stream kosong.
	r = testRegistry(t, func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, `data: {"choices":[{"delta":{},"finish_reason":"length"}]}`+"\n\ndata: [DONE]\n\n")
	})
	if _, err := r.ChatStream(context.Background(), ChatRequest{Provider: ProviderKenari, Model: "m"}, nil); err == nil || !strings.Contains(err.Error(), "token habis") {
		t.Fatalf("err %v", err)
	}
}
