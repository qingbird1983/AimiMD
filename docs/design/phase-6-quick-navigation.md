# 方案：AimiMD 第六轮（快速打开、全库搜索与写作出口）

- 状态：0.4.3 已实施（2026-12-03）
- 日期：2026-12-03
- 何时读：接手下一版规划、实现快速面板/全库搜索/导出，或解释"为什么不做多标签"
- 前五轮方案：[phase-1](phase-1-markdown-editor.md)、[phase-2](phase-2-reading-completeness.md)、[phase-3](phase-3-translation.md)、[phase-4](phase-4-reading-polish.md)、[phase-5](phase-5-library.md)

## 1. 目标

当前版本已经覆盖"打开一个文件夹、读一篇、改一篇"的完整闭环。剩下的高频摩擦不在阅读页内部，而在文档之间：

1. **切换慢**：从一篇文档到另一篇，要么回侧栏逐级找，要么回文库逐张卡找。写作者一天切换几十次。
2. **找不到**：只记得某句话，不记得在哪个文件；现有查找只搜当前文档。
3. **接不上**：关掉再开能回到上一篇，但回不到"刚才那几篇"。
4. **发不出**：写完之后只能复制 Markdown，分享给不装 Markdown 工具的人没有出口。

本轮的定位是 **"安静但不难找"**：不加标签页、不加第二栏，用零遮挡的快速面板解决切换、搜索与接续；再补一个写作出口（插入图片、导出 HTML）。

- 给谁用：所有者本人，读写各半，单窗口使用。
- 验收基准：一个含 500+ 篇 Markdown 的真实笔记目录，在 1 秒内打开任意一篇；搜索一句话 2 秒内出结果；写完一篇能导出一个可直接发给别人的 HTML。
- 不做的事：多标签、双文档分屏、云同步、账号、插件。这些不是"以后再说"，而是与"安静、单文档、本地优先"的定位冲突；只有定位改变时才重新评估。

## 2. 决策

| 日期 | 决策 | 状态 |
|---|---|---|
| 2026-12-03 | 用快速面板代替多标签：一次只开一篇文档，切换靠 `Ctrl+P` | 建议，待所有者确认 |
| 2026-12-03 | 一个面板三种入口：`Ctrl+P` 文件、`Ctrl+K` 命令、`Ctrl+Shift+F` 内容搜索 | 建议，待所有者确认 |
| 2026-12-03 | 首版全库搜索不建持久索引，按需并发扫描，带取消与结果上限 | 建议，待所有者确认 |
| 2026-12-03 | 最近打开复用 `Session.Opened`，不新增存储结构 | 建议，待所有者确认 |
| 2026-12-03 | 插入图片只做"选文件并复制到 `assets/`"，不拦剪贴板 | 建议，待所有者确认 |
| 2026-12-03 | 导出 HTML 为单文件、图片内嵌；PDF 交给浏览器打印 | 建议，待所有者确认 |
| 2026-12-03 | 0.4.3 合并交付导航主线与写作出口 | 建议，待所有者确认 |

## 3. 范围

### 3.1 本版做

**A. 快速打开（`Ctrl+P`）**

- 顶部居中弹出命令面板（NSGo `CommandDialog` + `Command`），640pt 宽，输入框自动聚焦。
- 空查询显示三组，顺序固定：
  1. **最近打开**：`Session.Opened` 按时间倒序取 10 条；
  2. **命令**：可执行命令按文件/视图/工具/应用分区；
  3. **文件**：当前项目优先，其余项目按名称；组内按最近访问、修改时间排序。
- 输入后按文件名与相对路径模糊匹配；结果顺序：最近打开过的优先，其次修改时间倒序；不区分大小写。
- 行内容：文件图标、`DisplayName`（无扩展名）、相对路径（灰色，含项目名）、最近访问时间（右端，`—` 表示未记录）。
- `Enter` 打开，`↑/↓` 选择，`Esc` 关闭；打开后焦点回到阅读区或编辑器。
- 无工作区时只显示命令组，不显示空文件列表。
- 当前文档不在结果里重复出现；如果只有它一个文件，列表为空并显示提示。

**B. 命令面板（`Ctrl+K`）**

- 与 A 共用同一个弹出层组件，只是默认内容换成命令；输入可同时匹配文件名和命令（用户不必记住入口）。
- 命令清单（首版）：

| 命令 | 条件 | 快捷键提示 |
|---|---|---|
| 打开文件 | 总是 | `Ctrl+O` |
| 打开文件夹 | 总是 | `Ctrl+Shift+O` |
| 新建文档 | 有工作区 | `Ctrl+N` |
| 新建文件夹 | 有工作区 | — |
| 保存 / 另存为 | 有文档 | `Ctrl+S` / `Ctrl+Shift+S` |
| 切换视图（阅读→分栏→编辑） | 有文档 | `Ctrl+\` |
| 查找 / 查找与替换 | 有文档 | `Ctrl+F` / `Ctrl+H` |
| 翻译文档 / 返回原文 | 有文档 | `Ctrl+T` |
| 显示/隐藏大纲 | 有文档 | — |
| 显示/隐藏侧栏 | 总是 | — |
| 在库中搜索 | 有工作区 | `Ctrl+Shift+F` |
| 插入图片… | 有可编辑文档 | — |
| 导出 HTML… | 有文档 | — |
| 在资源管理器中显示 | 有文档 | — |
| 刷新项目 | 有工作区 | — |
| 设置 | 总是 | `Ctrl+,` |
| 键盘快捷键 | 总是 | — |

- 命令按 Group 分区：`文件`、`视图`、`搜索`、`工具`、`应用`。
- 不可用的命令隐藏而不是置灰，避免面板出现大量灰项。

**C. 全库内容搜索（`Ctrl+Shift+F`）**

- 同一个面板，进入"内容搜索"模式；标题显示搜索范围（当前项目名）。
- 输入防抖 250ms 后开始；结果按文件聚合，每个文件最多 3 条，总上限 300 条；达到上限显示"结果过多，请补充关键词"。
- 结果行：文件名 + 行号 + 命中行（去首尾空白、最多 120 字符，命中处高亮）；文件级行显示项目/相对路径。
- `Enter` 打开文件并跳到该行：阅读/分栏模式定位到对应块，编辑模式把光标放到该行并居中；不改变用户的视图模式。
- 搜索规则：
  - 字面匹配，默认不区分大小写；不做正则（正则留给文档内查找）。
  - 搜索范围 = 当前工作区（不含其他已打开项目），避免网络盘/超大库误伤；面板底部提示范围。
  - 只搜 `workspace` 已识别的 Markdown 文件；跳过 `shouldIgnore` 命中的目录、隐藏项与 `node_modules`。
  - 单文件超过 2 MiB 跳过并计数；编码用 `document.Decode` 解码，UTF-16 也能命中。
  - 并发 4 个 worker，总超时 8 秒；超时或取消时保留已得结果并标注"部分结果"。
  - 搜索期间不阻塞 UI：文件读取与匹配全部在 goroutine，结果通过 `CX.Post` 回填；新一轮输入取消上一轮。
- 空查询显示最近搜索？不做；保持空白提示"输入关键词搜索当前项目"。

**D. 最近打开**

- `Session.Opened` 已在打开文档时写入，上限 2000；本轮只增加读取与清理，不改结构。
- 文件菜单新增子菜单"最近打开"，取前 10 条；打开失败时沿用现有的打开错误提示。
- 快速面板空查询的第一组复用同一份数据。
- 设置 → 工作区新增"清空最近打开"按钮；与现有"清空最近文库"并列。

**E. 插入图片**

- 入口：命令面板、文档 `⋯` 菜单。
- 系统文件选择器过滤 `.png/.jpg/.jpeg/.gif/.webp/.svg`，支持多选。
- 目标目录：文档同级的 `assets/`；不存在则创建。文件重名用 `workspace.NextAvailableFileName` 加序号。
- 插入：编辑/分栏模式在光标处插入 `![文件名](assets/文件名)`，前后补空行；文件名含空格时用 `<...>` 包裹。
- 阅读模式不直接改文件：提示"切换到编辑或分栏后插入图片"。
- 只复制图片，不压缩、不缩放、不生成缩略图；单张超过 10 MiB 拒绝并提示。
- 不做剪贴板图片粘贴：NSGo 编辑器没有粘贴钩子，强行拦 `Ctrl+V` 会破坏普通文本粘贴；等上游提供回调后再做。

**F. 导出 HTML**

- 入口：命令面板、文档 `⋯` 菜单；菜单文案注明"可在浏览器中打印为 PDF"。
- 输出单文件 HTML：正文、标题、表格、列表、引用、代码块、脚注、任务列表、front matter 按阅读页面的顺序输出。
- 图片以 data URI 内嵌（相对路径按文档目录解析）；总内嵌上限 10 MiB，超出的图片保留原相对路径并在完成提示里说明。
- 样式：固定浅色、正文最大宽度 720pt、系统字体栈、代码块浅灰底；不追求与阅读页像素一致，只保证打印和分享可读。
- 保存：`SaveFile` 默认文件名 `<文档名>.html`，默认目录为文档所在目录；成功后 toast 并提供"在资源管理器中显示"。
- 不做：直接生成 PDF（无跨平台打印 API）、Word、图片长图、自建静态站点。

**G. 产品优化（随导航主线）**

- **阅读进度**：阅读/分栏模式在内容顶部画 2pt 进度线，长度 = 当前滚动位置 / 可滚动高度；颜色用正文色 10%，悬停不加交互。
- **空状态**：快速面板无结果时给出下一步（"按 `Ctrl+O` 打开文件"或"换个关键词"），不显示空白。
- **可发现性**：文件菜单、快捷键面板、首次启动的空状态文案都列出 `Ctrl+P`；旧用户从菜单能找到，不靠猜。
- **焦点**：面板关闭后焦点回到打开前的控件；从面板打开文档后焦点给阅读列表或编辑器。
- **最近打开清理**：见 D。
- **质量债**（同版本清掉）：
  - 审计遗留 17："另存为"不再把目标文件写两遍；
  - 审计遗留 15：`ExpandedDirs` 设上限或切工作区时清理；
  - 免费引擎失败注入测试（审计遗留 14），用可注入端点补齐；
  - 搜索/面板/导出各自带单元测试，不开天窗。

### 3.2 本版不做

放待办，不等于否决。

- 多标签页、文档分屏、同窗口两篇文档。
- 持久化全文索引（文件数超过 5000 或搜索耗时稳定超过 2 秒时再做）。
- 剪贴板图片粘贴、拖拽图片到编辑器。
- PDF 直接导出、打印对话框、Word/EPUB。
- 标签、双链、图谱、数据库视图。
- 回收站页面、版本快照与回滚。
- 多窗口、macOS/Linux 适配。
- 云同步、账号、协作、插件。

## 4. 现状与差距

| 位置 | 现状 | 差距 |
|---|---|---|
| 全局导航 | 侧栏树 + 文库 + 面包屑 | 没有跨文档的快速入口；深目录切换成本高 |
| 文档切换 | 单文档 `AppState.Doc`，无标签 | 符合定位；但"最近几篇"不可见 |
| 搜索 | `Ctrl+F` 只搜当前文档 | 没有文件名搜索与全库内容搜索 |
| 最近记录 | `Session.Opened` 已记录打开时间，上限 2000 | 没有 UI 读取，只用于文库"最近访问"排序 |
| 命令入口 | 系统菜单 + 顶栏 `⋯` + 快捷键 | 命令分散，低频操作难发现 |
| 图片 | 阅读页支持显示与灯箱 | 写作时无法插入本地图片 |
| 导出 | 只能复制 Markdown | 没有 HTML/PDF 出口 |
| 长文阅读 | 大纲 + 阅读位置恢复 | 没有整体进度感知 |
| NSGo 能力 | `CommandDialog`/`Command`、`PickFiles`、`SaveFile`、`document.Decode` 已具备 | 无需新依赖 |

## 5. 方案

### 5.1 面板结构

新增 `ui/quickpanel.go`，一个 `QuickPanel` 包装 NSGo 的 `CommandDialog`：

```go
type quickMode int

const (
    quickFiles quickMode = iota // Ctrl+P
    quickCommands               // Ctrl+K
    quickSearch                 // Ctrl+Shift+F
)
```

- `AppState` 增加 `QuickOpen *core.Signal[bool]`、`QuickMode *core.Signal[quickMode]`、`QuickQuery *core.Signal[string]`，放在现有模态信号旁边。
- 面板挂在 `Shell` 的顶层（与设置页/对话框同级），不参与主布局，不改变阅读列宽。
- 三种模式共用一个 `nsui.Command`：
  - `Items` 由模式决定；
  - `Filter`：文件/命令用默认模糊匹配，内容搜索用 `NoFilter` + 异步结果；
  - `OnSelect` 按 `ID` 前缀分派（`file:`、`cmd:`、`hit:`）。
  - `ExpandOnSearch=false`：空查询也显示完整列表，避免面板从一行弹成大块。
- 面板打开时记下焦点来源，关闭后归还；`Esc`、点击遮罩、再次按快捷键都关闭。

### 5.2 文件列表与排序

- 从 `st.ProjectTrees` 收集所有项目下的 Markdown `Entry`；按路径小写去重；当前文档排除。
- 每个条目构造：

```go
base.CommandItem{
    ID:          "file:" + path,
    Label:       workspace.TrimMarkdownExt(entry.Name),
    Description: projectName + " / " + entry.RelPath,
    Keywords:    []string{projectName, entry.RelPath, entry.Name},
    Icon:        lucide.FileText(),
    Group:       "文件",
}
```

- 预排序：最近访问时间倒序 → 修改时间倒序 → 名称升序。默认 `Filter` 保持输入顺序，所以模糊过滤后仍是这个优先级。
- 缓存：`quickFilesCache []base.CommandItem` + `quickFilesVersion int`，`TreeVersion` 或 `Session.Opened` 变化时失效；打开面板时若缓存有效直接复用。
- 规模：1 万文件约 1 万个 `CommandItem`，构造一次几十毫秒，可接受；不做的虚拟化由 `Command` 的列表承担。

### 5.3 最近打开

- `recentItems(limit int)`：取 `Session.Opened` 按时间倒序；`os.Stat` 失败则跳过并在下次持久化时移除；打开失败时 `ShowError` 并从会话删除。
- 文件菜单子菜单在现有 `bindApplicationMenu` 的 `MenuFile` 尾部追加；菜单重建已有 120ms 防抖，不在每次输入时多做工作。
- 设置页"清空最近打开"只清 `Session.Opened`，不清 `DocStates`（阅读位置仍保留）。

### 5.4 全库搜索

新增 `internal/search/search.go`，纯逻辑、可测试：

```go
type Options struct {
    MaxFiles     int           // 0 = 300
    MaxPerFile   int           // 0 = 3
    MaxFileBytes int64         // 0 = 2 MiB
    Timeout      time.Duration // 0 = 8s
}

type Match struct {
    Path    string
    Line    int   // 1-based
    Text    string // 去空白、最多 120 字符
    Column  int    // 命中在 Text 中的起始字节
}

func Search(ctx context.Context, files []string, query string, opts Options) ([]Match, bool, error)
```

- `files` 由 UI 从当前工作区树收集，search 包不碰文件系统扫描，职责单一。
- 读取：`os.ReadFile` → `document.Decode` → `strings.ToLower` 后字面查找；按行切分求行号与上下文。
- 并发：`worker := 4`，结果汇总后按文件首次命中行排序；文件内按行号升序。
- 取消：`context.WithCancel`，新一轮输入取消上一轮；UI 只接受当前 `searchSeq` 的结果。
- 上限：文件数、每文件条数、总条数、单文件大小、总时长，全部在 `Options` 中；达到上限停止并返回 `truncated=true`。
- 结果展示：`hit:<path>:<line>`，`Label` 为命中行，`Description` 为 `相对路径:行号`；文件第一条前加文件图标与文件名分组。
- 跳转：`OpenDocumentFromUser(path)` 后在 `AfterFunc(20ms)` 里用 `DocIndex.BlockForLine(line)` 调 `jumpToBlock(block, line)`；若文档未加载完成则等 `DocLoadSeq` 变化后再试一次，最多 1 秒。

### 5.5 命令派发

`ui/commands.go` 一个 `quickCommands(st) []base.CommandItem`，把现有 `AppState` 方法包装成 `OnSelect`。命令只调用已有公开方法，不复制逻辑；新增的只有"插入图片""导出 HTML""在库中搜索"。

快捷键：

| 快捷键 | 动作 |
|---|---|
| `Ctrl+P` | 打开快速面板（文件模式） |
| `Ctrl+K` | 打开快速面板（命令模式） |
| `Ctrl+Shift+F` | 打开快速面板（内容搜索模式） |
| `Esc` | 关闭面板 |

不使用 `Ctrl+Shift+P`（与 Windows 输入法、部分终端冲突），统一用 `Ctrl+P`/`Ctrl+K`。

### 5.6 插入图片

- `PickFiles(Types: []string{".png", ...})`；多选按选择顺序插入。
- 复制前检查目标 `assets` 目录；`workspace.NextAvailableFileName` 生成不冲突名；`os.WriteFile` 失败时整体回滚已复制的文件（或保留并提示，首版选择"先全部复制成功再插入"，失败不插入）。
- 编辑/分栏：用 `st.EditorRef.Selections()` 取主选区起点，`st.EditorRef.Edit([]Edit{{Range, Text: md}})` 插入；插入后 `SaveCurrent` 交给现有防抖。
- 阅读模式：仅提示，不切模式、不改文件。
- 路径使用 `/`；含空格/括号的文件名用 `<assets/xxx yyy.png>`。

### 5.7 导出 HTML

新增 `internal/export/html.go`：

- 输入 `markdown` 源文本、文档路径、标题；输出 `[]byte`。
- 用已有 `goldmark` 与 GFM 扩展；不新增依赖，不引入 `goldmark-highlighting`；代码块输出 `<pre><code class="language-go">`，CSS 统一底色。
- 图片处理：解析 `![alt](src)` 与 HTML `<img>`；相对路径按文档目录解析；读到的图片按 MIME 转 data URI；超过 10 MiB 或读取失败保留原 `src`。
- 内联 CSS 由导出器自带常量生成，不读主题设置；导出物用于分享/打印，不随应用主题变化。
- `ui` 侧调用 `SaveFile`，回调里 toast；失败复用现有 `ErrSaveFile` 文案。
- 测试：固定 fixture 导出后比对关键结构（标题、表格、代码语言类、脚注、data URI 前缀），不做整页快照。

### 5.8 阅读进度

- `DocumentView` 在阅读/分栏容器顶部加 2pt 高的 `core.View`，宽度 `Pct(100)`，内部前景宽度 `Pct(progress*100)`。
- `progress` 由 `TopBlock / max(1, len(DocIndex.Blocks)-1)` 计算；脚注行也算一块。
- 只在阅读/分栏显示；编辑模式隐藏。颜色：`nsui.Alpha(colors.Text(), 0.10)`，背景透明。
- 不拦截点击：纯指示，不做"点击跳转"。

## 6. 数据与接口变更

| 文件 | 变更 |
|---|---|
| `internal/search/search.go`（新） | 全库搜索纯逻辑与选项 |
| `internal/search/search_test.go`（新） | 匹配、大小写、UTF-16、大小上限、超时、取消 |
| `internal/export/html.go`（新） | Goldmark 渲染、图片内嵌、内联 CSS |
| `internal/export/html_test.go`（新） | 结构断言与图片内嵌 |
| `ui/quickpanel.go`（新） | `QuickPanel`、文件/命令/搜索结果构造 |
| `ui/commands.go`（新） | 命令注册表与 `OnSelect` 派发 |
| `ui/state.go` | `QuickOpen/QuickMode/QuickQuery/QuickSeq` 信号；`OpenQuick(mode)`、`CloseQuick()`、`quickFiles()`、`openSearchHit()`、`InsertImage()`、`ExportHTML()` |
| `ui/shell.go` | 顶层挂 `QuickPanel`；`DocumentView` 加进度线；文档 `⋯` 菜单加"插入图片/导出 HTML" |
| `app.go` | `mod+p`、`mod+k`、`mod+shift+f`；文件菜单加"最近打开"子菜单 |
| `locales/zh-Hans.yaml`、`locales/en.yaml` | 面板标题/占位、命令名、搜索状态、图片与导出文案；改完跑 `go tool nsgo i18n` |
| `internal/session/store.go` | 不改结构；只增加清理 `Session.Opened` 的方法（`ClearOpened`） |

不新增持久化字段，`SchemaVersion` 不变。

## 7. 实施顺序

按可独立验收的切片推进，每片结束跑 `go build ./...` 与 `go test ./...`：

1. **数据与搜索包**：`internal/search` + 测试；不接 UI，先把边界（编码、上限、取消）钉住。
2. **快速打开文件**：`QuickPanel` + `Ctrl+P` + 文件列表缓存；验收"500 篇中 1 秒打开任意一篇"。
3. **命令面板**：注册表 + `Ctrl+K`；把现有菜单动作迁进来，不新增行为。
4. **最近打开**：面板首组 + 文件菜单 + 设置清理。
5. **全库搜索**：异步结果、跳转定位、取消与上限；验收"2 秒出结果、点结果到行"。
6. **产品优化**：进度线、空状态、焦点、快捷键文案。
7. **导航主线收尾**：locale、测试、审计遗留 15/17、发布说明。
8. **写作出口**：插入图片 → 导出 HTML，各自独立验收。

## 8. 验收

- `go vet ./...`、`go test ./... -count=1` 全绿；`go tool nsgo check` 通过。
- 新增测试：
  - `search`：中英文命中、UTF-16 解码、每文件 3 条上限、总上限、超大文件跳过、`context` 取消；
  - `quickpanel`：空查询分组、输入过滤、最近优先、无工作区空状态；
  - `app`：`Ctrl+P` 打开并选中文件、`Ctrl+Shift+F` 搜索并跳到行、`Esc` 关闭后焦点归还；
  - `export`：标题/表格/任务列表/脚注/代码语言、图片 data URI、超大图片保留原路径。
- 真机：
  - 500 篇、50 个文件夹的库：`Ctrl+P` 按键到可输入 < 100ms；输入到结果 < 50ms；打开到正文 < 500ms。
  - 全库搜索：命中 200 条以内 2 秒内；连续输入 5 次不卡顿、无旧结果闪回。
  - 网络盘/只读目录：搜索不崩、不弹系统错误；只显示"部分结果"。
  - 阅读进度线在 1x/2x 屏、浅色/深色主题下都可见但不抢眼。
  - 导出 HTML 在 Edge/Chrome 打开无横向滚动、代码块可读、图片完整；浏览器打印预览分页合理。

## 9. 风险

- **搜索 IO 抖动**：机械盘/网络盘上并发 4 个读取可能拖慢资源管理器；对策是单文件 2 MiB、总超时 8 秒、可取消、只搜当前工作区。若仍慢，降到并发 2 或改为"先搜文件名，停顿后再搜内容"。
- **结果相关性**：字面匹配没有分词，中文长句可能命中过多；首版靠结果上限与"补充关键词"提示控制，不引入排名模型。
- **面板与输入法**：中文输入法组合期间过滤可能闪动；NSGo `Command` 已有输入处理，沿用其行为，不在 `OnQueryChange` 里做重活。
- **最近打开含已删除文件**：打开前 `os.Stat`，失败即移除；不做后台批量清理。
- **导出样式漂移**：导出器自带 CSS 与阅读页不一致是有意为之；文档写清"导出版是分享版，不是阅读页截图"。
- **图片体积**：data URI 会让 HTML 膨胀约 1.33 倍；10 MiB 上限保证单文件可发送，超出部分保留相对路径并提示。
- **快捷键冲突**：`Ctrl+P` 在部分编辑器是"打印"，但本应用此前未占用；若用户反馈冲突，允许在设置中改键（本轮不做改键 UI）。
- **范围蔓延**：本轮只有导航主线，插入图片/导出放在同一版的最后；任何"顺手加标签/双链"都推迟到定位重新讨论之后。

## 10. 下一版候选（不在本轮）

- 持久全文索引：文件数 > 5000 或搜索 P95 > 2 秒时启动；届时再定索引位置、增量策略与隐私说明。
- 剪贴板图片粘贴：等 NSGo 编辑器提供粘贴回调，或改为"粘贴后检测剪贴板图片"的外壳钩子。
- 回收站页面：需要系统回收站枚举与恢复接口，成本高于收益，继续用资源管理器。
- 直接 PDF：需要打印/排版引擎；优先评估 NSGo 是否提供打印 API，避免自建 PDF 排版。
- 标签/收藏夹：与"文件夹即文库"冲突，先观察快速面板是否已消除需求。
- 多窗口：`desktop.OpenWindow` 已可用，但当前设置/会话是单例，需要先拆状态；不与本轮混做。

## 11. 实施结果（0.4.3，2026-12-03）

已完成：

- 快速面板 `ui/quickpanel.go`：`Ctrl+P` 文件、`Ctrl+K` 命令、`Ctrl+Shift+F` 内容搜索；面板只在打开时挂载，关闭即卸载，每次打开都是空查询和新焦点。
- 文件列表来自已扫描的项目树，按最近打开、修改时间排序；最近 10 条单独成组，命令插在最近之后，其余文件按项目分组。
- 命令注册表调用现有 `AppState` 方法，不复制逻辑；菜单与快捷键面板同步列出三个入口。
- 全库搜索 `internal/search`：字面匹配、不分大小写、并发 4、单文件 2 MiB、每文件 3 条、总计 300 条、8 秒超时、可取消；UTF-16 通过 `document.Decode` 解码。
- 搜索结果按文件分组，回车打开并定位到行；阅读/分栏定位块，编辑模式定位光标。
- 最近打开：文件菜单子菜单、面板首组、设置清空三项。
- 阅读进度线：阅读/分栏顶部 2pt，随 `TopBlock` 更新。
- 质量债：另存为不再写两遍（`document.Adopt`），`ExpandedDirs` 上限 4096，`Adopt` 有快照测试。
- 插入图片：`workspace.ImportImages` 复制到文档同级 `assets/`，重名加序号，单张 10 MiB 上限，失败清理本次副本；`ui/media.go` 在光标或选区插入相对路径，阅读模式先提示切换到编辑/分栏。
- 导出 HTML：`internal/export` 用 Goldmark GFM/Footnote 渲染，front matter 按阅读页的两列表格输出，样式内联，本地图片按文档目录解析并以 data URI 内嵌（总计 10 MiB），远程或超限图片保留原 `src`；成功后 toast 可直接在资源管理器中显示。

实现中的偏差：

- 空查询显示全部文件，而不是只显示当前项目前 10 篇。命令面板内部的全量列表已虚拟化，首屏仍是最近 10 条；全部文件让"输入即过滤"更直接，少一次数据切换。
- 原生"最近打开"菜单不做 `os.Stat` 预检，避免网络盘上每次菜单重建都等磁盘；打开失败由现有错误提示承担。
- 面板关闭不播放退场动画：NSGo 这个 nightly 在"动态打开含 `Command` 的 `Dialog`"时不会把模态放进树里；改为打开时挂载后恢复正常。

验证：

- `go test ./... -count=1` 全部通过；新增 `internal/search`、`internal/export`、`workspace.ImportImages` 与 `TestQuickPanelFilesCommandsAndSearch`、`TestImageMarkdownQuotesPathsAndEscapesAlt`。
- `go vet ./...`、`go tool nsgo check` 通过。
- `go tool nsgo test -target windows ./...` 26 项全部通过。
- 未在 500 篇真实库上量耗时；未在真实浏览器/打印机上检查导出分页。

0.4.3 已完成：快速导航、插入图片、导出 HTML。
