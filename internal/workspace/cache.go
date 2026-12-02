package workspace

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
)

// CacheKey names one root's persisted scan.
func CacheKey(root string) string {
	sum := sha1.Sum([]byte(strings.ToLower(filepath.Clean(root))))
	return "aimimd.tree.v1." + hex.EncodeToString(sum[:])
}

// EncodeCache serializes a scanned workspace for the next launch.
func EncodeCache(ws *Workspace) (string, error) {
	b, err := json.Marshal(ws)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// DecodeCache restores a cached workspace and rebuilds its path index.
func DecodeCache(raw string) (*Workspace, error) {
	var ws Workspace
	if err := json.Unmarshal([]byte(raw), &ws); err != nil {
		return nil, err
	}
	if ws.Root == "" {
		return nil, errors.New("workspace cache has no root")
	}
	ws.RebuildIndex()
	return &ws, nil
}

// RebuildIndex recreates the path lookup after DecodeCache or a fresh scan.
func (ws *Workspace) RebuildIndex() {
	ws.byPath = make(map[string]*Entry)
	var walk func([]*Entry)
	walk = func(entries []*Entry) {
		for _, e := range entries {
			if e == nil {
				continue
			}
			ws.byPath[normKey(e.Path)] = e
			walk(e.Children)
		}
	}
	walk(ws.Children)
}
