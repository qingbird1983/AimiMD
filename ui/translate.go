package ui

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/markdown"
	"aimimd/internal/session"
	"aimimd/internal/translate"
	"aimimd/locales"
)

const (
	translateBaseURLEnv = "AIIMD_TRANSLATE_BASE_URL"
	translateModelEnv   = "AIIMD_TRANSLATE_MODEL"
	translateAPIKeyEnv  = "AIIMD_TRANSLATE_API_KEY"
)

// translateConfig merges the environment over stored settings, falling back to
// the built-in DeepSeek defaults so a fresh install works after only a key.
func (st *AppState) translateConfig() translate.Config {
	s := st.Settings.GetUntracked()
	return translate.Config{
		BaseURL: firstNonEmpty(os.Getenv(translateBaseURLEnv), s.TranslateBaseURL, translate.DefaultBaseURL),
		Model:   firstNonEmpty(os.Getenv(translateModelEnv), s.TranslateModel, translate.DefaultModel),
		APIKey:  firstNonEmpty(os.Getenv(translateAPIKeyEnv), s.TranslateAPIKey),
	}
}

func (st *AppState) setTranslateField(fn func(*session.Settings)) {
	st.UpdateSettingsLive(fn)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func translateEngineOf(s session.Settings) string {
	if s.TranslateEngine == translate.EngineLLM {
		return translate.EngineLLM
	}
	return translate.EngineFree
}

func freeProviderOf(s session.Settings) translate.FreeProvider {
	switch s.TranslateFreeProvider {
	case "microsoft":
		return translate.FreeMicrosoft
	case "yandex":
		return translate.FreeYandex
	case "iciba":
		return translate.FreeICiba
	default:
		return translate.FreeGoogle
	}
}

func (st *AppState) translateEngine() string {
	return translateEngineOf(st.Settings.Get())
}

func (st *AppState) freeProvider() translate.FreeProvider {
	return freeProviderOf(st.Settings.Get())
}

func (st *AppState) translateEngineUntracked() string {
	return translateEngineOf(st.Settings.GetUntracked())
}

func (st *AppState) freeProviderUntracked() translate.FreeProvider {
	return freeProviderOf(st.Settings.GetUntracked())
}

func (st *AppState) translationCache(engine string, provider translate.FreeProvider, cfg translate.Config) translate.Cache {
	model := cfg.Model
	cacheEngine := engine
	if engine == translate.EngineFree {
		model = ""
		cacheEngine = translate.EngineFree + ":" + string(provider)
	}
	return translate.Cache{
		Store:    st.CX.Storage(),
		Engine:   cacheEngine,
		Model:    model,
		Language: translate.LanguageChinese,
	}
}

// RequestTranslate is the toolbar and shortcut entry. It confirms the network
// notice once, then starts or focuses the translated view.
func (st *AppState) RequestTranslate() {
	if st.TranslateMode.GetUntracked() {
		st.ExitTranslate()
		return
	}
	if st.Doc.GetUntracked() == nil {
		return
	}
	if st.translateEngineUntracked() == translate.EngineLLM && !st.translateConfig().Configured() {
		st.ShowError(locales.TranslateNotConfigured(st.CX))
		st.SettingsTab.Set("translation")
		st.OpenSettings()
		return
	}
	st.StartTranslate()
}

// StartTranslate builds the read-only translated view and fills blocks that
// are already cached before sending the rest, one at a time, in the background.
func (st *AppState) StartTranslate() {
	doc := st.Doc.GetUntracked()
	idx := st.DocIndex.GetUntracked()
	if doc == nil || len(idx.Blocks) == 0 {
		return
	}
	engine := st.translateEngineUntracked()
	provider := st.freeProviderUntracked()
	cfg := st.translateConfig()
	if engine == translate.EngineLLM && !cfg.Configured() {
		st.ShowError(locales.TranslateNotConfigured(st.CX))
		return
	}

	st.stopTranslate()
	st.translateSeq++
	seq := st.translateSeq
	ctx, cancel := context.WithCancel(context.Background())
	st.translateCancel = cancel
	st.translatePrevTop = st.TopBlock.GetUntracked()

	segs := translate.NewSegments(idx.Blocks)
	cache := st.translationCache(engine, provider, cfg)
	pending := make([]int, 0, len(segs))
	cached := 0
	for i := range segs {
		if !translate.Translatable(segs[i].Block.Kind) {
			continue
		}
		if text, ok := cache.Get(segs[i].Source); ok {
			segs[i].Apply(text)
			cached++
			continue
		}
		pending = append(pending, i)
	}
	if len(pending) == 0 && cached == 0 {
		st.ShowError(locales.TranslateNothing(st.CX))
		return
	}

	st.CX.Batch(func() {
		st.TranslateMode.Set(true)
		st.TranslateSegments.Set(segs)
		st.TranslatedHeadings.Set(translatedHeadings(segs))
		st.TranslatedNotes.Set(markdown.ExtractFootnotes(translatedBlocks(segs)))
		st.TranslateDone.Set(0)
		st.TranslateTotal.Set(len(pending))
		st.TranslateBusy.Set(len(pending) > 0)
		st.TranslateFailures.Set(map[int]string{})
		st.FindOpen.Set(false)
	})

	if len(pending) == 0 {
		st.Toaster.Show(infoToast(locales.TranslateAllCached(st.CX)))
		return
	}
	title := strings.TrimSuffix(filepath.Base(doc.Path), filepath.Ext(doc.Path))
	go st.runTranslation(ctx, seq, cfg, segs, pending, title, engine, provider)
}

// runTranslation sends one block at a time so rate limits stay predictable and
// each finished block can appear immediately. The free engine falls back to the
// configured LLM for the rest of the run on its first failure.
func (st *AppState) runTranslation(ctx context.Context, seq int64, cfg translate.Config,
	segs []translate.Segment, pending []int, title, engine string, provider translate.FreeProvider) {
	free := translate.NewFreeClient(provider)
	llm := translate.NewClient(cfg)
	freeCache := st.translationCache(translate.EngineFree, provider, cfg)
	llmCache := st.translationCache(translate.EngineLLM, provider, cfg)
	useLLM := engine == translate.EngineLLM
	fallbackNotified := false
	// One trim per run, on the UI thread, instead of a full sweep after each block.
	defer func() {
		st.CX.Post(func() {
			freeCache.Trim()
			llmCache.Trim()
		})
	}()

	for k, i := range pending {
		if ctx.Err() != nil {
			return
		}
		section := sectionTitle(segs, i)
		usedLLM := useLLM
		var text string
		var err error
		if usedLLM {
			text, err = llm.Translate(ctx, title, section, segs[i].Source)
		} else {
			text, err = free.Translate(ctx, title, section, segs[i].Source)
		}
		if err != nil && !usedLLM && cfg.Configured() {
			usedLLM = true
			useLLM = true
			if !fallbackNotified {
				fallbackNotified = true
				st.CX.Post(func() {
					if st.translateSeq == seq {
						st.Toaster.Show(infoToast(locales.TranslateFallback(st.CX)))
					}
				})
			}
			text, err = llm.Translate(ctx, title, section, segs[i].Source)
		}
		// Without an LLM to fall back to, one free failure ends the run instead
		// of waiting out the same timeout for every remaining block. Mark the
		// blocks that never ran as failed so RetryFailed can finish the job.
		if err != nil && !usedLLM && !cfg.Configured() {
			rest := pending[k+1:]
			st.CX.Post(func() {
				if st.translateSeq != seq || !st.TranslateMode.GetUntracked() {
					return
				}
				st.failRemaining(i, rest, err)
			})
			return
		}
		cache := freeCache
		if usedLLM {
			cache = llmCache
		}
		st.CX.Post(func() {
			if st.translateSeq != seq || !st.TranslateMode.GetUntracked() {
				return
			}
			if err != nil {
				st.recordTranslationFailure(i, err)
				return
			}
			_ = cache.Put(segs[i].Source, text)
			st.applyTranslation(i, text, true)
		})
	}
}

// applyTranslation writes one block's text. Today every block arrives whole, so
// done is always true; a future streaming client calls it repeatedly with
// done=false and only the final call advances the progress.
func (st *AppState) applyTranslation(block int, text string, done bool) {
	cur := st.TranslateSegments.GetUntracked()
	if block < 0 || block >= len(cur) {
		return
	}
	next := append([]translate.Segment(nil), cur...)
	next[block].Apply(text)
	st.TranslateSegments.Set(next)
	// An outline only changes when a heading finishes; end notes only change
	// when a footnote definition finishes. Recomputing both for every paragraph
	// made long documents quadratic.
	switch next[block].Block.Kind {
	case markdown.KindHeading:
		st.TranslatedHeadings.Set(translatedHeadings(next))
	case markdown.KindFootnote:
		st.TranslatedNotes.Set(markdown.ExtractFootnotes(translatedBlocks(next)))
	}
	if done {
		st.finishTranslationBlock()
	}
}

func (st *AppState) recordTranslationFailure(block int, err error) {
	cur := st.TranslateSegments.GetUntracked()
	if block >= 0 && block < len(cur) {
		next := append([]translate.Segment(nil), cur...)
		next[block].Failed = true
		st.TranslateSegments.Set(next)
	}
	failures := st.TranslateFailures.GetUntracked()
	failures[block] = err.Error()
	st.TranslateFailures.Set(cloneFailures(failures))
	st.finishTranslationBlock()
}

// failRemaining records the failing block and every block the stopped run never
// reached, so progress completes and RetryFailed resends all of them.
func (st *AppState) failRemaining(block int, rest []int, err error) {
	cur := st.TranslateSegments.GetUntracked()
	next := append([]translate.Segment(nil), cur...)
	failures := cloneFailures(st.TranslateFailures.GetUntracked())
	msg := err.Error()
	mark := func(i int) {
		if i >= 0 && i < len(next) {
			next[i].Failed = true
			failures[i] = msg
		}
	}
	mark(block)
	for _, i := range rest {
		mark(i)
	}
	st.TranslateSegments.Set(next)
	st.TranslateFailures.Set(failures)
	st.TranslateDone.Set(st.TranslateDone.GetUntracked() + 1 + len(rest))
	st.TranslateBusy.Set(false)
}

func (st *AppState) finishTranslationBlock() {
	done := st.TranslateDone.GetUntracked() + 1
	st.TranslateDone.Set(done)
	if done >= st.TranslateTotal.GetUntracked() {
		segs := st.TranslateSegments.GetUntracked()
		st.TranslatedHeadings.Set(translatedHeadings(segs))
		st.TranslatedNotes.Set(markdown.ExtractFootnotes(translatedBlocks(segs)))
		st.TranslateBusy.Set(false)
		if len(st.TranslateFailures.GetUntracked()) == 0 {
			st.Toaster.Show(infoToast(locales.TranslateDone(st.CX)))
		}
	}
}

// RetryFailed resends only the blocks that failed, keeping finished ones.
func (st *AppState) RetryFailed() {
	failures := st.TranslateFailures.GetUntracked()
	if len(failures) == 0 {
		return
	}
	idx := st.DocIndex.GetUntracked()
	segs := st.TranslateSegments.GetUntracked()
	if len(idx.Blocks) != len(segs) {
		return
	}
	pending := make([]int, 0, len(failures))
	for i := range failures {
		if i >= 0 && i < len(segs) && translate.Translatable(segs[i].Block.Kind) {
			pending = append(pending, i)
		}
	}
	if len(pending) == 0 {
		return
	}
	engine := st.translateEngineUntracked()
	provider := st.freeProviderUntracked()
	cfg := st.translateConfig()
	if engine == translate.EngineLLM && !cfg.Configured() {
		return
	}

	st.stopTranslate()
	st.translateSeq++
	seq := st.translateSeq
	ctx, cancel := context.WithCancel(context.Background())
	st.translateCancel = cancel

	st.CX.Batch(func() {
		st.TranslateFailures.Set(map[int]string{})
		st.TranslateDone.Set(0)
		st.TranslateTotal.Set(len(pending))
		st.TranslateBusy.Set(true)
	})
	title := ""
	if doc := st.Doc.GetUntracked(); doc != nil {
		title = strings.TrimSuffix(filepath.Base(doc.Path), filepath.Ext(doc.Path))
	}
	go st.runTranslation(ctx, seq, cfg, segs, pending, title, engine, provider)
}

func (st *AppState) stopTranslate() {
	if st.translateCancel != nil {
		st.translateCancel()
		st.translateCancel = nil
	}
	st.translateSeq++
}

// ExitTranslate drops the reading layer and restores the source scroll position.
func (st *AppState) ExitTranslate() {
	if !st.TranslateMode.GetUntracked() {
		return
	}
	st.discardTranslation()
	top := st.translatePrevTop
	st.CX.AfterFunc(20*time.Millisecond, func() {
		st.PreviewListRef.ScrollToIndexAt(top, 0, 0, false)
	})
}

// discardTranslation drops the translated layer without touching scroll, for
// when the document itself is being replaced.
func (st *AppState) discardTranslation() {
	st.stopTranslate()
	if !st.TranslateMode.GetUntracked() {
		return
	}
	st.CX.Batch(func() {
		st.TranslateMode.Set(false)
		st.TranslateSegments.Set(nil)
		st.TranslatedHeadings.Set(nil)
		st.TranslatedNotes.Set(nil)
		st.TranslateDone.Set(0)
		st.TranslateTotal.Set(0)
		st.TranslateBusy.Set(false)
		st.TranslateFailures.Set(map[int]string{})
	})
}

// ClearTranslationCache drops every cached translation and reports how many.
func (st *AppState) ClearTranslationCache() {
	dropped := st.translationCache(st.translateEngineUntracked(), st.freeProviderUntracked(), st.translateConfig()).Clear()
	st.Toaster.Show(infoToast(locales.TranslateCacheCleared(st.CX) + " (" + strconv.Itoa(dropped) + ")"))
}

// TestTranslateConnection sends a short sample through the configured endpoint.
func (st *AppState) TestTranslateConnection() {
	engine := st.translateEngineUntracked()
	provider := st.freeProviderUntracked()
	cfg := st.translateConfig()
	if engine == translate.EngineLLM && !cfg.Configured() {
		st.ShowError(locales.TranslateNotConfigured(st.CX))
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var err error
		if engine == translate.EngineFree {
			_, err = translate.NewFreeClient(provider).Translate(ctx, "", "", "Hello")
		} else {
			_, err = translate.NewClient(cfg).Translate(ctx, "", "", "Hello")
		}
		st.CX.Post(func() {
			if err != nil {
				st.ShowError(locales.TranslateTestFailed(st.CX) + " · " + err.Error())
				return
			}
			st.Toaster.Show(infoToast(locales.TranslateTestOK(st.CX)))
		})
	}()
}

// translatedBlocks returns one block per source block with its translated text
// in Source. Untranslated blocks fall back to their original text.
func translatedBlocks(segs []translate.Segment) []markdown.Block {
	out := make([]markdown.Block, len(segs))
	for i, s := range segs {
		b := s.Block
		if s.Translated != "" {
			b.Source = s.Translated
		}
		out[i] = b
	}
	return out
}

// translatedHeadings recomputes outline titles from the translated headings,
// keeping each heading's block index and level.
func translatedHeadings(segs []translate.Segment) []markdown.Heading {
	out := make([]markdown.Heading, 0)
	for i, s := range segs {
		if s.Block.Kind != markdown.KindHeading {
			continue
		}
		title := s.Block.Title
		if s.Translated != "" && s.Translated != s.Source {
			if parsed := markdown.Parse(s.Translated); len(parsed.Headings) > 0 {
				title = parsed.Headings[0].Title
			}
		}
		out = append(out, markdown.Heading{
			BlockIndex: i,
			Line:       s.Block.StartLine,
			Level:      s.Block.Level,
			Title:      title,
		})
	}
	return out
}

// sectionTitle is the nearest heading above block i, used as prompt context.
func sectionTitle(segs []translate.Segment, block int) string {
	for i := block - 1; i >= 0; i-- {
		if segs[i].Block.Kind == markdown.KindHeading {
			return segs[i].Block.Title
		}
	}
	return ""
}

func cloneFailures(in map[int]string) map[int]string {
	out := make(map[int]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// outlineHeadings is the outline source: translated titles in translation
// mode, the source headings otherwise.
func (st *AppState) outlineHeadings() []markdown.Heading {
	if st.TranslateMode.Get() {
		if hs := st.TranslatedHeadings.Get(); len(hs) > 0 {
			return hs
		}
	}
	return st.DocIndex.Get().Headings
}

// effectiveViewMode treats the translated layer as read mode so outline jumps
// and find target the visible list.
func (st *AppState) effectiveViewMode() session.ViewMode {
	if st.TranslateMode.Get() {
		return session.ViewRead
	}
	return st.Settings.Get().ViewMode
}

func infoToast(msg string) nsui.ToastContent {
	return nsui.ToastContent{Type: nsui.ToastInfo, Title: msg, Duration: 3 * time.Second}
}
