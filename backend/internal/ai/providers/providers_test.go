package providers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonHTTPResponse(status int, body any) *http.Response {
	var raw string
	switch v := body.(type) {
	case string:
		raw = v
	default:
		b, _ := json.Marshal(v)
		raw = string(b)
	}
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(raw)),
	}
}

func TestGeminiProvider_CompleteJSON(t *testing.T) {
	const secretKey = "super-secret-gemini-key"
	var gotHeader string
	var gotURL string

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotHeader = r.Header.Get("x-goog-api-key")
			gotURL = r.URL.String()
			return jsonHTTPResponse(http.StatusOK, map[string]any{
				"candidates": []map[string]any{
					{"content": map[string]any{"parts": []map[string]any{{"text": `{"ok":true}`}}}},
				},
			}), nil
		}),
	}

	p := NewGeminiProviderWithBaseURL(secretKey, "gemini-2.5-flash", "https://mock.gemini.local", client)
	out, err := p.CompleteJSON(context.Background(), "sys", "usr")
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if gotHeader != secretKey || out != `{"ok":true}` {
		t.Fatalf("unexpected header or output: header=%q out=%q", gotHeader, out)
	}
	if !strings.HasSuffix(gotURL, "/models/gemini-2.5-flash:generateContent") {
		t.Fatalf("unexpected gemini URL: %s", gotURL)
	}
}

func TestGroqProvider_ErrorDoesNotLeakAPIKey(t *testing.T) {
	const secretKey = "gsk_super_secret_token"
	var gotAuth string

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotAuth = r.Header.Get("Authorization")
			return jsonHTTPResponse(http.StatusTooManyRequests, `{"error":"rate limit"}`), nil
		}),
	}

	p := NewGroqProviderWithBaseURL(secretKey, "llama-3.3-70b-versatile", "https://mock.groq.local", client)
	_, err := p.CompleteJSON(context.Background(), "sys", "usr")
	if err == nil {
		t.Fatal("expected HTTP 429 error")
	}
	if gotAuth != "Bearer "+secretKey {
		t.Fatalf("expected bearer header, got %q", gotAuth)
	}
	if strings.Contains(err.Error(), secretKey) {
		t.Fatalf("API key leaked in error message: %v", err)
	}
	if !strings.Contains(err.Error(), "HTTP 429") {
		t.Fatalf("expected HTTP 429 error detail, got %v", err)
	}
}

func TestOllamaProvider_CompleteJSON(t *testing.T) {
	var gotPath string

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotPath = r.URL.Path
			return jsonHTTPResponse(http.StatusOK, map[string]any{
				"message": map[string]any{"role": "assistant", "content": `{"category":"Bug"}`},
			}), nil
		}),
	}

	p := NewOllamaProvider("http://mock.ollama.local", "llama3.2", client)
	out, err := p.CompleteJSON(context.Background(), "sys", "usr")
	if err != nil || out != `{"category":"Bug"}` || gotPath != "/api/chat" {
		t.Fatalf("unexpected ollama result: path=%q out=%q err=%v", gotPath, out, err)
	}
}
