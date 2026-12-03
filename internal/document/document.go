package document

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

// Encoding describes the character encoding of a document on disk.
type Encoding string

const (
	EncodingUTF8        Encoding = "UTF-8"
	EncodingUTF8BOM     Encoding = "UTF-8 BOM"
	EncodingUTF16LE     Encoding = "UTF-16 LE"
	EncodingUTF16BE     Encoding = "UTF-16 BE"
	EncodingUnsupported Encoding = "unsupported"
)

// LineEnding describes the line break style preserved when saving a document.
type LineEnding string

const (
	LineEndingLF   LineEnding = "LF"
	LineEndingCRLF LineEnding = "CRLF"
	LineEndingCR   LineEnding = "CR"
)

var (
	// ErrExternalConflict is returned by Save when the file on disk was modified
	// externally since it was last read or saved by AimiMD.
	ErrExternalConflict = errors.New("file modified externally")
	// ErrReadOnlyEncoding is returned by Save when a file had an unsupported
	// encoding and must be saved via SaveAs (as UTF-8) instead of overwriting.
	ErrReadOnlyEncoding = errors.New("unsupported encoding is read-only; use SaveAs")
	// ErrNoPath is returned when Save is called on an untitled document.
	ErrNoPath = errors.New("document has no path")
)

// DiskSnapshot records the last known on-disk state of a document for external
// modification detection.
type DiskSnapshot struct {
	Exists  bool
	ModTime time.Time
	Size    int64
	Hash    [32]byte
}

// Document represents an open Markdown file in memory.
// Text always uses normalized LF line endings for editing; original Encoding
// and LineEnding are restored on save.
type Document struct {
	Path            string
	Text            string
	Encoding        Encoding
	LineEnding      LineEnding
	ReadOnly        bool
	Dirty           bool
	ExternalChanged bool
	Snapshot        DiskSnapshot
}

// Open reads a file from disk, detects its encoding and line endings,
// normalizes text to LF, and captures a disk snapshot.
func Open(path string) (*Document, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	decoded, enc, readOnly := Decode(raw)
	eol := DetectLineEnding(decoded)
	norm := normalizeLF(decoded)

	return &Document{
		Path:       path,
		Text:       norm,
		Encoding:   enc,
		LineEnding: eol,
		ReadOnly:   readOnly,
		Dirty:      false,
		Snapshot: DiskSnapshot{
			Exists:  true,
			ModTime: info.ModTime(),
			Size:    info.Size(),
			Hash:    sha256.Sum256(raw),
		},
	}, nil
}

// Decode converts raw file bytes into a Go UTF-8 string, identifying supported
// encodings (UTF-8, UTF-8 BOM, UTF-16 LE/BE with BOM). Other encodings are
// decoded lossily as read-only.
func Decode(raw []byte) (text string, enc Encoding, readOnly bool) {
	switch {
	case len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF:
		body := raw[3:]
		if utf8.Valid(body) {
			return string(body), EncodingUTF8BOM, false
		}
		return string(bytes.ToValidUTF8(body, []byte("\uFFFD"))), EncodingUnsupported, true

	case len(raw) >= 2 && raw[0] == 0xFF && raw[1] == 0xFE:
		body := raw[2:]
		if len(body)%2 != 0 {
			return string(bytes.ToValidUTF8(raw, []byte("\uFFFD"))), EncodingUnsupported, true
		}
		return decodeUTF16(body, binary.LittleEndian), EncodingUTF16LE, false

	case len(raw) >= 2 && raw[0] == 0xFE && raw[1] == 0xFF:
		body := raw[2:]
		if len(body)%2 != 0 {
			return string(bytes.ToValidUTF8(raw, []byte("\uFFFD"))), EncodingUnsupported, true
		}
		return decodeUTF16(body, binary.BigEndian), EncodingUTF16BE, false

	default:
		if utf8.Valid(raw) {
			return string(raw), EncodingUTF8, false
		}
		return string(bytes.ToValidUTF8(raw, []byte("\uFFFD"))), EncodingUnsupported, true
	}
}

// Encode serializes normalized LF text back to bytes using the specified
// Encoding and LineEnding.
func Encode(text string, enc Encoding, eol LineEnding) ([]byte, error) {
	if enc == EncodingUnsupported {
		return nil, ErrReadOnlyEncoding
	}
	withEOL := applyLineEnding(normalizeLF(text), eol)
	switch enc {
	case EncodingUTF8, "":
		return []byte(withEOL), nil
	case EncodingUTF8BOM:
		out := make([]byte, 3+len(withEOL))
		out[0], out[1], out[2] = 0xEF, 0xBB, 0xBF
		copy(out[3:], withEOL)
		return out, nil
	case EncodingUTF16LE:
		return encodeUTF16(withEOL, binary.LittleEndian), nil
	case EncodingUTF16BE:
		return encodeUTF16(withEOL, binary.BigEndian), nil
	default:
		return nil, fmt.Errorf("unknown encoding: %q", enc)
	}
}

// DetectLineEnding inspects text and returns the dominant line break style.
// Files with no line breaks default to LF.
func DetectLineEnding(s string) LineEnding {
	var crlf, lf, cr int
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\r':
			if i+1 < len(s) && s[i+1] == '\n' {
				crlf++
				i++
			} else {
				cr++
			}
		case '\n':
			lf++
		}
	}
	if crlf == 0 && lf == 0 && cr == 0 {
		return LineEndingLF
	}
	if crlf >= lf && crlf >= cr && crlf > 0 {
		return LineEndingCRLF
	}
	if cr > lf && cr > crlf {
		return LineEndingCR
	}
	return LineEndingLF
}

// CheckExternalChange compares the file currently on disk against snap.
// It checks ModTime and Size first; if either differs, it reads the file and
// compares SHA-256 hashes to avoid false positives when timestamps change
// without content changes.
func CheckExternalChange(path string, snap DiskSnapshot) (changed bool, deleted bool, err error) {
	if path == "" {
		return false, false, nil
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if snap.Exists {
				return true, true, nil
			}
			return false, false, nil
		}
		return false, false, err
	}
	if !snap.Exists {
		return true, false, nil
	}
	if info.ModTime().Equal(snap.ModTime) && info.Size() == snap.Size {
		return false, false, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, false, err
	}
	if sha256.Sum256(raw) == snap.Hash {
		return false, false, nil
	}
	return true, false, nil
}

// Save writes doc to disk atomically via a temporary file in the same directory.
// Unless force is true, it checks for external modifications first and returns
// ErrExternalConflict without overwriting if the file changed on disk.
func Save(doc *Document, force bool) error {
	if doc.Path == "" {
		return ErrNoPath
	}
	if doc.ReadOnly && doc.Encoding == EncodingUnsupported {
		return ErrReadOnlyEncoding
	}
	if !force && doc.Snapshot.Exists {
		changed, _, err := CheckExternalChange(doc.Path, doc.Snapshot)
		if err != nil {
			return err
		}
		if changed {
			doc.ExternalChanged = true
			return ErrExternalConflict
		}
	}
	data, err := Encode(doc.Text, doc.Encoding, doc.LineEnding)
	if err != nil {
		return err
	}
	if err := writeFileAtomic(doc.Path, data); err != nil {
		return err
	}
	info, err := os.Stat(doc.Path)
	if err != nil {
		return err
	}
	doc.Snapshot = DiskSnapshot{
		Exists:  true,
		ModTime: info.ModTime(),
		Size:    info.Size(),
		Hash:    sha256.Sum256(data),
	}
	doc.Dirty = false
	doc.ExternalChanged = false
	return nil
}

// SaveAs writes doc to a new path. If the document had an unsupported encoding,
// it switches to UTF-8 and clears ReadOnly.
func SaveAs(doc *Document, newPath string) error {
	if newPath == "" {
		return ErrNoPath
	}
	enc := doc.Encoding
	if enc == EncodingUnsupported || enc == "" {
		enc = EncodingUTF8
	}
	eol := doc.LineEnding
	if eol == "" {
		eol = LineEndingLF
	}
	data, err := Encode(doc.Text, enc, eol)
	if err != nil {
		return err
	}
	if err := writeFileAtomic(newPath, data); err != nil {
		return err
	}
	info, err := os.Stat(newPath)
	if err != nil {
		return err
	}
	doc.Path = newPath
	doc.Encoding = enc
	doc.LineEnding = eol
	doc.ReadOnly = false
	doc.Dirty = false
	doc.ExternalChanged = false
	doc.Snapshot = DiskSnapshot{
		Exists:  true,
		ModTime: info.ModTime(),
		Size:    info.Size(),
		Hash:    sha256.Sum256(data),
	}
	return nil
}

// Adopt points doc at newPath after the caller already wrote data there, so a
// save that let the platform write the bytes need not write them twice.
func Adopt(doc *Document, newPath string, data []byte, enc Encoding, eol LineEnding) error {
	if newPath == "" {
		return ErrNoPath
	}
	if enc == EncodingUnsupported || enc == "" {
		enc = EncodingUTF8
	}
	if eol == "" {
		eol = LineEndingLF
	}
	info, err := os.Stat(newPath)
	if err != nil {
		return err
	}
	doc.Path = newPath
	doc.Encoding = enc
	doc.LineEnding = eol
	doc.ReadOnly = false
	doc.Dirty = false
	doc.ExternalChanged = false
	doc.Snapshot = DiskSnapshot{
		Exists:  true,
		ModTime: info.ModTime(),
		Size:    info.Size(),
		Hash:    sha256.Sum256(data),
	}
	return nil
}

// Reload discards in-memory edits and refreshes doc from disk.
func Reload(doc *Document) error {
	fresh, err := Open(doc.Path)
	if err != nil {
		return err
	}
	*doc = *fresh
	return nil
}

// ConflictCopyPath builds a suggested sibling path for saving a conflicted copy
// without overwriting the externally modified file.
func ConflictCopyPath(path string, now time.Time) string {
	dir := filepath.Dir(path)
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(filepath.Base(path), ext)
	stamp := now.Format("20060102-150405")
	if ext == "" {
		ext = ".md"
	}
	return filepath.Join(dir, fmt.Sprintf("%s.conflict-%s%s", stem, stamp, ext))
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}

	tmp, err := os.CreateTemp(dir, ".aimimd-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Chmod(tmpPath, mode)

	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func normalizeLF(s string) string {
	if !strings.ContainsRune(s, '\r') {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func applyLineEnding(lf string, eol LineEnding) string {
	switch eol {
	case LineEndingCRLF:
		return strings.ReplaceAll(lf, "\n", "\r\n")
	case LineEndingCR:
		return strings.ReplaceAll(lf, "\n", "\r")
	default:
		return lf
	}
}

func decodeUTF16(b []byte, order binary.ByteOrder) string {
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = order.Uint16(b[i*2:])
	}
	return string(utf16.Decode(units))
}

func encodeUTF16(s string, order binary.ByteOrder) []byte {
	units := utf16.Encode([]rune(s))
	out := make([]byte, 2+len(units)*2)
	if order == binary.LittleEndian {
		out[0], out[1] = 0xFF, 0xFE
	} else {
		out[0], out[1] = 0xFE, 0xFF
	}
	for i, u := range units {
		order.PutUint16(out[2+i*2:], u)
	}
	return out
}
