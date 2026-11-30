package ai

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

// streamTimeout membatasi satu panggilan stream (klien http stream tanpa Timeout total:
// jawaban yang panjang tetap mengalir selama masih di bawah batas ini dan batas ctx pemanggil).
const streamTimeout = 60 * time.Second

// ChatStream sama dengan Chat, tetapi meminta balasan bertahap (stream: true, Server-Sent Events
// format OpenAI) dan memanggil onDelta untuk setiap potongan teks yang datang. Hasil akhirnya
// (Content lengkap) sama dengan Chat, jadi pemanggil tetap memeriksa isinya seperti biasa.
// Provider yang mengabaikan stream dan menjawab JSON biasa tetap didukung (onDelta dipanggil sekali).
func (r *Registry) ChatStream(ctx context.Context, cr ChatRequest, onDelta func(string)) (_ ChatResult, err error) {
	p, err := r.provider(cr.Provider)
	if err != nil {
		return ChatResult{}, err
	}
	body, err := chatBody(p, cr)
	if err != nil {
		return ChatResult{}, err
	}
	body["stream"] = true
	if p.Key == ProviderOpenRouter {
		body["stream_options"] = map[string]bool{"include_usage": true}
	}
	payload, _ := json.Marshal(body)
	ctx, cancel := context.WithTimeout(ctx, streamTimeout)
	defer cancel()
	req, err := r.newRequest(ctx, p, http.MethodPost, "/chat/completions", payload)
	if err != nil {
		return ChatResult{}, err
	}
	req.Header.Set("Accept", "text/event-stream")
	start := time.Now()
	rec := CallRecord{Provider: p.Key, Model: cr.Model, Endpoint: "/chat/completions", Operation: OpChat}
	defer func() { r.record(ctx, &rec, start, err) }()
	resp, err := r.streamHTTP().Do(req)
	if err != nil {
		return ChatResult{}, &Error{Provider: p.Name, Msg: "gagal terhubung: " + scrub(err.Error())}
	}
	defer resp.Body.Close()
	rec.HTTPStatus = resp.StatusCode

	if resp.StatusCode >= 400 || !strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		// error, atau provider menjawab JSON biasa (tidak mendukung stream)
		raw, rerr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
		if rerr != nil {
			err = &Error{Provider: p.Name, Status: resp.StatusCode, Msg: "gagal membaca balasan"}
			return ChatResult{}, err
		}
		content, usage, perr := parseCompletion(p, resp.StatusCode, raw, &rec)
		if perr != nil {
			err = perr
			return ChatResult{}, err
		}
		if onDelta != nil {
			onDelta(content)
		}
		return ChatResult{Content: content, Usage: usage, Latency: time.Since(start)}, nil
	}

	var (
		content strings.Builder
		usage   Usage
		finish  string
	)
	sc := bufio.NewScanner(io.LimitReader(resp.Body, maxResponseBytes))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data:") {
			continue // komentar (": OPENROUTER PROCESSING"), event:, id:, baris kosong
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
			Error json.RawMessage `json:"error"`
			Usage *Usage          `json:"usage"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			continue
		}
		if len(chunk.Error) > 0 && string(chunk.Error) != "null" {
			err = &Error{Provider: p.Name, Status: resp.StatusCode, Msg: errorMessage(chunk.Error, []byte(data))}
			return ChatResult{}, err
		}
		if chunk.Usage != nil {
			usage = *chunk.Usage
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		if f := chunk.Choices[0].FinishReason; f != "" {
			finish = f
		}
		if d := chunk.Choices[0].Delta.Content; d != "" {
			content.WriteString(d)
			if onDelta != nil {
				onDelta(d)
			}
		}
	}
	rec.PromptTokens, rec.CompletionTokens = usage.PromptTokens, usage.CompletionTokens
	if serr := sc.Err(); serr != nil {
		msg := "stream terputus"
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			msg = "stream terlalu lama"
		}
		err = &Error{Provider: p.Name, Status: resp.StatusCode, Msg: msg}
		return ChatResult{}, err
	}
	if strings.TrimSpace(content.String()) == "" {
		msg := "balasan kosong"
		if finish == "length" {
			msg = "balasan kosong: token habis (mungkin dipakai untuk reasoning)"
		}
		err = &Error{Provider: p.Name, Status: resp.StatusCode, Msg: msg}
		return ChatResult{}, err
	}
	return ChatResult{Content: content.String(), Usage: usage, Latency: time.Since(start)}, nil
}

// streamHTTP: klien tanpa Timeout total (http.Client.Timeout ikut memotong body stream);
// batasnya ctx (streamTimeout). Redirect tetap tidak diikuti.
func (r *Registry) streamHTTP() *http.Client {
	c := *r.http
	c.Timeout = 0
	return &c
}
