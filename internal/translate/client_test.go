package translate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testClient(url string) *Client {
	return &Client{
		Config:      Config{BaseURL: url, Model: "test-model", APIKey: "secret"},
		HTTP:        &http.Client{Timeout: 2 * time.Second},
		retryDelays: []time.Duration{},
	}
}

func TestDisableThinking(t *testing.T) {
	for _, url := range []string{
		"https://api.deepseek.com",
		"https://api.deepseek.com/",
		"https://API.DEEPSEEK.COM",
	} {
		if !disableThinking(url) {
			t.Errorf("disableThinking(%q) = false", url)
		}
	}
	for _, url := range []string{
		"https://api.openai.com/v1",
		"https://api.moonshot.cn/v1",
		"https://localhost:11434/v1",
	} {
		if disableThinking(url) {
			t.Errorf("disableThinking(%q) = true", url)
		}
	}
}

type captureTransport struct{ body []byte }

func (c *captureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.body, _ = io.ReadAll(r.Body)
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"好"}}]}`)),
		Request:    r,
	}, nil
}

func TestDeepSeekRequestDisablesThinking(t *testing.T) {
	transport := &captureTransport{}
	c := &Client{
		Config:      Config{BaseURL: DefaultBaseURL, Model: DefaultModel, APIKey: "key"},
		HTTP:        &http.Client{Transport: transport},
		retryDelays: []time.Duration{},
	}
	if _, err := c.Translate(context.Background(), "", "", "hello"); err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if !strings.Contains(string(transport.body), `"thinking":{"type":"disabled"}`) {
		t.Fatalf("DeepSeek request does not disable thinking: %s", transport.body)
	}
	if !strings.Contains(string(transport.body), `"model":"deepseek-flash"`) {
		t.Fatalf("request does not use the current model name: %s", transport.body)
	}
}

func TestTranslateSuccess(t *testing.T) {
	var gotPath, gotAuth string
	var req chatRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"# 标题"}}]}`)
	}))
	defer srv.Close()

	text, err := testClient(srv.URL).Translate(context.Background(), "Doc", "Section", "# Title")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if text != "# 标题" {
		t.Fatalf("text = %q", text)
	}
	if gotPath != "/chat/completions" {
		t.Errorf("path = %q", gotPath)
	}
	if gotAuth != "Bearer secret" {
		t.Errorf("auth = %q", gotAuth)
	}
	if req.Model != "test-model" || len(req.Messages) != 2 || req.Temperature != 0.2 {
		t.Errorf("request = %+v", req)
	}
	if !strings.Contains(req.Messages[1].Content, "Doc") {
		t.Errorf("user message misses context: %q", req.Messages[1].Content)
	}
}

func TestTranslateStripsAnswerFence(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "{\"choices\":[{\"message\":{\"content\":\"```markdown\\n译文\\n```\"}}]}")
	}))
	defer srv.Close()

	text, err := testClient(srv.URL).Translate(context.Background(), "", "", "hello")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if text != "译文" {
		t.Fatalf("text = %q", text)
	}
}

func TestTranslateNotConfigured(t *testing.T) {
	c := &Client{Config: Config{BaseURL: "x", Model: "y"}}
	_, err := c.Translate(context.Background(), "", "", "hello")
	if KindOf(err) != ErrNotConfigured {
		t.Fatalf("err = %v, want not configured", err)
	}
}

func TestTranslateAuthIsNotRetried(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		http.Error(w, `{"error":{"message":"bad key"}}`, http.StatusUnauthorized)
	}))
	defer srv.Close()

	_, err := testClient(srv.URL).Translate(context.Background(), "", "", "hello")
	if KindOf(err) != ErrAuth {
		t.Fatalf("err = %v, want auth", err)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("calls = %d, want 1", got)
	}
	if !strings.Contains(err.Error(), "bad key") {
		t.Errorf("error loses the endpoint detail: %v", err)
	}
}

func TestTranslateRetriesRateLimit(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&calls, 1) < 3 {
			http.Error(w, "slow down", http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"好"}}]}`)
	}))
	defer srv.Close()

	c := testClient(srv.URL)
	c.retryDelays = []time.Duration{0, 0}
	text, err := c.Translate(context.Background(), "", "", "hello")
	if err != nil {
		t.Fatalf("Translate: %v", err)
	}
	if text != "好" || atomic.LoadInt32(&calls) != 3 {
		t.Fatalf("text = %q, calls = %d", text, calls)
	}
}

func TestTranslateGivesUpAfterRetries(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := testClient(srv.URL)
	c.retryDelays = []time.Duration{0, 0}
	_, err := c.Translate(context.Background(), "", "", "hello")
	if KindOf(err) != ErrServer {
		t.Fatalf("err = %v, want server", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("calls = %d, want 3", got)
	}
}

func TestTranslateRejectsTruncatedAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"cut"},"finish_reason":"length"}]}`)
	}))
	defer srv.Close()

	_, err := testClient(srv.URL).Translate(context.Background(), "", "", "hello")
	if KindOf(err) != ErrResponse {
		t.Fatalf("err = %v, want response", err)
	}
	if !strings.Contains(err.Error(), "truncated") {
		t.Fatalf("err = %v, want a truncation detail", err)
	}
}

func TestTranslateRejectsBadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "{not json")
	}))
	defer srv.Close()

	_, err := testClient(srv.URL).Translate(context.Background(), "", "", "hello")
	if KindOf(err) != ErrResponse {
		t.Fatalf("err = %v, want response", err)
	}
}

func TestTranslateRejectsEmptyChoices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"choices":[]}`)
	}))
	defer srv.Close()

	_, err := testClient(srv.URL).Translate(context.Background(), "", "", "hello")
	if KindOf(err) != ErrResponse {
		t.Fatalf("err = %v, want response", err)
	}
}

func TestTranslateClassifiesTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		fmt.Fprint(w, `{"choices":[{"message":{"content":"late"}}]}`)
	}))
	defer srv.Close()

	c := testClient(srv.URL)
	c.HTTP = &http.Client{Timeout: 20 * time.Millisecond}
	_, err := c.Translate(context.Background(), "", "", "hello")
	if KindOf(err) != ErrTimeout {
		t.Fatalf("err = %v, want timeout", err)
	}
}
