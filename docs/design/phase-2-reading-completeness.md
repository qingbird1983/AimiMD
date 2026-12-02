# 方案：AimiMD 第二轮（阅读完备）

- 状态：已实施（2026-12-02，基于 NSGo v0.4.1-nightly.20261201）
- 日期：2026-12-02
- 何时读：接手 0.2.0 开发，或查"这一版为什么只做渲染、脚注与行内公式怎么处理"时

首轮方案见 [phase-1-markdown-editor.md](phase-1-markdown-editor.md)。

## 1. 目标

0.2.0 结束时，AimiMD 能完整阅读一份覆盖全部主流 Markdown 语法的文档：公式、Mermaid 图表、脚注、提示块、相对路径图片、front matter 都正常显示，`.md` 链接和 `#锚点` 能在应用内跳转。

- 给谁用：所有者本人。
- 验收基准：`.agents/AimiMD语法覆盖验证/排版语法演示.md`。实施第一步把它和 `Icon.png` 复制到 `docs/fixtures/reading-syntax.md`，作为固定验收文件；`.agents` 下的原件不动。
- `翻译演示.md` 本版忽略：英文文档的中文翻译不在本轮范围。

## 2. 决策

| 日期 | 决策 | 状态 |
|---|---|---|
| 2026-12-02 | 0.2.0 主题定为"阅读完备"：只做渲染与阅读交互，不做导出、表格编辑、WYSIWYG | 所有者已定 |
| 2026-12-02 | 公式、Mermaid、提示块、脚注四项全做，不拆版本 | 所有者已定 |
| 2026-12-02 | 脚注在文末统一汇总，不逐块就地显示 | 所有者已定 |
| 2026-12-02 | 图片按列宽适配、加载失败给占位；`.md` 链接应用内打开、`#锚点` 滚动、外链交系统浏览器 | 所有者已定 |
| 2026-12-02 | 一个 0.2.0 全交付，Windows 优先，允许引入公式与 Mermaid 依赖 | 所有者已定 |
| 2026-12-02 | 0.1.0 的 A6/A7/A8 已由所有者真机验收通过 | 所有者已定 |
| 2026-12-02 | `==高亮==` 用预处理成 `<mark>` 的方式补齐，不写完整解析扩展 | 提案 |
| 2026-12-02 | front matter 显示为文首信息卡（title/author/date/tags），其余键以次要文本列出 | 提案 |

## 3. 范围

### 3.1 本版做

**渲染**

- 公式：行内 `$...$`、块级 `$$...$$`；矩阵、`aligned` 等 TeX 环境。
- Mermaid：`graph`/`flowchart`、`sequenceDiagram` 等 limu 支持的图；配 AimiMD 主题色。
- 提示块：`> [!NOTE]`、`TIP`、`IMPORTANT`、`WARNING`、`CAUTION` 五类，标题跟随界面语言。
- 脚注：正文引用显示上标，文末统一汇总区，点击引用滚到对应脚注，脚注可返回引用处。
- front matter：文首 YAML 不再显示为分隔线加文本，改为信息卡。
- `==高亮==`：正文生效，代码块与行内代码不误伤。
- 相对路径图片：以文档所在目录为基准解析，按列宽缩放，加载失败显示占位。
- 既有能力回归：代码高亮、表格、任务列表、引用、大纲、查找。

**交互**

- `.md` / `.markdown` 相对链接在应用内打开对应文档。
- `#标题` 锚点滚动到对应标题。
- 外部链接交给系统默认浏览器。
- 文档内链接指向不存在的文件时给非阻塞提示，不崩溃。

**验收**

- 把语法覆盖文档作为固定 fixture，纳入无头测试与真机截图。

### 3.2 本版不做

放待办，不等于否决。

- 导出 HTML / PDF。`textview.Document.HTML()` 已具备，留到下一版。
- 表格增删行列与对齐工具栏。`textview` 的表格是只读渲染，自研等于写一个表格编辑器。
- 所见即所得编辑。
- 全文库搜索、命令面板、库列表视图。
- 崩溃草稿恢复、回收站页面、拖放打开。
- 粘贴图片自动存到本地。
- 图片点击放大（灯箱）。
- 多窗口、macOS / Linux 适配。
- 英文文档中文翻译。
- 版本快照与回滚。

## 4. 技术方案

### 4.1 渲染管线

现状：`internal/markdown` 用 Goldmark（GFM + Footnote）切顶层块，`ui/preview.go` 每块渲染一个 `nsui.TextView`，并显式关闭了公式与提示块（`NoMath: true`、`NoAlerts: true`）。

改为：

```go
tvOptions := textview.Options{
    NoMath:      false,
    NoAlerts:    false,
    Frontmatter: true,
}
```

- 公式：块级公式由行渲染器直接交给 `formula.View`（`base/formula`），行内公式本版显示 TeX 源码（见 4.8）。
- Mermaid：由行渲染器直接交给 `diagram.View`（`base/diagram`），主题色按 `nsui.ColorsOf(cx)` 映射，写法照 NSGo gallery 的 `renderThemedDiagram`。同技术栈的 NSGook 在 v0.3.4 上验证过 `diagram.RenderDiagram` 这条接法。
- 样式：`nsui` 对 `PartMath`、`PartDiagramBlock`、`PartAlert*`、`PartMark`、`PartFootnotes` 已有默认样式，先沿用，再按 AimiMD 黑白灰配色微调。提示块的五种标题由 `textview` 内置多语言提供，需确认中文文案。
- 代码块：`Highlighter` 保持不变；Mermaid 块走图表渲染，不再走代码高亮。

### 4.2 脚注（本版唯一需要自绘的部分）

问题：预览是一块一个 `TextView`，脚注引用在段落块里，定义在文档末尾的独立块里。单块解析拿不到定义，引用会显示成原文。

做法：

1. `internal/markdown.Index` 增加 `Footnotes []Footnote{Label, Source, BlockIndex}`，从 Goldmark 的 `FootnoteList` 提取，并给每个标签编号（按首次引用顺序）。
2. 渲染段落等块之前，把 `[^label]` 预处理成自绘上标（`<sup>N</sup>` 或 `textview` 自定义内联节点），点击调用 `JumpToFootnote(N)`。
3. 预览列表 `Count = len(Blocks) + (有脚注 ? 1 : 0)`。最后一个特殊行渲染脚注汇总区：分隔线、小标题、每条脚注的编号与内容，内容里的引用也按同样规则处理。
4. `KindFootnote` 的定义块从正文列表隐藏，避免同一内容出现两次。
5. 同一脚注被多次引用时，汇总区只显示一次，各引用都指向它。
6. 实际实现把汇总区作为列表最后一个额外行，用一段 Markdown 渲染（`footnoteSource`），所有行保持同一种节点结构；引用替换为 `<sup>` 链接，点击时由 `HandleLink` 分派。这样避免虚拟列表在滚动时混用特殊行类型导致的行复用错位。

不依赖 `textview` 自带的跨块脚注机制，避免虚拟列表与逐块解析的耦合。

### 4.3 图片与链接

- 图片：用 `RenderImage` 包装。`http(s)`、`data:` 原样交给 `core.Src`；相对路径按 `filepath.Dir(doc.Path)` 解析为绝对路径。加载失败时的占位本版没有做，失败会显示空白，留待下一版（需要避免在布局期间写信号，撞上 NSGo 的增量提交检查）。
- 链接：用 `OnLinkPress` 统一拦截，`OpenLinks: false`。
  - `#anchor`：按标题文本匹配 `Index.Headings`，调用现有 `JumpToHeading`。
  - 相对 `.md` 路径：基于文档目录解析，调用 `OpenDocument`；文件不存在时 toast 提示。
  - 其他：`desktop.OpenURL` 交给系统。
- 注意：`OnLinkPress` 的 URL 是不可信输入，只做路径解析与打开，不执行其他动作。

### 4.4 高亮与 front matter

- `==高亮==`：在 `internal/markdown` 切块后、交给预览前预处理。跳过 `KindCode`/`KindIndent`，并跳过行内代码片段；`==` 两侧不得是空白，避免把 `a == b` 当成高亮。替换为 `<mark>...</mark>`，由 `PartMark` 上背景色。
- front matter：`internal/markdown` 识别文件首部 `--- ... ---` 为 `KindFrontmatter` 块，`Source` 保留 YAML 原文。预览对该块用信息卡渲染：解析简单 `key: value`（不引入 YAML 库），显示 title/author/date/tags，其余键以次要文本列出；解析失败时退回等宽文本。行号与大纲不受影响。
- front matter 也参与 `CardSnippet` 跳过逻辑（已实现）。

### 4.5 改动点

| 文件 | 改动 |
|---|---|
| `internal/markdown/index.go` | front matter 块、脚注提取与编号、`==高亮==` 预处理 |
| `internal/markdown/index_test.go` | 覆盖三种新解析结果 |
| `ui/preview.go` | 打开公式/提示块/front matter，接公式与图表渲染器、图片与链接回调、脚注汇总行 |
| `ui/state.go` | `JumpToFootnote`、`JumpToAnchor`、`OpenMarkdownLink` |
| `ui/tokens.go` / `theme.json` | 图表主题色映射、`PartMark` 背景微调（如需要） |
| `locales/*.yaml` | 脚注区标题、图片加载失败提示 |
| `docs/fixtures/reading-syntax.md` + `Icon.png` | 固定验收文件 |

不新增第三方依赖；`base/formula` 与 `base/diagram` 都是 NSGo 自带包。

### 4.6 包体与性能

- 公式字体 `NewCMMath-Book.otf` 约 1.37 MB，会编进二进制。
- 实测（2026-12-02）：`go tool nsgo build -target windows_x64` 的 Windows 二进制 35.2 MB；0.1.0 同口径为 23.3 MB，增加约 11.9 MB，主要来自 `limu`（Mermaid）、`go-text/typesetting` 和公式字体。
- 公式与图表按块渲染，虚拟列表只渲染视口内的块。图表渲染成本高，按块 `Source` 的哈希缓存已生成的节点，滚动回来不重绘。

### 4.7 参考实现（NSGook）

`nsgook`（`F:\Warehouse\Github\nsgook`）是同一技术栈的 QuickLook 克隆。它的 `internal/plugins/markdownviewer` 用单个 `ui.TextView` 整体渲染 Markdown，接法与 4.1 一致：

```go
ui.TextView{
    MarkdownFunc:  rendered.Get,
    Highlighter:   hl,
    RenderMath:    formula.RenderMath,
    RenderDiagram: diagram.RenderDiagram,
    Selectable:    true,
    OpenLinks:     true,
}
```

- 可借鉴：公式与 Mermaid 的依赖接入方式；`CodeBlockActions` 的代码块复制按钮（本版不做）。
- 不可照搬：它一次渲染整篇文档，AimiMD 是逐块虚拟列表；它不处理相对路径图片、脚注跨块、`==高亮==` 与 front matter，这些仍按 4.2–4.4 自己做。
- 它锁定在 nsgo v0.3.4，API 以 AimiMD 锁定的 v0.4.0 源码为准。

### 4.8 实施记录与已知限制

- 依赖从 v0.4.0 升级到 `v0.4.1-nightly.20261201`。v0.4.0 的 Windows `painter.pushAreas` 在滚动后所有 damage 都落在窗口外时越界崩溃（空 areas 未处理），nightly 已修。升级同时把 `FlexShrink` 从数字改成 `core.Shrink(...)`，`ui` 目录已全量适配。
- **行渲染的块类型分支必须响应式**：列表行在文档索引就绪前就会创建。若在行回调里一次性判断块类型，公式/图表会永远落回文本视图显示源码。现用 `core.Show` 的 `When` 读取 `DocIndex`，文档就绪后自动切到 `formula.View` / `diagram.View`。
- **图片的自然尺寸来自 `OnLoad`**：只设静态尺寸会让高度为 0、图片不可见。现在 `renderImage` 在加载完成后按自然尺寸与宽高比排版。
- **行内公式本版显示 TeX 源码**：`nsui.TextView` 在滚动/复用时每次 commit 都会重新创建公式 Canvas，nightly 的增量提交检查（`CheckCommits`，`nsgo dev` 与测试启用）会报 `a commit missed changes it should have sent: kind 7`。块级公式与 Mermaid 已改为行级直接渲染（`formula.View` / `diagram.View`），不经过 textview，因此正常。行内公式待 NSGo 修复 textview 的 Canvas 增量提交后再接回。
- 真机验收：`go tool nsgo test -target windows -run 'TestReadingSyntaxFixture|TestVisualSnapshots'` 通过并产出截图。

## 5. 里程碑

| 阶段 | 内容 | 完成判定 |
|---|---|---|
| 1 渲染管线 | 打开公式与提示块，接 `formula`/`diagram`，fixture 能显示公式与 Mermaid | 真机截图，包体增量有数据 |
| 2 图片与链接 | `RenderImage` 相对路径、`OnLinkPress` 三类跳转、失败占位 | 点击逐项验证 |
| 3 语法细节 | front matter 信息卡、`==高亮==`、提示块样式、代码高亮回归 | fixture 逐项核对 |
| 4 脚注 | 引用上标、文末汇总区、双向跳转、重复引用 | 多次引用同一脚注验证 |
| 5 打磨与验收 | 性能、浅深色截图、README/CHANGELOG、验收清单 | 第 6 节全过 |

## 6. 验收清单

逐条可执行，结果如实记录。

- [ ] B1 公式：行内、块级、矩阵与 `aligned` 正常；写错的 TeX 回退为等宽文本，不崩溃。
- [ ] B2 Mermaid：`flowchart` 与 `sequenceDiagram` 正常；深色主题下文字与线条可读。
- [ ] B3 提示块：五种类型标题与配色正确，中文界面下标题为中文。
- [ ] B4 脚注：同一脚注多次引用只汇总一次；引用到汇总、汇总回引用都准确。
- [ ] B5 图片：同目录相对路径显示；宽图不溢出正文列；缺失文件显示占位。
- [ ] B6 链接：`.md` 应用内打开、`#锚点` 滚动、外链交系统浏览器、缺失文件有提示。
- [ ] B7 front matter：信息卡正常，正文不重复显示 YAML；无 front matter 的文档无变化。
- [ ] B8 `==高亮==`：正文生效，代码块与行内代码不误伤。
- [ ] B9 回归：查找、同步滚动、大纲、自动保存、冲突处理与 0.1.0 一致。
- [ ] B10 性能与包体：1 MB 文档滚动可用；`dist` 体积增量有记录。
- [ ] B11 目测：所有者在真机上看过并确认。

## 7. 风险

| 风险 | 等级 | 应对 |
|---|---|---|
| Mermaid 依赖使包体明显变大 | 中 | 实测二进制由 23.3 MB 增至 35.2 MB（+11.9 MB），所有者已接受可加依赖 |
| 逐块渲染下脚注跨块 | 中 | 自绘引用上标，不依赖 `textview` 跨块脚注 |
| 图表首次渲染造成滚动卡顿 | 中 | 视口内渲染 + 按块缓存；1 MB 文档实测 |
| `==` 与普通文本误判 | 低 | 两侧非空白、跳过代码；fixture 加反例 |
| front matter 解析过于简陋 | 低 | 只认 `key: value`；失败退回等宽文本 |
| 公式/Mermaid 在深色主题下配色不协调 | 低 | 主题色映射；浅深色各截一张图 |
| 行内公式受 NSGo Canvas 增量提交限制 | 中 | 本版显示 TeX 源码；块级公式与 Mermaid 不受影响，等框架修复 |
| 相对路径链接指向文库外 | 低 | 允许打开，不限制范围；只解析不执行 |
| 参考实现锁定在 nsgo v0.3.4 | 低 | 以 v0.4.0 源码为准，接入时先编译验证 |

## 8. 待审阅

以下两项已按提案写进方案，所有者可在审阅时改：

1. front matter 做信息卡（提案），还是只做低调的一行元信息？
2. `==高亮==` 的背景色用主题的选中色（提案），还是另取强调色的浅底？
