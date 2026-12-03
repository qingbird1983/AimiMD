package translate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ErrorKind classifies a translation failure for the UI and for retry logic.
type ErrorKind string

const (
	ErrNotConfigured ErrorKind = "not_configured"
	ErrAuth          ErrorKind = "auth"
	ErrRateLimited   ErrorKind = "rate_limited"
	ErrServer        ErrorKind = "server"
	ErrRequest       ErrorKind = "request"
	ErrTimeout       ErrorKind = "timeout"
	ErrNetwork       ErrorKind = "network"
	ErrResponse      ErrorKind = "response"
)

// Error carries the classified failure. Unwrap exposes the transport error.
type Error struct {
	Kind   ErrorKind
	Status int
	Detail string
	Err    error
}

func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString("translate: ")
	b.WriteString(string(e.Kind))
	if e.Status != 0 {
		fmt.Fprintf(&b, " (HTTP %d)", e.Status)
	}
	if e.Detail != "" {
		b.WriteString(": " + e.Detail)
	} else if e.Err != nil {
		b.WriteString(": " + e.Err.Error())
	}
	return b.String()
}

func (e *Error) Unwrap() error { return e.Err }

// KindOf returns the classified kind, or "" for a non-translate error.
func KindOf(err error) ErrorKind {
	var e *Error
	if errors.As(err, &e) {
		return e.Kind
	}
	return ""
}

// Retryable reports whether err is worth retrying without user action.
func Retryable(err error) bool {
	switch KindOf(err) {
	case ErrRateLimited, ErrServer:
		return true
	}
	return false
}

// Client calls an OpenAI-compatible /chat/completions endpoint.
type Client struct {
	Config
	HTTP *http.Client

	// retryDelays overrides the default 1s and 3s backoff. An empty non-nil
	// slice disables retries, which the tests use.
	retryDelays []time.Duration
}

// NewClient returns a client with a 60s timeout and two retries.
func NewClient(cfg Config) *Client {
	return &Client{
		Config: cfg,
		HTTP:   &http.Client{Timeout: 60 * time.Second},
	}
}

type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	// Thinking is DeepSeek's switch; its models reason by default and would
	// spend the translation budget before writing any content.
	Thinking *thinking `json:"thinking,omitempty"`
}

type thinking struct {
	Type string `json:"type"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Translate sends one block and returns its translated Markdown. Rate limits
// and server errors are retried twice with backoff.
func (c *Client) Translate(ctx context.Context, title, section, source string) (string, error) {
	if !c.Config.Configured() {
		return "", &Error{Kind: ErrNotConfigured}
	}

	delays := c.retryDelays
	if delays == nil {
		delays = []time.Duration{time.Second, 3 * time.Second}
	}

	var last error
	for attempt := 0; attempt <= len(delays); attempt++ {
		text, err := c.once(ctx, title, section, source)
		if err == nil {
			return text, nil
		}
		last = err
		if !Retryable(err) || attempt == len(delays) {
			return "", err
		}
		select {
		case <-ctx.Done():
			return "", &Error{Kind: ErrTimeout, Err: ctx.Err()}
		case <-time.After(delays[attempt]):
		}
	}
	return "", last
}

func (c *Client) once(ctx context.Context, title, section, source string) (string, error) {
	payload := chatRequest{
		Model:       c.Model,
		Messages:    Prompt(title, section, source),
		Temperature: 0.2,
		MaxTokens:   MaxTokens(source),
	}
	if disableThinking(c.BaseURL) {
		payload.Thinking = &thinking{Type: "disabled"}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", &Error{Kind: ErrRequest, Err: err}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(c.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", &Error{Kind: ErrRequest, Err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.APIKey))

	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		kind := ErrNetwork
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || isTimeout(err) {
			kind = ErrTimeout
		}
		return "", &Error{Kind: kind, Err: err}
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &Error{
			Kind:   statusKind(resp.StatusCode),
			Status: resp.StatusCode,
			Detail: errorDetail(raw),
		}
	}

	var out chatResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", &Error{Kind: ErrResponse, Status: resp.StatusCode, Err: err}
	}
	if len(out.Choices) == 0 {
		detail := ""
		if out.Error != nil {
			detail = out.Error.Message
		}
		return "", &Error{Kind: ErrResponse, Status: resp.StatusCode, Detail: detail}
	}
	choice := out.Choices[0]
	if choice.FinishReason == "length" {
		// The model hit its output budget: the Markdown is cut, not finished.
		return "", &Error{Kind: ErrResponse, Status: resp.StatusCode, Detail: "translation truncated"}
	}
	text := cleanContent(choice.Message.Content)
	if text == "" {
		return "", &Error{Kind: ErrResponse, Status: resp.StatusCode, Detail: "empty translation"}
	}
	return text, nil
}

// disableThinking reports whether the endpoint is DeepSeek's own. Its API turns
// chain-of-thought on by default; thinking mode ignores temperature and spends
// the output budget on reasoning, while a translation wants the plain answer.
// shortcut: only the official host is detected; a DeepSeek proxy needs its own
// switch, added when one is actually used.
func disableThinking(baseURL string) bool {
	return strings.Contains(strings.ToLower(baseURL), "deepseek.com")
}

func statusKind(status int) ErrorKind {
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return ErrAuth
	case status == http.StatusTooManyRequests:
		return ErrRateLimited
	case status >= 500:
		return ErrServer
	case status >= 400:
		return ErrRequest
	}
	return ErrResponse
}

func isTimeout(err error) bool {
	var t interface{ Timeout() bool }
	return errors.As(err, &t) && t.Timeout()
}

// errorDetail extracts the endpoint's message without echoing the whole body.
func errorDetail(raw []byte) string {
	var out struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &out) == nil && strings.TrimSpace(out.Error.Message) != "" {
		return truncate(out.Error.Message, 200)
	}
	return truncate(strings.TrimSpace(string(raw)), 200)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// cleanContent removes a Markdown fence a model may wrap the answer in.
func cleanContent(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[i+1:]
	} else {
		return ""
	}
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "```") {
		s = strings.TrimSpace(strings.TrimSuffix(s, "```"))
	}
	return s
}
