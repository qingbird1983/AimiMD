package translate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

const yandexUserAgent = "ru.yandex.translate/3.20.2024"

// yandex uses its Android endpoint with a random ucid; a bare target language
// asks it to detect the source.
func (c *FreeClient) yandex(ctx context.Context, source string) (string, error) {
	form := url.Values{"text": {source}, "lang": {"zh"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://translate.yandex.net/api/v1/tr.json/translate?ucid="+randomHex(16)+"&srv=android&format=text",
		strings.NewReader(form.Encode()))
	if err != nil {
		return "", &Error{Kind: ErrRequest, Err: err}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", yandexUserAgent)

	raw, err := c.do(req)
	if err != nil {
		return "", err
	}
	var out struct {
		Text []string `json:"text"`
	}
	if json.Unmarshal(raw, &out) != nil || len(out.Text) == 0 {
		return "", &Error{Kind: ErrResponse, Detail: "empty translation"}
	}
	text := strings.TrimSpace(out.Text[0])
	if text == "" {
		return "", &Error{Kind: ErrResponse, Detail: "empty translation"}
	}
	return text, nil
}
