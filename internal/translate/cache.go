package translate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// cachePrefix names every translation cache entry, which makes Clear a
// prefix sweep and keeps the keys apart from settings and session data.
const cachePrefix = "aimimd.tr.v1."

// Store is the part of NSGo's storage a cache needs. core.Storage satisfies it.
type Store interface {
	GetItem(key string) (string, bool)
	SetItem(key, value string) error
	RemoveItem(key string)
	Keys() []string
}

// Cache keeps translated blocks by source text, so the same paragraph is
// reused across documents and only changed blocks are sent again.
type Cache struct {
	Store    Store
	Engine   string
	Model    string
	Language string
}

type cacheEntry struct {
	Text          string `json:"text"`
	Engine        string `json:"engine"`
	Model         string `json:"model"`
	Language      string `json:"language"`
	PromptVersion int    `json:"promptVersion"`
	UpdatedUnix   int64  `json:"updatedUnix"`
}

// Key is the storage key for one block source under this configuration.
func (c Cache) Key(source string) string {
	lang := c.Language
	if lang == "" {
		lang = LanguageChinese
	}
	sum := sha256.Sum256([]byte(c.Engine + "|" + c.Model + "|" + lang + "|" +
		strconv.Itoa(PromptVersion) + "|" + source))
	return cachePrefix + hex.EncodeToString(sum[:8])
}

// Get returns a valid cached translation. Entries written by another model,
// language or prompt version are ignored even if a key somehow collides.
func (c Cache) Get(source string) (string, bool) {
	if c.Store == nil || strings.TrimSpace(source) == "" {
		return "", false
	}
	raw, ok := c.Store.GetItem(c.Key(source))
	if !ok {
		return "", false
	}
	var e cacheEntry
	if json.Unmarshal([]byte(raw), &e) != nil {
		return "", false
	}
	if e.Text == "" || e.PromptVersion != PromptVersion {
		return "", false
	}
	if e.Engine != c.Engine || e.Model != c.Model || e.Language != c.language() {
		return "", false
	}
	return e.Text, true
}

// Put stores a translation. A storage failure is returned so the caller can
// decide; the translated block is still shown either way.
func (c Cache) Put(source, text string) error {
	if c.Store == nil || strings.TrimSpace(source) == "" || strings.TrimSpace(text) == "" {
		return nil
	}
	raw, err := json.Marshal(cacheEntry{
		Text:          text,
		Engine:        c.Engine,
		Model:         c.Model,
		Language:      c.language(),
		PromptVersion: PromptVersion,
		UpdatedUnix:   time.Now().Unix(),
	})
	if err != nil {
		return err
	}
	return c.Store.SetItem(c.Key(source), string(raw))
}

// Clear removes every translation entry and reports how many were dropped.
func (c Cache) Clear() int {
	if c.Store == nil {
		return 0
	}
	dropped := 0
	for _, key := range c.Store.Keys() {
		if strings.HasPrefix(key, cachePrefix) {
			c.Store.RemoveItem(key)
			dropped++
		}
	}
	return dropped
}

func (c Cache) language() string {
	if c.Language == "" {
		return LanguageChinese
	}
	return c.Language
}
