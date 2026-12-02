package translate

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// FreeProvider names one key-free translation source.
type FreeProvider string

const (
	FreeGoogle    FreeProvider = "google"
	FreeMicrosoft FreeProvider = "microsoft"
	FreeYandex    FreeProvider = "yandex"
	FreeICiba     FreeProvider = "iciba"
)

// FreeProviders is every supported free source, in the order Settings shows.
var FreeProviders = []FreeProvider{FreeGoogle, FreeMicrosoft, FreeYandex, FreeICiba}

const (
	freeGoogleEndpoint = "https://translate.googleapis.com/translate_a/single"
	freeUserAgent      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 " +
		"(KHTML, like Gecko) Chrome/127.0.0.0 Safari/537.36"
)

// alertLine matches a GitHub alert label with its quote prefix, so Google
// cannot turn "[!NOTE]" into "[!注意]" or strip the space after ">".
var alertLine = regexp.MustCompile(`(?m)^(\s*>+\s*)\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]`)

func protectAlerts(s string) (string, map[string]string) {
	saved := make(map[string]string)
	idx := 0
	s = alertLine.ReplaceAllStringFunc(s, func(m string) string {
		token := string(rune(0xE000 + idx))
		idx++
		saved[token] = m
		return token
	})
	return s, saved
}

func restoreAlerts(s string, saved map[string]string) string {
	for token, marker := range saved {
		s = strings.ReplaceAll(s, token, marker)
	}
	return s
}

// FreeClient translates through one key-free source.
type FreeClient struct {
	Provider FreeProvider
	HTTP     *http.Client
	// Endpoint overrides Google's URL, for tests.
	Endpoint string
}

// NewFreeClient returns a client with a 30s timeout and the Windows system
// proxy, which these endpoints usually need to be reachable.
func NewFreeClient(provider FreeProvider) *FreeClient {
	return &FreeClient{Provider: provider, HTTP: newFreeHTTPClient()}
}

func newFreeHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if proxy := systemProxyURL(); proxy != nil {
		transport.Proxy = http.ProxyURL(proxy)
	}
	return &http.Client{Transport: transport, Timeout: 30 * time.Second}
}

func (c *FreeClient) provider() FreeProvider {
	switch c.Provider {
	case FreeMicrosoft, FreeYandex, FreeICiba:
		return c.Provider
	default:
		return FreeGoogle
	}
}

func (c *FreeClient) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	if c.Endpoint != "" {
		return http.DefaultClient
	}
	return newFreeHTTPClient()
}

func (c *FreeClient) endpoint() string {
	if strings.TrimSpace(c.Endpoint) != "" {
		return c.Endpoint
	}
	return freeGoogleEndpoint
}

// Translate sends one block through the selected free source.
func (c *FreeClient) Translate(ctx context.Context, _, _, source string) (string, error) {
	if strings.TrimSpace(source) == "" {
		return "", &Error{Kind: ErrRequest, Detail: "empty source"}
	}
	protected, alerts := protectAlerts(source)

	var text string
	var err error
	switch c.provider() {
	case FreeMicrosoft:
		text, err = c.microsoft(ctx, protected)
	case FreeYandex:
		text, err = c.yandex(ctx, protected)
	case FreeICiba:
		text, err = c.iciba(ctx, protected)
	default:
		text, err = c.google(ctx, protected)
	}
	if err != nil {
		return "", err
	}
	return restoreAlerts(text, alerts), nil
}

func (c *FreeClient) google(ctx context.Context, source string) (string, error) {
	form := url.Values{
		"client": {"gtx"},
		"sl":     {"auto"},
		"tl":     {"zh-CN"},
		"dt":     {"t"},
		"q":      {source},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.endpoint(), strings.NewReader(form.Encode()))
	if err != nil {
		return "", &Error{Kind: ErrRequest, Err: err}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("User-Agent", freeUserAgent)

	raw, err := c.do(req)
	if err != nil {
		return "", err
	}
	return parseGoogle(raw)
}

// do sends req and classifies a transport or HTTP failure.
func (c *FreeClient) do(req *http.Request) ([]byte, error) {
	resp, err := c.httpClient().Do(req)
	if err != nil {
		kind := ErrNetwork
		if errors.Is(req.Context().Err(), context.DeadlineExceeded) || isTimeout(err) {
			kind = ErrTimeout
		}
		return nil, &Error{Kind: kind, Err: err}
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &Error{
			Kind:   statusKind(resp.StatusCode),
			Status: resp.StatusCode,
			Detail: truncate(string(raw), 200),
		}
	}
	return raw, nil
}

// parseGoogle reads Google's nested array: [[["text","source",...],...],...].
func parseGoogle(raw []byte) (string, error) {
	var root []json.RawMessage
	if err := json.Unmarshal(raw, &root); err != nil || len(root) == 0 {
		return "", &Error{Kind: ErrResponse, Err: err}
	}
	var segments []json.RawMessage
	if err := json.Unmarshal(root[0], &segments); err != nil {
		return "", &Error{Kind: ErrResponse, Err: err}
	}
	var b strings.Builder
	for _, seg := range segments {
		var parts []json.RawMessage
		if json.Unmarshal(seg, &parts) != nil || len(parts) == 0 {
			continue
		}
		var text string
		if json.Unmarshal(parts[0], &text) == nil {
			b.WriteString(text)
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "", &Error{Kind: ErrResponse, Detail: "empty translation"}
	}
	return out, nil
}

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return strings.Repeat("0", n*2)
	}
	return hex.EncodeToString(buf)
}
