package workspace

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"aimimd/internal/document"
)

var (
	ErrInvalidName = errors.New("invalid file or folder name")
	ErrAlreadyExists = os.ErrExist
)

// Entry represents a folder or Markdown file inside a workspace.
type Entry struct {
	Name          string
	DisplayName   string
	Path          string
	RelPath       string
	IsDir         bool
	ModTime       time.Time
	Size          int64
	Children      []*Entry
	MarkdownCount int
	PreviewNames  []string
}

// Crumb is one segment in the header breadcrumb bar.
type Crumb struct {
	Name  string
	Path  string
	IsDir bool
}

// Workspace holds the scanned directory tree of an opened folder.
type Workspace struct {
	Root          string
	Name          string
	Children      []*Entry
	MarkdownCount int
	byPath        map[string]*Entry
}

// IsMarkdownFile reports whether name has a supported Markdown extension.
func IsMarkdownFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".mdown", ".mkd":
		return true
	default:
		return false
	}
}

// TrimMarkdownExt removes a known Markdown extension for compact UI display.
func TrimMarkdownExt(name string) string {
	if !IsMarkdownFile(name) {
		return name
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if base == "" {
		return name
	}
	return base
}

// Scan recursively reads root into a Workspace tree containing only folders
// that hold Markdown somewhere below them and the Markdown files themselves,
// skipping hidden entries and node_modules.
func Scan(root string) (*Workspace, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	absRoot = filepath.Clean(absRoot)
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("workspace root is not a directory")
	}

	ws := &Workspace{
		Root:   absRoot,
		Name:   filepath.Base(absRoot),
		byPath: make(map[string]*Entry),
	}
	children, mdCount, _ := scanDir(absRoot, absRoot, ws.byPath)
	ws.Children = children
	ws.MarkdownCount = mdCount
	return ws, nil
}

func scanDir(root, dir string, byPath map[string]*Entry) ([]*Entry, int, []string) {
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return nil, 0, nil
	}
	var dirs, files []*Entry
	totalMD := 0
	var previewNames []string

	for _, de := range dirEntries {
		name := de.Name()
		if shouldIgnore(name) {
			continue
		}
		full := filepath.Join(dir, name)
		rel, _ := filepath.Rel(root, full)
		rel = filepath.ToSlash(rel)
		info, infoErr := de.Info()
		var modTime time.Time
		var size int64
		if infoErr == nil {
			modTime = info.ModTime()
			size = info.Size()
		}

		if de.IsDir() {
			children, subMD, subPreviews := scanDir(root, full, byPath)
			if subMD == 0 {
				// Nothing readable lives below it: keep it out of the tree.
				continue
			}
			entry := &Entry{
				Name:          name,
				DisplayName:   name,
				Path:          full,
				RelPath:       rel,
				IsDir:         true,
				ModTime:       modTime,
				Children:      children,
				MarkdownCount: subMD,
				PreviewNames:  subPreviews,
			}
			dirs = append(dirs, entry)
			byPath[normKey(full)] = entry
			totalMD += subMD
			continue
		}

		if !IsMarkdownFile(name) {
			continue
		}
		entry := &Entry{
			Name:        name,
			DisplayName: TrimMarkdownExt(name),
			Path:        full,
			RelPath:     rel,
			IsDir:       false,
			ModTime:     modTime,
			Size:        size,
		}
		files = append(files, entry)
		byPath[normKey(full)] = entry
		totalMD++
	}

	sortEntries(dirs)
	sortEntries(files)

	for _, f := range files {
		if len(previewNames) < 3 {
			previewNames = append(previewNames, f.DisplayName)
		}
	}
	if len(previewNames) < 3 {
		for _, d := range dirs {
			for _, p := range d.PreviewNames {
				if len(previewNames) >= 3 {
					break
				}
				previewNames = append(previewNames, p)
			}
		}
	}

	out := make([]*Entry, 0, len(dirs)+len(files))
	out = append(out, dirs...)
	out = append(out, files...)
	return out, totalMD, previewNames
}

func sortEntries(entries []*Entry) {
	sort.Slice(entries, func(i, j int) bool {
		a := strings.ToLower(entries[i].Name)
		b := strings.ToLower(entries[j].Name)
		if a != b {
			return a < b
		}
		return entries[i].Name < entries[j].Name
	})
}

func shouldIgnore(name string) bool {
	if name == "" || strings.HasPrefix(name, ".") {
		return true
	}
	return strings.EqualFold(name, "node_modules")
}

func normKey(p string) string {
	return strings.ToLower(filepath.Clean(p))
}

// EntriesIn returns the direct children of dirPath inside ws.
// If dirPath is empty or equals ws.Root, root children are returned.
func (ws *Workspace) EntriesIn(dirPath string) []*Entry {
	if ws == nil {
		return nil
	}
	if dirPath == "" || normKey(dirPath) == normKey(ws.Root) {
		return ws.Children
	}
	if e, ok := ws.byPath[normKey(dirPath)]; ok && e.IsDir {
		return e.Children
	}
	return nil
}

// Find returns the entry matching path, if present in the scanned workspace.
func (ws *Workspace) Find(path string) *Entry {
	if ws == nil || path == "" {
		return nil
	}
	return ws.byPath[normKey(path)]
}

// Breadcrumbs builds the path segments from root to target.
// If root is empty or target is outside root, it returns a single-file trail.
func Breadcrumbs(root, target string, targetIsDir bool) []Crumb {
	if target == "" {
		if root == "" {
			return nil
		}
		cleanRoot := filepath.Clean(root)
		return []Crumb{{Name: filepath.Base(cleanRoot), Path: cleanRoot, IsDir: true}}
	}

	cleanTarget := filepath.Clean(target)
	if root == "" {
		return []Crumb{{
			Name:  displayCrumbName(filepath.Base(cleanTarget), targetIsDir),
			Path:  cleanTarget,
			IsDir: targetIsDir,
		}}
	}

	cleanRoot := filepath.Clean(root)
	rel, err := filepath.Rel(cleanRoot, cleanTarget)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return []Crumb{{
			Name:  displayCrumbName(filepath.Base(cleanTarget), targetIsDir),
			Path:  cleanTarget,
			IsDir: targetIsDir,
		}}
	}

	crumbs := []Crumb{{Name: filepath.Base(cleanRoot), Path: cleanRoot, IsDir: true}}
	if rel == "." {
		return crumbs
	}

	parts := strings.Split(filepath.ToSlash(rel), "/")
	cur := cleanRoot
	for i, part := range parts {
		cur = filepath.Join(cur, part)
		isLast := i == len(parts)-1
		isDir := !isLast || targetIsDir
		crumbs = append(crumbs, Crumb{
			Name:  displayCrumbName(part, isDir),
			Path:  cur,
			IsDir: isDir,
		})
	}
	return crumbs
}

func displayCrumbName(name string, isDir bool) string {
	if isDir {
		return name
	}
	return TrimMarkdownExt(name)
}

// CreateFile creates a new Markdown file in dir with initialContent.
// If name has no recognized Markdown extension, ".md" is appended.
func CreateFile(dir, name, initialContent string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if err := validateName(trimmed); err != nil {
		return "", err
	}
	if !IsMarkdownFile(trimmed) {
		trimmed += ".md"
	}
	target := filepath.Join(dir, trimmed)
	if _, err := os.Stat(target); err == nil {
		return "", ErrAlreadyExists
	}
	if err := os.WriteFile(target, []byte(initialContent), 0o644); err != nil {
		return "", err
	}
	return target, nil
}

// CreateFolder creates a new subdirectory under dir.
func CreateFolder(dir, name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if err := validateName(trimmed); err != nil {
		return "", err
	}
	target := filepath.Join(dir, trimmed)
	if _, err := os.Stat(target); err == nil {
		return "", ErrAlreadyExists
	}
	if err := os.Mkdir(target, 0o755); err != nil {
		return "", err
	}
	return target, nil
}

// Rename renames oldPath to newName within the same parent directory.
func Rename(oldPath, newName string) (string, error) {
	trimmed := strings.TrimSpace(newName)
	if err := validateName(trimmed); err != nil {
		return "", err
	}
	parent := filepath.Dir(oldPath)
	newPath := filepath.Join(parent, trimmed)
	if oldPath == newPath {
		return newPath, nil
	}
	// Allow case-only rename on Windows while rejecting collisions with other files.
	if !strings.EqualFold(oldPath, newPath) {
		if _, err := os.Stat(newPath); err == nil {
			return "", ErrAlreadyExists
		}
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		return "", err
	}
	return newPath, nil
}

// Duplicate copies src to a "name 副本" sibling, preserving the extension,
// and returns the new path.
func Duplicate(src string) (string, error) {
	info, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(src)
	base := filepath.Base(src)
	stem, ext := base, ""
	if !info.IsDir() {
		ext = filepath.Ext(base)
		stem = strings.TrimSuffix(base, ext)
	}
	var target string
	for i := 1; i < 10000 && target == ""; i++ {
		name := stem + " 副本"
		if i > 1 {
			name += " " + itoa(i)
		}
		candidate := filepath.Join(dir, name+ext)
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			target = candidate
		}
	}
	if target == "" {
		return "", ErrAlreadyExists
	}
	if info.IsDir() {
		if err := copyDir(src, target); err != nil {
			return "", err
		}
	} else {
		data, err := os.ReadFile(src)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(target, data, info.Mode().Perm()); err != nil {
			return "", err
		}
	}
	return target, nil
}

func copyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.Mkdir(dst, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		s := filepath.Join(src, e.Name())
		d := filepath.Join(dst, e.Name())
		if e.IsDir() {
			if err := copyDir(s, d); err != nil {
				return err
			}
			continue
		}
		data, err := os.ReadFile(s)
		if err != nil {
			return err
		}
		perm := os.FileMode(0o644)
		if info, err := e.Info(); err == nil {
			perm = info.Mode().Perm()
		}
		if err := os.WriteFile(d, data, perm); err != nil {
			return err
		}
	}
	return nil
}

// Move moves src into destDir, keeping its name.
func Move(src, destDir string) (string, error) {
	if strings.EqualFold(filepath.Clean(filepath.Dir(src)), filepath.Clean(destDir)) {
		return src, nil
	}
	target := filepath.Join(destDir, filepath.Base(src))
	if _, err := os.Stat(target); err == nil {
		return "", ErrAlreadyExists
	}
	if err := os.Rename(src, target); err != nil {
		return "", err
	}
	return target, nil
}

// ReadHead reads up to maxBytes from path and decodes it to UTF-8 for fast
// library card previews without loading entire large files.
func ReadHead(path string, maxBytes int) (string, error) {
	if maxBytes <= 0 {
		maxBytes = 2048
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	buf := make([]byte, maxBytes)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", err
	}
	raw := buf[:n]
	// Avoid splitting a UTF-16 code unit on odd byte truncation.
	if len(raw) >= 2 && ((raw[0] == 0xFF && raw[1] == 0xFE) || (raw[0] == 0xFE && raw[1] == 0xFF)) {
		if len(raw)%2 != 0 {
			raw = raw[:len(raw)-1]
		}
	}
	decoded, _, _ := document.Decode(raw)
	return decoded, nil
}

// NextAvailableFileName returns an unused Markdown filename in dir based on base
// (e.g. "未命名.md", "未命名 2.md").
func NextAvailableFileName(dir, base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "Untitled"
	}
	base = TrimMarkdownExt(base)
	candidate := base + ".md"
	if _, err := os.Stat(filepath.Join(dir, candidate)); os.IsNotExist(err) {
		return candidate
	}
	for i := 2; i < 10000; i++ {
		candidate = base + " " + itoa(i) + ".md"
		if _, err := os.Stat(filepath.Join(dir, candidate)); os.IsNotExist(err) {
			return candidate
		}
	}
	return base + ".md"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func validateName(name string) error {
	if name == "" || name == "." || name == ".." {
		return ErrInvalidName
	}
	if strings.ContainsAny(name, `/\:*?"<>|`) {
		return ErrInvalidName
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return ErrInvalidName
	}
	return nil
}
