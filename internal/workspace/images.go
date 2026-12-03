package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const maxImageBytes = 10 << 20

var imageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true,
	".gif": true, ".webp": true, ".svg": true,
}

// ImportImages copies sources into the document's assets folder and returns
// their document-relative Markdown paths. A failed import removes the copies
// it already made.
func ImportImages(docPath string, sources []string) ([]string, error) {
	if strings.TrimSpace(docPath) == "" {
		return nil, fmt.Errorf("document has no path")
	}
	if len(sources) == 0 {
		return nil, nil
	}
	dir := filepath.Join(filepath.Dir(docPath), "assets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	var out, created []string
	cleanup := func() {
		for _, p := range created {
			_ = os.Remove(p)
		}
	}
	for _, src := range sources {
		ext := strings.ToLower(filepath.Ext(src))
		if !imageExts[ext] {
			cleanup()
			return nil, fmt.Errorf("%s: not a supported image", filepath.Base(src))
		}
		info, err := os.Stat(src)
		if err != nil {
			cleanup()
			return nil, err
		}
		if !info.Mode().IsRegular() {
			cleanup()
			return nil, fmt.Errorf("%s: not a file", filepath.Base(src))
		}
		if info.Size() > maxImageBytes {
			cleanup()
			return nil, fmt.Errorf("%s: larger than 10 MiB", filepath.Base(src))
		}
		dst := filepath.Join(dir, filepath.Base(src))
		if !sameAssetFile(dst, src, info) {
			if _, err := os.Stat(dst); err == nil {
				dst, err = uniqueAssetPath(dir, filepath.Base(src))
				if err != nil {
					cleanup()
					return nil, err
				}
			}
			data, err := os.ReadFile(src)
			if err != nil {
				cleanup()
				return nil, err
			}
			if err := os.WriteFile(dst, data, 0o644); err != nil {
				cleanup()
				return nil, err
			}
			created = append(created, dst)
		}
		out = append(out, "assets/"+filepath.Base(dst))
	}
	return out, nil
}

func sameAssetFile(dst, src string, srcInfo os.FileInfo) bool {
	if strings.EqualFold(filepath.Clean(dst), filepath.Clean(src)) {
		return true
	}
	if dstInfo, err := os.Stat(dst); err == nil && srcInfo != nil {
		return os.SameFile(dstInfo, srcInfo)
	}
	return false
}

func uniqueAssetPath(dir, name string) (string, error) {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 2; i < 10000; i++ {
		candidate := fmt.Sprintf("%s %d%s", stem, i, ext)
		path := filepath.Join(dir, candidate)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return path, nil
		}
	}
	return "", fmt.Errorf("%s: too many copies in assets", name)
}
