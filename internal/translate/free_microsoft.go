package translate

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const msEndpoint = "api.cognitive.microsofttranslator.com"

// msKey is the "MSTranslatorAndroidApp" signing key used by Microsoft's free
// translator endpoints.
var msKey = []byte{
	0xa2, 0x29, 0x3a, 0x3d, 0xd0, 0xdd, 0x32, 0x73, 0x97, 0x7a, 0x64, 0xdb, 0xc2, 0xf3, 0x27, 0xf5,
	0xd7, 0xbf, 0x87, 0xd9, 0x45, 0x9d, 0xf0, 0x5a, 0x09, 0x66, 0xc6, 0x30, 0xc6, 0x6a, 0xaa, 0x84,
	0x9a, 0x41, 0xaa, 0x94, 0x3a, 0xa8, 0xd5, 0x1a, 0x6e, 0x4d, 0xaa, 0xc9, 0xa3, 0x70, 0x12, 0x35,
	0xc7, 0xeb, 0x12, 0xf6, 0xe8, 0x23, 0x07, 0x9e, 0x47, 0x10, 0x95, 0x91, 0x88, 0x55, 0xd8, 0x17,
}

// microsoft posts to the free translator with an HMAC signature, no token.
func (c *FreeClient) microsoft(ctx context.Context, source string) (string, error) {
	path := msEndpoint + "/translate?api-version=3.0&to=zh-Hans"
	body, err := json.Marshal([]map[string]string{{"Text": source}})
	if err != nil {
		return "", &Error{Kind: ErrRequest, Err: err}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://"+path, bytes.NewReader(body))
	if err != nil {
		return "", &Error{Kind: ErrRequest, Err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", freeUserAgent)
	req.Header.Set("X-MT-Signature", msSignature(path))

	raw, err := c.do(req)
	if err != nil {
		return "", err
	}
	var out []struct {
		Translations []struct {
			Text string `json:"text"`
		} `json:"translations"`
	}
	if json.Unmarshal(raw, &out) != nil || len(out) == 0 || len(out[0].Translations) == 0 {
		return "", &Error{Kind: ErrResponse, Detail: "empty translation"}
	}
	text := strings.TrimSpace(out[0].Translations[0].Text)
	if text == "" {
		return "", &Error{Kind: ErrResponse, Detail: "empty translation"}
	}
	return text, nil
}

func msSignature(path string) string {
	guid := randomHex(16)
	escaped := strings.ReplaceAll(url.QueryEscape(path), "+", "%20")
	dt := time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05GMT")
	raw := strings.ToLower("MSTranslatorAndroidApp" + escaped + dt + guid)
	mac := hmac.New(sha256.New, msKey)
	mac.Write([]byte(raw))
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return "MSTranslatorAndroidApp::" + sig + "::" + dt + "::" + guid
}
