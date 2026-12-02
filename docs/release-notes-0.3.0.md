# AimiMD 0.3.0

### Added
- **In-app updates**: About now has Check for Updates. Direct Windows builds use WinSparkle and the EdDSA-signed appcast published beside each release, so a newer installer can be downloaded and run from the app.
- **Document translation**: translate a whole foreign-language document into Simplified Chinese with a key-free endpoint by default — Google, Microsoft, Yandex or Kingsoft (爱词霸), switchable in Settings — or switch to any OpenAI-compatible LLM (DeepSeek preconfigured) for higher quality, one top-level block at a time. Finished blocks appear immediately; code, math, diagrams, images and front matter stay untouched.
- The free engines read the Windows system proxy, protect GitHub alert markers from translation, and fall back to the configured LLM for the rest of a run when they fail. Google is the default because it preserves Markdown best; Microsoft and Yandex rewrite some punctuation.
- Translation starts on the first click, with no confirmation dialog. Settings shows the free-source picker on the free engine and the endpoint/model/key rows only on the LLM engine.
- Translation is a read-only reading layer: it never writes to the file, and returning to the source restores the previous view mode and scroll position. The outline follows translated headings.
- Block-level cache keyed by engine, source text, model, language and prompt version, so only changed blocks are sent again and free/LLM results never mix. Clear it from Settings.
- Translation settings: engine (free/LLM), endpoint, model, API key, test connection and cache clearing. `AIIMD_TRANSLATE_BASE_URL`, `AIIMD_TRANSLATE_MODEL` and `AIIMD_TRANSLATE_API_KEY` override the LLM fields.
- `Ctrl+T` and a toolbar button toggle translation; the first click starts immediately.
- Translation progress (`done/total`) and the failed-block retry sit left of the translate button; the translated page carries only the document.
- Toasts now appear at the top center, and every icon button uses the same tooltip bubble.
- DeepSeek defaults follow the current official API: base URL `https://api.deepseek.com` (no `/v1`), model `deepseek-flash`; thinking mode is disabled explicitly so translation output is not spent on reasoning.
- `docs/fixtures/translation-syntax.md` as the translation fixture, covered by `TestTranslateReadingLayerAndCache`.

### Known limitations
- The API key is stored in plain text in local settings; environment variables avoid keeping it on disk.
- Blocks are translated without surrounding paragraphs; only the document and section titles provide context.
- The cache has no automatic eviction yet; clear it from Settings.
