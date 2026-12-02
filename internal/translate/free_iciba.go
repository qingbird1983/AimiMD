package translate

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	icibaPath   = "/dictionary/fy/batch"
	icibaClient = "6"
	icibaKey    = "1000006"
	icibaSalt   = "7ece94d9f9c202b0d2ec557dg4r9bc"
)

// iciba signs path + client + key + timestamp + salt with MD5.
func (c *FreeClient) iciba(ctx context.Context, source string) (string, error) {
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	sum := md5.Sum([]byte(icibaPath + icibaClient + icibaKey + ts + icibaSalt))

	body, err := json.Marshal(map[string]any{
		"from":     "auto",
		"to":       "zh",
		"textList": []string{source},
	})
	if err != nil {
		return "", &Error{Kind: ErrRequest, Err: err}
	}
	u := "https://dictionary.iciba.com" + icibaPath +
		"?client=" + icibaClient + "&key=" + icibaKey +
		"&timestamp=" + ts + "&signature=" + hex.EncodeToString(sum[:])
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(string(body)))
	if err != nil {
		return "", &Error{Kind: ErrRequest, Err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://www.iciba.com")
	req.Header.Set("Referer", "https://www.iciba.com/")
	req.Header.Set("User-Agent", freeUserAgent)

	raw, err := c.do(req)
	if err != nil {
		return "", err
	}
	var out struct {
		Data []json.RawMessage `json:"data"`
	}
	if json.Unmarshal(raw, &out) != nil || len(out.Data) == 0 {
		return "", &Error{Kind: ErrResponse, Detail: "empty translation"}
	}
	lines := make([]string, 0, len(out.Data))
	for _, item := range out.Data {
		var plain string
		if json.Unmarshal(item, &plain) == nil {
			if plain != "" {
				lines = append(lines, plain)
			}
			continue
		}
		var obj struct {
			Out string `json:"out"`
		}
		if json.Unmarshal(item, &obj) == nil && obj.Out != "" {
			lines = append(lines, obj.Out)
		}
	}
	text := strings.TrimSpace(strings.Join(lines, "\n"))
	if text == "" {
		return "", &Error{Kind: ErrResponse, Detail: "empty translation"}
	}
	return text, nil
}
