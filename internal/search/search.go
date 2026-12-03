// Package search finds a literal string in Markdown files without building a
// persistent index: the caller supplies the files, the package reads them
// concurrently and returns bounded matches.
package search

import (
	"context"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"aimimd/internal/document"
)

// Options bound one search. Zero fields take the defaults below.
type Options struct {
	MaxMatches   int           // total matches kept; default 300
	MaxPerFile   int           // matches kept per file; default 3
	MaxFileBytes int64         // files larger than this are skipped; default 2 MiB
	Workers      int           // concurrent readers; default 4
	Timeout      time.Duration // whole search; default 8s
}

// Match is one hit line. Line is 1-based; Column is the rune offset of the hit
// inside Text.
type Match struct {
	Path   string
	Line   int
	Column int
	Text   string
}

// Result is what a search found. Truncated reports a limit was reached;
// Canceled reports the caller or the timeout stopped the scan early. Skipped
// counts files that were too large or could not be read.
type Result struct {
	Matches   []Match
	Truncated bool
	Canceled  bool
	Skipped   int
}

const (
	defaultMaxMatches   = 300
	defaultMaxPerFile   = 3
	defaultMaxFileBytes = 2 << 20
	defaultWorkers      = 4
	defaultTimeout      = 8 * time.Second
	displayRunes        = 120
)

// Search scans files for query, case-insensitively and literally. The returned
// matches keep the order of files and, inside a file, line order.
func Search(ctx context.Context, files []string, query string, opts Options) Result {
	query = strings.TrimSpace(query)
	if query == "" || len(files) == 0 {
		return Result{}
	}
	if opts.MaxMatches <= 0 {
		opts.MaxMatches = defaultMaxMatches
	}
	if opts.MaxPerFile <= 0 {
		opts.MaxPerFile = defaultMaxPerFile
	}
	if opts.MaxFileBytes <= 0 {
		opts.MaxFileBytes = defaultMaxFileBytes
	}
	if opts.Workers <= 0 {
		opts.Workers = defaultWorkers
	}
	if opts.Timeout <= 0 {
		opts.Timeout = defaultTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	lowerQuery := strings.ToLower(query)
	var (
		mu      sync.Mutex
		perFile []fileMatches
		total   atomic.Int32
		stop    atomic.Bool
		skipped atomic.Int32
	)
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < opts.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if stop.Load() || ctx.Err() != nil {
					continue
				}
				found, skip := scanFile(ctx, files[i], lowerQuery, opts, &stop)
				if skip {
					skipped.Add(1)
				}
				if len(found) == 0 {
					continue
				}
				if int(total.Add(int32(len(found)))) > opts.MaxMatches {
					stop.Store(true)
				}
				mu.Lock()
				perFile = append(perFile, fileMatches{index: i, matches: found})
				mu.Unlock()
			}
		}()
	}

feed:
	for i := range files {
		select {
		case jobs <- i:
		case <-ctx.Done():
			break feed
		}
	}
	close(jobs)
	wg.Wait()

	sort.Slice(perFile, func(i, j int) bool { return perFile[i].index < perFile[j].index })
	out := Result{Skipped: int(skipped.Load())}
	for _, f := range perFile {
		for _, m := range f.matches {
			if len(out.Matches) >= opts.MaxMatches {
				out.Truncated = true
				break
			}
			out.Matches = append(out.Matches, m)
		}
	}
	if ctx.Err() != nil {
		out.Canceled = true
	}
	return out
}

type fileMatches struct {
	index   int
	matches []Match
}

// scanFile returns the hits in one file, and whether the file was skipped.
func scanFile(ctx context.Context, path, lowerQuery string, opts Options, stop *atomic.Bool) ([]Match, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return nil, true
	}
	if info.Size() > opts.MaxFileBytes {
		return nil, true
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, true
	}
	text, _, _ := document.Decode(raw)

	var found []Match
	for n, line := range strings.Split(text, "\n") {
		if stop.Load() || ctx.Err() != nil {
			break
		}
		line = strings.TrimSuffix(line, "\r")
		at := strings.Index(strings.ToLower(line), lowerQuery)
		if at < 0 {
			continue
		}
		display, column := clipLine(line, at)
		found = append(found, Match{Path: path, Line: n + 1, Column: column, Text: display})
		if len(found) >= opts.MaxPerFile {
			break
		}
	}
	return found, false
}

// clipLine trims the line and, when it is longer than displayRunes, keeps a
// window around byte offset at. column is the hit's rune offset in the result.
func clipLine(line string, at int) (string, int) {
	raw := line
	line = strings.TrimSpace(line)
	at -= strings.Index(raw, line)
	at = min(max(at, 0), len(line))
	idx := utf8.RuneCountInString(line[:at])
	runes := []rune(line)
	if len(runes) <= displayRunes {
		return line, idx
	}
	start := idx - displayRunes/3
	if start < 0 {
		start = 0
	}
	end := start + displayRunes
	if end > len(runes) {
		end = len(runes)
		start = max(0, end-displayRunes)
	}
	prefix, suffix := "", ""
	if start > 0 {
		prefix = "…"
	}
	if end < len(runes) {
		suffix = "…"
	}
	return prefix + string(runes[start:end]) + suffix, idx - start + utf8.RuneCountInString(prefix)
}
