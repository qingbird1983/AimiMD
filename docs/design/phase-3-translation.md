# 方案：AimiMD 第三轮（外文文档翻译阅读）

- 状态：已实施，所有者真机验收通过（2026-12-03）
- 日期：2026-12-03
- 何时读：接手 0.3.0 翻译功能，或查"译文为什么不写回文件、缓存键怎么算、流式回填预留在哪"时

前两轮方案见 [phase-1-markdown-editor.md](phase-1-markdown-editor.md) 与
[phase-2-reading-completeness.md](phase-2-reading-completeness.md)。

## 1. 目标

0.3.0 结束时，打开一篇外文 Markdown，点「翻译」就能在应用内读中文译文：

- 译文只作为阅读层，**不写回 `.md`，不产生新文件**；
- 按块缓存，同一文档再次打开时命中缓存，不再消耗 token；
- 翻译视图只读，同时禁用编辑器，避免原文与译文互相干扰；
- 大纲同步显示中文标题，点击仍跳到对应位置。

- 给谁用：所有者本人。
- 验收基准：`.agents/AimiMD语法覆盖验证/翻译演示.md`，实施第一步复制为
  `docs/fixtures/translation-syntax.md`（原件不动）。它覆盖代码块、公式、表格、列表、提示块。
- 0.2.0 已明确把"英文文档中文翻译"留到以后，本轮接上。

## 2. 决策

| 日期 | 决策 | 状态 |
|---|---|---|
| 2026-12-03 | 0.3.0 主题：外文文档翻译阅读；不并列做导出、检索、写作流 | 所有者已定 |
| 2026-12-03 | 译文不写回 `.md`、不另存文件，只在应用内作为阅读层 | 所有者已定 |
| 2026-12-03 | 按块缓存，命中缓存不再请求；缓存要能跨文档复用同一段原文 | 所有者已定 |
| 2026-12-03 | 翻译视图只读；进入翻译即禁用编辑 | 所有者已定 |
| 2026-12-03 | 接口：OpenAI 兼容（Base URL + 模型 + Key） | 所有者已定 |
| 2026-12-03 | 默认引擎改为免费接口（可选 Google / Microsoft / Yandex / 爱词霸）；LLM 作为可选高质量引擎；免费失败且配置了 LLM 时自动回退 | 所有者已定 |
| 2026-12-03 | 显示：仅译文，可一键切回原文；不做左右/上下对照 | 所有者已定 |
| 2026-12-03 | 范围：整篇逐块后台翻译，完成一块回填一块 | 所有者已定 |
| 2026-12-03 | Key：设置页保存，环境变量可覆盖 | 所有者已定 |
| 2026-12-03 | 首版为 token 级流式回填预留增量接口；大纲随标题块同步更新 | 所有者已定 |
| 2026-12-03 | 目标语言首版固定简体中文，不做设置项 | 所有者已定 |
| 2026-12-03 | 缓存键 = 原文块内容 + 模型 + 语言 + 提示词版本 | 所有者已定 |
| 2026-12-03 | 代码、公式、Mermaid、图片、链接目标不译，只译可见文本 | 所有者已定 |
| 2026-12-03 | 脚注定义随正文翻译并保留 `[^n]` 标记；front matter 不译 | 所有者已定 |

## 3. 范围

### 3.1 本版做

**入口与模式**

- 文档视图标题栏的「翻译」按钮，以及 `Ctrl+T`。
- 进入翻译：切到只读译文视图，记住原来的阅读/分栏/编辑模式。
- 退出翻译：恢复原模式与阅读位置，编辑器可继续编辑和自动保存。
- 翻译中切换文档或退出：取消在途请求，旧结果不得写进新文档。

**翻译**

- 整篇按顶层块排队，串行请求（后续可提到 2 并发）。
- 默认走免费接口，无需 Key；免费源可选 Google、Microsoft、Yandex、爱词霸，默认 Google；需要更高质量时在设置里切到 LLM。
- 免费引擎失败且已配置 LLM 时，本次运行剩余块自动改用 LLM，并提示一次。
- 每完成一块立即回填显示，块级进度（如 `12/48`）。
- 已缓存块立即显示，不进请求队列。
- 标题块完成后，左侧大纲同步替换为中文标题。
- 单块失败标出并给「重试」；其余块继续，不整篇中断。
- 点击翻译直接开始，不弹二次确认；设置页说明正文会发送给所选引擎（免费源或 LLM 接口）。

**渲染**

- 复用现有逐块预览渲染：代码高亮、表格、公式、Mermaid、提示块、图片、脚注汇总都保持。
- 代码块、公式块、Mermaid、分隔线、front matter：原样显示，不送往接口。
- 译文列表支持阅读查找；翻译模式下不显示替换。

**配置**

- 设置页新增「翻译」分组：引擎（免费 / LLM）、Base URL、模型、API Key、测试连接、清除翻译缓存。
- 环境变量覆盖设置：`AIIMD_TRANSLATE_BASE_URL`、`AIIMD_TRANSLATE_MODEL`、
  `AIIMD_TRANSLATE_API_KEY`（只影响 LLM 引擎）。
- Key 默认明文存本地 KV，设置页说明这一点。

**验收**

- `docs/fixtures/translation-syntax.md` 纳入无头测试与真机截图。

### 3.2 本版不做

放待办，不等于否决。

- 译文编辑、写回 `.md`、另存为译文文件。
- 左右分栏或上下对照阅读。
- 划词翻译、选中文本翻译。
- 术语表、自定义提示词、目标语言选择。
- token 级流式显示（只预留增量入口，见 4.6）。
- HTML / PDF 导出、全文库搜索、命令面板、粘贴图片。
- 离线模型内置、翻译文库卡片预览与文件树。
- Windows 凭据管理器（DPAPI）存 Key。

## 4. 技术方案

### 4.1 模块划分

新增 `internal/translate`，不引用界面代码，可脱离窗口测试：

| 文件 | 职责 |
|---|---|
| `translate.go` | 配置、请求/响应结构、块筛选、提示词构建 |
| `client.go` | OpenAI 兼容 `/chat/completions` 调用、超时、错误分类、退避重试 |
| `free.go` | 免费源分派、Google `gtx`、提示块标记保护 |
| `free_microsoft.go` | Microsoft 免费端点与 HMAC 签名 |
| `free_yandex.go` | Yandex Android 端点 |
| `free_iciba.go` | 爱词霸批量接口与 MD5 签名 |
| `proxy_windows.go` | 读取 Windows 系统代理，免费端点经代理访问 |
| `cache.go` | 块哈希键、读写 NSGo Storage、按前缀清理 |

界面侧新增 `ui/translatepane.go`，状态与请求编排放进 `ui/state.go`。

### 4.2 请求接口

**免费引擎（默认）**

四个源都无需 Key，共用 30 秒超时、系统代理与提示块保护：

| 源 | 端点 | 特点 |
|---|---|---|
| Google | `POST translate.googleapis.com/translate_a/single`，`client=gtx&sl=auto&tl=zh-CN&dt=t&q=...` | Markdown 标记保留最好；默认 |
| Microsoft | `POST api.cognitive.microsofttranslator.com/translate?api-version=3.0&to=zh-Hans`，`X-MT-Signature` HMAC | 译文质量好，但会改全角标点/引号，复杂 Markdown 可能失真 |
| Yandex | `POST translate.yandex.net/api/v1/tr.json/translate?ucid=...&srv=android` | 可用；会压缩空格、改链接括号 |
| 爱词霸 | `POST dictionary.iciba.com/dictionary/fy/batch`，MD5 签名 | Markdown 保留较好，中文技术词翻译一般 |

- Google 响应是嵌套数组，取第一层每段的第一个字符串拼接。
- 读取 Windows 系统代理（注册表 `Internet Settings`），与浏览器 / PowerShell 一致；
  Go 默认只读环境变量，不读系统代理，这是免费端点最容易踩的坑。
- 翻译前把 `> [!NOTE]` 等提示块标记替换为私有区占位符，翻译后还原，避免被译成 `[!注意]`。
- 429 / 5xx / 网络错误记为失败，交给回退逻辑。
- 未移植：腾讯 Transmart（本机 SSL 握手失败）、Bing（需抓取网页 token，易失效）。

**LLM 引擎（可选）**

- Base URL 规范：填服务根地址，客户端只追加 `/chat/completions`；结尾斜杠容忍。
- 默认值：`https://api.deepseek.com`、模型 `deepseek-flash`（可改；官方 OpenAI 格式地址不带 `/v1`）。
- DeepSeek 思考模式默认开启，会先在 `reasoning_content` 里消耗输出预算；客户端对 `deepseek.com` 的地址显式发送 `thinking: {"type": "disabled"}`。
- 请求体：`model`、`messages`、`temperature: 0.2`、`max_tokens` 按块长度估算。
- 响应只取第一个 choice 的 `message.content`；被 ``` 包裹时剥掉围栏。
- 错误分类：未配置、401/403、429、5xx、超时、网络、响应无法解析。
- 超时 60 秒；429/5xx 退避重试 2 次（1s、3s），其余不重试。

提示词要点（固定在代码里，不暴露给用户）：

- 只输出译文本身，不加解释、不加前后缀；
- 保留全部 Markdown 结构：标题级别、列表符号、表格分隔、引用、提示块标记；
- 保留行内代码、代码块、公式、图片、链接地址、脚注编号原样；
- 专有名词保留原文或采用通行译名，同一术语全文一致；
- 上下文只附文档标题与当前章节标题，避免长上下文推高 token。

### 4.3 逐块翻译

对 `markdown.Index.Blocks` 逐块判定：

| 块类型 | 处理 |
|---|---|
| `heading` / `paragraph` / `list` / `quote` / `table` / `other` | 翻译 |
| `footnote` | 翻译定义正文，保留 `[^label]:` 前缀 |
| `code` / `indent` / `rule` / `html` / `frontmatter` | 跳过，原文照搬 |

- 跳过不是缺口：译文视图用同长度的块切片，每块 `Source` 为译文或原文，
  `Kind` / `Level` 沿用原块，因此块索引、大纲跳转、脚注汇总都不变。
- 强约束"不增删块"：模型返回多段或空内容时按失败处理，该块回退原文。

### 4.4 缓存

- 键：`aimimd.tr.v1.<sha256(engine|model|language|promptVersion|blockSource) 前 16 hex>`。
- 值：JSON `{text, engine, model, language, promptVersion, updatedUnix}`。
- 免费与 LLM 的译文分开缓存，切换引擎不会读到另一种结果。
- 跨文档命中：同一段原文在任何文档、任何路径都复用。
- 原文改动：块哈希自然变化，只重译改动过的块。
- 清理：设置页「清除翻译缓存」遍历 `aimimd.tr.v1.` 前缀逐个 `RemoveItem`。
- 上限：首版不自动淘汰，只提供手动清理；`shortcut: 缓存无自动上限，长期使用后按需加 LRU 或时间淘汰`。

### 4.5 状态与视图

`AppState` 新增：

- `TranslateMode *core.Signal[bool]`
- `TranslatedBlocks *core.Signal[[]markdown.Block]`
- `TranslatedFootnotes *core.Signal[[]markdown.Footnote]`
- `TranslatedHeadings *core.Signal[[]markdown.Heading]`
- `TranslateDone *core.Signal[int]` / `TranslateTotal *core.Signal[int]`
- `TranslateFailures *core.Signal[map[int]string]`
- 非导出字段：翻译 context、取消函数、当前文档序号、上一视图模式。

界面行为：

- 翻译模式只挂载译文列表，不挂编辑器；查找输入框改为只作用于译文列表。
- 大纲来源：翻译就绪时用 `TranslatedHeadings`，否则用 `DocIndex.Headings`。
- 标题未译完前，大纲先显示原文标题；译完逐条替换。
- 退出翻译恢复进入前的 `ViewMode` 与滚动块。

### 4.6 流式回填预留

结果写入统一走一个入口：

```go
// applyTranslation 写入某块的译文；done=false 表示后续还有增量。
func (st *AppState) applyTranslation(block int, text string, done bool)
```

首版每块调用一次 `done=true`。后续接 token 级流式时，`client` 的流式实现反复调用
`applyTranslation(block, partial, false)`，界面与缓存逻辑不用改。
首版不写空的流式函数，只保证这个数据流入口存在。

### 4.7 改动点

| 文件 | 改动 |
|---|---|
| `internal/translate/*.go` + 测试 | 新增模块：筛选、提示词、客户端、缓存 |
| `internal/session/store.go` | Settings 增加翻译配置字段与默认值、`Normalize` 边界 |
| `ui/state.go` | 翻译状态、队列编排、取消、重试、缓存清理、配置读取 |
| `ui/translatepane.go` | 译文只读列表，复用预览行渲染 |
| `ui/preview.go` | 把行渲染抽成预览与译文共用的函数，行为不变 |
| `ui/outline.go` | 译文标题来源 |
| `ui/shell.go` | 标题栏按钮、模式切换、`Ctrl+T`、进度显示 |
| `ui/settings.go` | 翻译分组、测试连接、清除缓存 |
| `locales/*.yaml` | 新文案（中英） |
| `app.go` | 菜单项与快捷键 |
| `docs/fixtures/translation-syntax.md` | 验收 fixture |

不新增第三方依赖：HTTP 用标准库，哈希用 `crypto/sha256`。

### 4.8 测试

- 单测：块筛选（代码/公式/图片跳过）、缓存键稳定与区分、提示词包含约束、
  响应解析（纯文本、围栏包裹、空内容）、错误分类、重试次数。
- UI 无头测试：用 `httptest` 假接口，验证逐块回填、缓存命中不再请求、
  大纲变中文、退出后可编辑、切换文档取消旧请求。
- 真机：`go tool nsgo test -target windows` 跑 fixture 截图。

## 5. 里程碑

| 阶段 | 内容 | 完成判定 |
|---|---|---|
| 1 翻译核心 | `internal/translate`：筛选、提示词、客户端、缓存 + 单测 | 单测全绿，假接口可返回译文 |
| 2 配置与设置 | 设置字段、环境变量覆盖、测试连接、清除缓存 | 重启保留配置，401/超时有明确提示 |
| 3 译文视图 | 译文列表、逐块回填、原文/译文切换、只读 | fixture 整篇可读，编辑器不可用 |
| 4 大纲与健壮性 | 大纲同步、失败重试、取消、原文变更 | 大纲中文且跳转正确；切换文档不串结果 |
| 5 验收与发布 | 文案、README/CHANGELOG、真机截图、验收清单 | 第 6 节全过 |

## 6. 验收清单

逐条可执行，结果如实记录。

- [ ] C1 引擎与配置：默认免费引擎无需 Key 即可翻译；切到 LLM 后 Base URL / 模型 / Key 保存后重启仍在；环境变量能覆盖；测试连接成功与失败都有明确提示。
- [ ] C2 整篇翻译：`translation-syntax.md` 的可译块全部变中文；代码、公式、表格结构、列表、提示块、行内代码保持原样。
- [ ] C3 缓存命中：同一文档第二次打开翻译，接口无新请求，译文立即出现。
- [ ] C4 增量刷新：只改一段后重译，只请求改动块，其余命中缓存。
- [ ] C5 只读：翻译视图中编辑器不可用；切回原文后能继续编辑并自动保存。
- [ ] C6 大纲：标题逐条变中文；点击大纲跳到正确块；标题未译完时显示原文。
- [ ] C7 失败处理：断网、401、429 有提示；单块失败可重试；原文不受影响。
- [ ] C8 取消：翻译中切换文档或退出，旧请求不污染新文档。
- [ ] C9 交互：点击翻译直接进入译文视图，不弹二次确认。
- [ ] C10 目测：所有者在真机上看过并确认。
- [ ] C11 免费引擎：默认 Google；可切 Microsoft / Yandex / 爱词霸；四个源对 `translation-syntax.md` 都能完成，代码与公式跳过，提示块保持 `> [!NOTE]`。
- [ ] C12 回退：免费引擎不可用且已配置 LLM 时，剩余块自动改用 LLM 并提示一次；未配置 LLM 时失败可重试，不长时间卡住。

## 7. 风险

| 风险 | 等级 | 应对 |
|---|---|---|
| API Key 明文存本地 | 中 | 设置页明示；环境变量可避免落盘；DPAPI 留待以后 |
| 逐块翻译丢上下文、术语不一致 | 中 | 附文档标题与章节标题；提示词要求术语一致；fixture 人工核对 |
| 模型改坏 Markdown 结构 | 中 | 只替换块 `Source`，不重新切块；异常回退原文；fixture 覆盖 |
| 长文档触发限流 | 中 | 串行 + 429/5xx 退避重试 + 可取消 |
| token 成本 | 中 | 块级缓存、跳过非文本块、`max_tokens` 按块估算 |
| 脚注跨块翻译后标记被改坏 | 中 | 提示词保留 `[^n]`；脚注块失败时整块原文 |
| 大纲与正文错位 | 低 | 块索引固定，只替换标题文本，不重新解析 |
| 缓存无限增长 | 低 | 设置页手动清理；后续加 LRU |
| 翻译请求阻塞界面 | 低 | 后台协程 + `app.Post` 回填；不阻塞主线程 |

## 8. 已确认（2026-12-03）

以下 4 项已按提案定稿：

1. 目标语言首版固定简体中文。
2. 脚注定义随正文翻译，保留 `[^n]` 标记。
3. 快捷键 `Ctrl+T`，另放入口按钮与更多菜单。
4. 默认预填 DeepSeek 地址 `https://api.deepseek.com` 与模型 `deepseek-flash`。

## 9. 实施记录（2026-12-03）

已实现：

- `internal/translate`：块筛选、提示词、OpenAI 兼容客户端（超时、错误分类、429/5xx 两次退避）、Google 免费客户端（系统代理、提示块标记保护）、块哈希缓存、缓存清理。
- 2026-12-03 新增免费引擎：默认 Google `gtx`，另外移植 Microsoft / Yandex / 爱词霸，设置页可切换；无需 Key；免费失败且配置了 LLM 时剩余块自动回退。缓存键加入免费源，避免不同结果混用。
- 2026-12-03 按反馈移除翻译前的二次确认弹窗；设置页免费模式只显示免费源，LLM 模式才显示接口/模型/Key。
- 免费引擎真机实测：Windows 系统代理下四个源均可用；Google 与爱词霸对 Markdown 保留较好，Microsoft / Yandex 会改标点或空格。
- 2026-12-03 增加应用内更新：关于页「检查更新」调用 `updater.Check`；`nsgo.yaml` 写入 EdDSA 公钥，构建时用 `NSGO_UPDATES_KEY` 签名安装包并生成 `appcast-windows_x64.xml`，随 GitHub Release 发布。私钥保存在仓库外，丢失后已安装版本无法验证后续更新。
- `internal/session`：翻译配置字段与归一化。
- `ui`：翻译状态与队列、只读译文视图、逐块回填、大纲同步、失败重试、退出恢复、设置页翻译分组、`Ctrl+T`、菜单与工具栏入口、首次联网提示。
- `markdown.ExtractFootnotes` 导出，供译文视图重建脚注汇总。
- 测试：`internal/translate` 单测；`TestTranslateReadingLayerAndCache` 用 `httptest` 假接口验证逐块回填、缓存命中不请求、编辑器禁用与恢复。
- `docs/fixtures/translation-syntax.md`。

验证：

- `go test ./...` 通过。
- `go tool nsgo check` 通过。
- `go tool nsgo test -target windows -run TestTranslateReadingLayerAndCache .` 通过。
- 2026-12-03 按 DeepSeek 官方文档修正：OpenAI 格式根地址 `https://api.deepseek.com`（不带 `/v1`）、模型 `deepseek-flash`；DeepSeek 默认开启思考模式，客户端对其地址显式发送 `thinking: {"type": "disabled"}`。真实 Key 调用返回 `# 异步 Rust`，`finish_reason=stop`，无 reasoning token。

验收：

- 2026-12-03 所有者真机测试通过（C1–C10），随后按反馈调整界面：移除译文页顶部状态条；翻译进度与失败重试移到工具栏翻译按钮左侧；翻译按钮移到 `+` 左侧；Toast 改为顶部居中；所有图标按钮的悬浮说明统一为气泡卡片。
- 仍待做：安装包与发布说明。
