package translate

import (
	"strings"
	"testing"
)

type memStore struct{ items map[string]string }

func newMemStore() *memStore { return &memStore{items: map[string]string{}} }

func (s *memStore) GetItem(key string) (string, bool) {
	v, ok := s.items[key]
	return v, ok
}
func (s *memStore) SetItem(key, value string) error { s.items[key] = value; return nil }
func (s *memStore) RemoveItem(key string)           { delete(s.items, key) }
func (s *memStore) Keys() []string {
	out := make([]string, 0, len(s.items))
	for k := range s.items {
		out = append(out, k)
	}
	return out
}

func TestCacheRoundTrip(t *testing.T) {
	store := newMemStore()
	c := Cache{Store: store, Model: DefaultModel, Language: LanguageChinese}
	if _, ok := c.Get("Hello."); ok {
		t.Fatal("empty cache returned a hit")
	}
	if err := c.Put("Hello.", "你好。"); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, ok := c.Get("Hello.")
	if !ok || got != "你好。" {
		t.Fatalf("Get = %q, %v", got, ok)
	}
}

func TestCacheKeySeparatesInputs(t *testing.T) {
	base := Cache{Model: "m", Language: LanguageChinese}
	variants := []Cache{
		base,
		{Model: "other", Language: LanguageChinese},
		{Model: "m", Language: "en"},
		{Engine: EngineFree, Model: "m", Language: LanguageChinese},
		{Engine: EngineLLM, Model: "m", Language: LanguageChinese},
	}
	keys := map[string]bool{}
	for _, c := range variants {
		keys[c.Key("same source")] = true
	}
	if len(keys) != len(variants) {
		t.Fatalf("keys do not separate model and language: %v", keys)
	}
	if base.Key("one") == base.Key("two") {
		t.Fatal("different sources share a key")
	}
	if !strings.HasPrefix(base.Key("x"), cachePrefix) {
		t.Fatalf("key %q misses the cache prefix", base.Key("x"))
	}
}

func TestCacheIgnoresOtherPromptVersion(t *testing.T) {
	store := newMemStore()
	c := Cache{Store: store, Model: DefaultModel}
	key := c.Key("Hello.")
	store.items[key] = `{"text":"旧译文","model":"` + DefaultModel +
		`","language":"zh-Hans","promptVersion":0}`

	if _, ok := c.Get("Hello."); ok {
		t.Fatal("entry from another prompt version was reused")
	}
}

func TestCacheIgnoresCorruptEntry(t *testing.T) {
	store := newMemStore()
	c := Cache{Store: store, Model: DefaultModel}
	store.items[c.Key("Hello.")] = "{not json"

	if _, ok := c.Get("Hello."); ok {
		t.Fatal("corrupt entry was reused")
	}
}

func TestPruneKeepsNewestAndSparesOtherKeys(t *testing.T) {
	store := newMemStore()
	c := Cache{Store: store, Model: DefaultModel}
	for i := 0; i < 6; i++ {
		store.items[c.Key("block-"+string(rune('a'+i)))] = `{"text":"x","updatedUnix":` +
			string(rune('0'+i)) + `}`
	}
	store.items["aimimd.settings.v1"] = "{}"

	c.Prune(4, 2)

	left := 0
	for key := range store.items {
		if strings.HasPrefix(key, cachePrefix) {
			left++
		}
	}
	if left != 2 {
		t.Fatalf("Prune left %d entries, want 2", left)
	}
	if _, ok := store.items["aimimd.settings.v1"]; !ok {
		t.Fatal("Prune removed settings")
	}
	for _, source := range []string{"block-a", "block-b", "block-c", "block-d"} {
		if _, ok := store.items[c.Key(source)]; ok {
			t.Fatalf("Prune kept the old %s", source)
		}
	}
	for _, source := range []string{"block-e", "block-f"} {
		if _, ok := store.items[c.Key(source)]; !ok {
			t.Fatalf("Prune dropped the newer %s", source)
		}
	}
}

func TestPruneLeavesACacheUnderTheLimitAlone(t *testing.T) {
	store := newMemStore()
	c := Cache{Store: store, Model: DefaultModel}
	for i := 0; i < 3; i++ {
		_ = c.Put("one-"+string(rune('a'+i)), "一")
	}
	c.Prune(4, 2)
	if len(store.items) != 3 {
		t.Fatalf("Prune dropped entries under the limit: %d left", len(store.items))
	}
}

func TestCacheClearOnlyDropsTranslations(t *testing.T) {
	store := newMemStore()
	c := Cache{Store: store, Model: DefaultModel}
	_ = c.Put("one", "一")
	_ = c.Put("two", "二")
	store.items["aimimd.settings.v1"] = "{}"
	store.items["aimimd.tree.v1.abc"] = "{}"

	if dropped := c.Clear(); dropped != 2 {
		t.Fatalf("Clear dropped %d, want 2", dropped)
	}
	if _, ok := store.items["aimimd.settings.v1"]; !ok {
		t.Fatal("Clear removed settings")
	}
	if _, ok := store.items["aimimd.tree.v1.abc"]; !ok {
		t.Fatal("Clear removed a workspace cache")
	}
	if _, ok := c.Get("one"); ok {
		t.Fatal("translation survived Clear")
	}
}
