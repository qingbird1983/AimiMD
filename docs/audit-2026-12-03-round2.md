# AimiMD 代码审计（2026-12-03 第二轮）

## 范围与负载

- 范围：整个仓库（`app.go`、`window_windows.go`、`ui/`、`internal/`、`locales/`、测试与构建配置），重点覆盖 0.4.1–0.4.3 迭代新增模块（文库卡片、快速打开、全库搜索、图片插入、HTML 导出）以及全仓死代码与超长文件拆分评估。
- 假设负载：单用户、单桌面进程、单窗口；本地文库可能包含几千篇 Markdown 文档，偶尔打开来源不可信的第三方 Markdown 文件；翻译按块串行访问外部接口。
- 已运行：`go vet ./...`、`go test ./... -count=1`，均通过；通过 Go AST 全仓扫描与 `git grep` 核实死代码与多语言键引用。
- 未检查：`go tool nsgo test -target windows` 的 Windows 渲染快照测试、真实翻译端点、真实 Windows DWM 窗口消息回调、自动生成的 `locales/catalog_gen.go`。

## 结论

核心文件原子写入与主干测试基础扎实，上次审计遗留的“另存为双写”也已通过 `document.Adopt` 修复。但 0.4.2–0.4.3 引入了多处安全缺口、丢数据路径以及界面状态错乱 Bug，同时存在约 250 行手写死代码（含生成代码约 430 行）和 4 个职责高度混杂的超长 UI 文件。建议按 **1–4（安全与丢数据）→ 5–11（界面错乱与死循环）→ 12–15, 17–20（并发/死代码/重复/测试/细节）→ 16（按职责拆分）** 顺序执行。

---

## 必须修（Must fix）

### 1. HTML 导出同时存在脚本注入（XSS）与本地图片越界读取

`internal/export/html.go:30-33, 144-174`

- **是什么：** 导出功能把 Markdown 转成单文件 HTML，并把本地图片转成 Base64 嵌入。
- **问题：** Goldmark 开启了 `html.WithUnsafe()`，原样保留 Markdown 里的 `<script>` 等原始标签；同时 `dataURI` 不检查解析后的路径是否仍在文档目录内，`![](../../../../secret.png)` 或绝对路径图片会被悄悄读出并嵌进 HTML。
- **修法：** 去掉 `html.WithUnsafe()`；`dataURI` 解析路径后强制校验其位于文档目录内（或指定的根目录内），越界路径拒绝嵌入。
- **不修的后果：** 导出并打开第三方 Markdown 会执行恶意脚本，分享 HTML 时可能夹带本机私密图片或 SVG。

### 2. 点击 Markdown 链接未检查协议，可直接触发本地程序或危险协议

`ui/state.go:1851-1890`

- **是什么：** 预览区点击链接时由 `HandleLink` 决定应用内跳转还是交给系统打开。
- **问题：** 除锚点和 `.md` 路径外，其余链接原样传给 `st.CX.OpenURL(raw, ...)`，没有协议白名单。`file:///C:/Windows/System32/cmd.exe`、`../../evil.bat` 或危险协议一点就会交给系统外壳执行。
- **修法：** 调用 `OpenURL` 前用 `url.Parse` 校验 scheme，仅放行 `http`、`https`、`mailto`，其余拒绝并报错。
- **不修的后果：** 误点陌生 Markdown 中的链接即可触发本地可执行程序或危险系统协议。

### 3. 移除最后一个项目根会静默丢掉当前文档的未保存文字

`ui/state.go:751-779`

- **是什么：** 侧边栏右键点击项目根选择“从侧栏移除项目”时调用 `RemoveWorkspaceRoot`。
- **问题：** 移除当前活跃项目且列表剩余 0 个根时，绕过 `BeforeLeaveDoc` 直接清空 `st.Doc` 并将 `DocDirty` 置 `false`。关闭自动保存或在 1 秒防抖期内移除项目，编辑内容直接蒸发。
- **修法：** 移除当前活跃项目前统一走 `st.BeforeLeaveDoc(...)`，保存完成或冲突解决后再清空状态。
- **不修的后果：** 撤掉最后一个项目时静默销毁未保存的文字。

### 4. 移动、重命名或删除父文件夹时，当前打开文档的路径损坏或未保存编辑丢失

`ui/state.go:1290-1307, 1311-1344, 1377-1395`

- **是什么：** 文件树支持移动、重命名和删除文件夹，并需同步当前打开文档状态。
- **问题：** (a) `MoveEntryTo` 用不区分大小写的 `underPath` 命中后，却用区分大小写的 `strings.TrimPrefix` 拼接新路径，Windows 盘符大小写不一致会拼出坏路径；(b) `PromptRename` 只做精确路径相等比对，重命名父文件夹时不更新打开文档路径；(c) `ConfirmDeleteTarget` 只做精确路径比对，删除包含当前脏文档的文件夹时不先保存也不关闭文档。
- **修法：** 抽取大小写安全的路径改写函数（`filepath.Rel` + `filepath.Join`）；重命名与删除统一用 `underPath(doc.Path, target)` 检查，删除父文件夹前先保存其中的脏文档并关闭文档。
- **不修的后果：** 整理文件夹时丢失未保存编辑，或保存报错、在旧路径凭空复活旧目录。

### 5. 切换文档或分屏编辑时，顶部 Frontmatter 卡片永远停留在第一篇文档

`ui/preview.go:267-273`、`ui/shell.go:828-871`

- **是什么：** 预览列表顶部把 YAML 元数据（frontmatter）画成两列表格卡片。
- **问题：** `DocumentView` 切换文档不重挂载 `PreviewPane`，但 `core.List.Header` 是挂载时立即执行一次的静态函数 `func() core.Node { ... }()`。导致切文档或分屏编辑 frontmatter 后，头部永远停在第一篇文档的状态。
- **修法：** 把 `Header` 放进追踪 `blocks.Get()` 的 `core.Dynamic` 中。
- **不修的后果：** 连续阅读多篇文档或在分屏里改 YAML 头时，文档顶部元数据错乱或消失。

### 6. 文库网格和列表按索引 `i` 复用行，切换文件夹或排序后卡片内容串位

`ui/library_grid.go:99, 280-286, 1052, 1068-1174`

- **是什么：** 文件夹文库用 `core.List` 虚拟化展示卡片网格和四列文件表格。
- **问题：** `Key: func(i int) any { return i }` 按下标复用行，而 `libraryCard` 的文件夹/文档分支和 `libraryListRow` 的文件名、日期、访问时间和菜单都是在行创建时一次性静态求值的。进子文件夹或重排后，第 0 行类型或内容变化但组件被错误复用。
- **修法：** 把 `Key` 改为条目路径（`list[i].Path`，文件夹/文档分别标识或自带路径），同时在行内保持响应式读取。
- **不修的后果：** 进子文件夹、置顶或切换排序时，卡片类型错乱、列表显示旧文件夹的文件名与日期。

### 7. 翻译中途出错后，“重试失败”按钮永远不会显示

`ui/translatepane.go:33-71`

- **是什么：** 工具栏左侧 `translateProgress` 翻译中显示 `已完成/总数`，有失败块时切换为“重试失败”按钮。
- **问题：** `core.Show` 的 `Then` 只在 `When` 从 `false` 变为 `true` 时构建一次。翻译启动时 `TranslateBusy == true` 挂载了进度文字；中途或结束出现失败块时 `When` 全程维持 `true`，`Then` 永不重跑。
- **修法：** 改用 `core.Dynamic` 或拆成两个互斥的 `core.Show`（失败按钮 / 进行中进度）。
- **不修的后果：** 翻译部分失败后界面卡在 `N/N`，无法点击重试。

### 8. 设置页每改一项或敲一个字符就整页重建，输入框丢失焦点

`ui/settings.go:416, 438, 578-582`

- **是什么：** 设置页最外层 `core.Dynamic` 调用 `buildCategories` 构造全部设置项和两栏布局。
- **问题：** `buildCategories` 内部直接调用 `st.translateEngine()`（读取比较函数恒为 `false` 的 `st.Settings.Get()`）。只要在翻译输入框敲一个字或拖动透明度滑块，外层 `core.Dynamic` 就会把整棵设置页销毁重建。
- **修法：** 用只比较 `TranslateEngine` 的 `core.NewMemo` 隔离翻译分类，仅局部重建翻译引擎对应的输入项，避免触发整页重绘。
- **不修的后果：** 填 API 地址/模型/密钥时每敲一个字就丢焦点，拖滑块时整页剧烈重建。

### 9. 侧边栏“移动到...”子菜单永远停留在初次挂载时的旧目录快照

`ui/sidebar.go:28, 76-87`

- **是什么：** 侧边栏每一行的右键菜单和 `...` 菜单提供“移动到”目标文件夹列表。
- **问题：** `allFolders := st.FolderChoices("")` 写在 `SidebarTree` 顶层，只在初次挂载时执行一次。之后打开工作区或新建/删除文件夹，菜单列表永不更新。
- **修法：** 将目标文件夹列表移进响应 `rows.Get()` 的 `core.Dynamic` 中，并按行所属项目根分别生成目标文件夹列表。
- **不修的后果：** 启动无工作区时整个会话移动菜单为空；新建目录不出现，已删目录留在菜单里点击报错。

### 10. 图片灯箱打开远程未缓存图片或本地 WebP 时永远黑屏

`ui/imageviewer.go:48-75, 173-195`

- **是什么：** 点击阅读页图片打开全屏灯箱支持缩放和拖拽。
- **问题：** `localImageSize` 只导入了 gif/jpeg/png，不含 webp；遇到本地 `.webp` 或未加载完的远程图片时 `v.Natural.Width == 0`，L173 的 `else if v.Natural.Width > 0 && v.Natural.Height > 0` 为假，导致 `core.Image` 根本不挂载，`OnLoad` 永远不触发。
- **修法：** 只要非 SVG 就挂载 `core.Image`（尺寸未知时先给 1x1 或不可见占位等 `OnLoad` 回填真实尺寸），并导入 `golang.org/x/image/webp` 支持本地 WebP 尺寸解码。
- **不修的后果：** 点开本地 WebP 或远程未缓存图片，灯箱永远黑屏。

### 11. SVG 缓存把短命列表行的 Scope 存进全局表，滚出屏幕后信号失效

`ui/svgasset.go:58-87`

- **是什么：** `svgFor` 后台加载 SVG 并通过 Signal 通知预览行刷新。
- **问题：** 用列表行的临时 `cx` 创建 `e.signal := core.NewSignal(cx, ...)` 存入全局 `st.svgEntries`。列表行滚出屏幕销毁后，该 Signal 挂在死 Scope 上。
- **修法：** 改用 `core.NewSignal(st.CX, ...)` 绑定到应用级作用域。
- **不修的后果：** 滚动长文档时 SVG 徽章可能不刷新或触发生命周期异常。

---

## 应该修（Should fix）

### 12. 全库搜索在特殊大小写字符下偏移错位，且并发提前停止会漏掉靠前的文件

`internal/search/search.go:107-126, 171-191`

- **是什么：** `Ctrl+Shift+F` 全库搜索并发扫描文件并截取命中上下文。
- **问题：** `strings.Index(strings.ToLower(line), lowerQuery)` 的字节偏移被直接用于切原始 `line[:at]`，遇到大小写变长字符（如 `İ` U+0130）会偏移错位甚至切在 UTF-8 字符中间；同时多 worker 抢先触发 `stop` 会跳过排在前面的文件，且 feeder 循环不检查 `stop`。
- **修法：** 按 rune 偏移映射原始行位置；feeder 检查 `stop.Load()`，并在保证不漏前序文件（或按文件序收敛）后再截断。
- **不修的后果：** 超过 300 条命中时结果集合不稳定、漏靠前文件；特殊字符行片段截断错位。

### 13. 翻译测试连接跨线程读 UI Signal；译文模式下点击脚注链接无响应

`ui/translate.go:409-424`、`ui/state.go:1856-1869, 1908-1943`

- **是什么：** 设置页“测试连接”在后台发起试翻译；阅读页支持点击脚注来回跳转。
- **问题：** `TestTranslateConnection` 在 goroutine 内调用 `st.freeProvider()` 读了 `st.Settings.Get()`；`JumpToFootnote`/`JumpToFootnoteRef` 读 `Settings.ViewMode` 而非 `effectiveViewMode()`，`HandleLink` 检查原文 `DocIndex.Footnotes` 而非译文 `TranslatedNotes`。
- **修法：** 在启动 goroutine 前读取 `provider`；脚注跳转统一使用 `effectiveViewMode()` 并在翻译模式读 `TranslatedNotes`。
- **不修的后果：** 潜在数据竞争；编辑模式下看译文时脚注链接全部失效。

### 14. 空白文档缩略图反复读盘、保存后不刷新缩略图、重名图片上限覆盖旧图

`ui/state.go:2185-2187, 2229-2244`、`internal/workspace/images.go:63, 83-94`

- **是什么：** 文库缩略图缓存和图片导入重名处理。
- **问题：** (a) 0 块文档不写入 `thumbCache`，每次 `ThumbVersion` 递增都重复读盘；(b) `invalidateSnippet` 删了 `thumbCache` 却只增 `SnippetVersion` 未增 `ThumbVersion`；(c) `ImportImages` 用大小写敏感路径比对，且 `uniqueAssetPath` 达 10000 上限会返回原路径覆盖已有图片。
- **修法：** 空文档也写入 `thumbCache` 标记；失效缓存时递增 `ThumbVersion`；图片同路径判断改用大小写不敏感比较（及 `os.SameFile`），达上限返回错误。
- **不修的后果：** 含空白文件的目录反复读盘；保存后缩略图不刷新；极端重名覆盖用户旧图。

### 15. 大块历史死代码滞留（经全仓 grep 核实零引用）

`ui/state.go`、`internal/markdown/index.go`、`internal/workspace/workspace.go`、`internal/translate/`、`internal/workspace/images.go`、`locales/*.yaml`

- **是什么：** 0.4.1–0.4.2 改版后遗留的旧代码与废弃翻译键。
- **问题：** 包括旧摘要系统（`SnippetFor`、`snippetCache`、`SnippetVersion`、`snippetInFlight`、`markdown.CardSnippet`、`stripMarkdownPrefix`）、`workspace.Entry.PreviewNames`、`FrontmatterMeta` 5 个旧字段（`Title`/`Author`/`Date`/`Tags`/`Extra`）、4 个零引用导出符号（`translate.FreeProviders`、`translate.Translator`、`workspace.IsImageFile`、`AppState.IsDirExpanded`）以及 12 个未用 i18n 键。
- **修法：** 全部删除，并运行 `go tool nsgo i18n` 重新生成 `locales/catalog_gen.go`。
- **不修的后果：** 400+ 行无用代码干扰维护，且继续诱发误改死信号的 Bug。

### 16. 超长代码拆分评估（按职责拆分，不按行数硬拆）

- **必须拆（4 处）：**
  1. `ui/state.go`（2420 行）→ 拆为 `state.go`（结构体、构造与设置/会话）、`state_workspace.go`（项目树与刷新）、`state_document.go`（打开、保存、冲突、自动保存）、`state_files.go`（新建、重命名、删除、复制、移动、置顶）、`state_nav.go`（滚动同步、查找、链接与导航历史）、`state_thumbs.go`（缩略图缓存）。
  2. `ui/settings.go`（`SettingsPage` 单函数 1081 行）→ 拆出各分类构造函数与详情渲染函数，隔离翻译引擎局部动态区。
  3. `ui/shell.go`（1372 行）→ 5 个模态框拆入 `ui/dialogs.go`，`DocumentView` 和 `moreDocumentMenu` 拆入 `ui/document_view.go`，`shell.go` 只保留顶层窗口框架。
  4. `ui/library_grid.go`（1174 行）+ `ui/library.go`（283 行）→ `library.go` 更名为 `welcome.go`；`library_grid.go` 拆为 `library_grid.go`（网格与文件夹卡片）、`library_list.go`（列表视图）、`library_menu.go`（排序、布局菜单、右键菜单）。
- **顺手可拆（1 处）：**
  5. `ui/sidebar.go`（`SidebarTree` 572 行）→ 拆出平级函数 `sidebarRowMenu`、`sidebarRow`。
- **无需拆分：** `internal/markdown/index.go`、`ui/preview.go`、`ui/quickpanel.go`、`ui/translate.go` 各自职责内聚，保持现状。

### 17. 三处重复实现且规则分歧

`internal/export/html.go:72-89`、`ui/library_grid.go:801-817`、`ui/state.go:1988-1997`

- **是什么：** Frontmatter 切分、本地资源路径解析、Markdown 扩展名判断各写了两遍。
- **问题：** `export.splitFrontMatter` 与 `markdown.frontmatterEnd` 对末尾无换行处理不一致；`resolveThumbAsset` 漏了 `url.PathUnescape`；`isMarkdownPath` 重复硬编码扩展名。
- **修法：** 导出 `markdown.SplitFrontmatter` 供 `export` 复用；抽共用 `resolveAssetFrom(docPath, src)`；`isMarkdownPath` 复用 `workspace.IsMarkdownFile`。
- **不修的后果：** 规则持续漂移，同一文档在不同视图行为不一致。

### 18. 高风险新路径缺少回归测试

- **是什么：** 现有测试未覆盖上述 1–14 号缺陷。
- **修法：** 为 HTML 安全导出、安全链接校验、移除最后项目保护脏文档、父目录重命名/删除保护、Frontmatter 切文档更新、文库行 Key 不串位、翻译失败显示重试按钮、设置页翻译引擎局部更新等路径补齐精准测试。

---

## 可以缓（Nice to have）

### 19. 两处硬编码中文、只读文档翻译入口不一致与 HTML 导出阻塞 UI 线程

`internal/export/html.go:57`、`ui/library_grid.go:819-833`、`ui/quickpanel.go:478`、`ui/media.go:108`

- **修法：** HTML 导出支持传入 `Lang`（跟随当前界面语言）并改为后台 goroutine 渲染后 `Post` 弹保存框；文库日期按当前语言格式化；命令面板对只读文档开放只读翻译命令。

### 20. 两处小转义遗漏（表格图片 `src` 与新窗口打开 `file:///`）

`ui/preview.go:717`、`ui/library_grid.go:844`

- **修法：** `fitTableImages` 对 `parts[2]` 使用 `htmlAttr`；`openNew` 使用 `url.URL` 构造正确转义的 `file:///` URI。

---

## 执行结果（2026-12-03）

全部 20 项审计问题均已完成：

### 必须修（1–11）

- **1. HTML 导出安全：** 移除 `goldmark` 的 `html.WithUnsafe()`，阻断原始 `<script>` 等标签注入；`dataURI` 强制校验相对图片与符号链接目标均位于文档所在目录之内，拒绝 `../` 越界与绝对路径图片嵌入。
- **2. 链接协议白名单：** `HandleLink` 调用 `OpenURL` 前通过 `isAllowedExternalURL` 仅放行 `http`、`https`、`mailto`，拒绝 `file://`、相对可执行路径与危险协议。
- **3. 移除最后项目根保护脏文档：** `RemoveWorkspaceRoot` 在移除当前活跃项目前统一走 `BeforeLeaveDoc`，保存或处理冲突后再清空工作区状态。
- **4. 父目录移动/重命名/删除：** 新增大小写安全的 `rebasePath` 同步更新 `Doc.Path` 与 `CurrentFolder`；`PromptRename` 和 `MoveEntryTo` 统一用 `rebasePath`；`ConfirmDeleteTarget` 用 `underPath` 检查删除父目录时先保存并关闭其中的脏文档。
- **5. Frontmatter 头部动态刷新：** `PreviewPane` 的 `core.List.Header` 改为包裹在追踪 `blocks.Get()` 的 `core.Dynamic` 中，切文档或分屏编辑时实时更新。
- **6. 文库行唯一 Key：** 网格和列表的 `Key` 改为按 `[2]any{IsDir, Path}` 生成，列表行改为响应式读取，消除进入子文件夹或切换排序时的卡片/行复用串位。
- **7. 翻译失败重试按钮：** `translateProgress` 由 `core.Show` 改为 `core.Dynamic`，翻译中途或结束出现失败块时立即切出 `translate-progress-retry` 按钮。
- **8. 设置页防整页重建：** 用只比较 `TranslateEngine` 的 `core.NewMemo` 隔离翻译分类，输入 URL/模型/密钥或拖动毛玻璃滑块不再销毁重建整个 `SettingsPage`。
- **9. 侧边栏移动菜单实时更新：** 移除挂载期静态 `allFolders` 快照，改为在 `core.Dynamic` 内按每个项目根实时通过 `FolderChoicesIn` 生成目标目录列表。
- **10. 图片灯箱远程/WebP 加载：** 导入 `golang.org/x/image/webp` 支持本地 WebP 尺寸读取，且对初始未知尺寸的非 SVG 图片仍挂载 `core.Image` 等待 `OnLoad` 回填后显示。
- **11. SVG 缓存 Scope 生命周期：** `svgFor` 改为使用应用级 `st.CX` 创建共享 Signal，避免虚拟列表行回收后销毁缓存 Signal。

### 应该修（12–18）

- **12. 全库搜索偏移与并发顺序：** 新增 `indexLowerRune` 正确映射大小写变长 Unicode 字符（如 `İ` U+0130）到原行 rune 下标；并发扫描改为按连续前缀命中数触发 `stop` 且 feeder 检查 `stop`，保证结果按文件序确定且不漏前序文件。
- **13. 翻译测试连接与译文脚注跳转：** `TestTranslateConnection` 在启动 goroutine 前读取 `provider`；脚注跳转与边界检查改用 `effectiveViewMode()` 和 `activeFootnotes()`/`activeBlockCount()`。
- **14. 缩略图缓存与图片导入重名：** 空文档写入 `thumbDoc{empty: true}` 防止反复读盘；`invalidateThumb` 正确递增 `ThumbVersion`；`ImportImages` 用大小写不敏感与 `os.SameFile` 判定同文件，重名达上限返回错误而非覆盖原图。
- **15. 死代码与废弃 i18n 键清理：** 删除整套旧摘要系统（`SnippetFor`/`snippetCache`/`SnippetVersion`/`snippetInFlight`/`markdown.CardSnippet`/`stripMarkdownPrefix`）、`workspace.Entry.PreviewNames`、`FrontmatterMeta` 5 个旧字段、4 个零引用符号（`translate.FreeProviders`、`translate.Translator`、`workspace.IsImageFile`、`AppState.IsDirExpanded`）以及 12 个废弃中英文多语言键，并运行 `go tool nsgo i18n` 重新生成 `locales/catalog_gen.go`。
- **16. 超长 UI 文件按职责拆分：**
  - `ui/state.go`（2420 行）→ `state.go`（621）、`state_workspace.go`（458）、`state_document.go`（429）、`state_files.go`（366）、`state_nav.go`（570）、`state_thumbs.go`（118）。
  - `ui/shell.go`（1372 行）→ `shell.go`（656）、`document_view.go`（375）、`dialogs.go`（363）。
  - `ui/library_grid.go`（1174 行）+ `ui/library.go`（283 行）→ `library_grid.go`（707）、`library_menu.go`（305）、`library_list.go`（212）、`welcome.go`（283）。
  - `ui/settings.go`（1105 行，单函数 1081 行）→ `settings.go`（572）+ `settings_categories.go`（608）。
  - `ui/sidebar.go`（`SidebarTree` 572 行）→ 拆平为 `SidebarTree`、`sidebarRow`、`sidebarRowMenu`、`sidebarRowIcon`、`sidebarRootChevron`。
- **17. 重复实现合并：** 导出 `markdown.SplitFrontmatter` 供 `export` 共用；抽共享 `resolveAssetFrom`（带 `url.PathUnescape`）供正文与缩略图共用；`isMarkdownPath` 复用 `workspace.IsMarkdownFile`。
- **18. 新增回归测试：** `internal/export/html_test.go`、`internal/search/search_test.go`、`internal/markdown/index_test.go`、`internal/workspace/images_test.go`、`ui/state_helpers_test.go`、`audit_round2_test.go`。

### 可以缓（19–20）

- **19. 国际化与异步导出：** `export.Options.Lang` 跟随当前语言，`ExportHTML` 改后台 goroutine 渲染后 `Post` 弹保存框；`formatLibraryDate` 区分中英文格式；命令面板放开只读文档的只读翻译命令。
- **20. 转义补齐：** `fitTableImages` 对 `src` 使用 `htmlAttr`；文库“在新窗口打开”改用 `url.URL` 构造转义后的 `file:///` URI。

### 验证

- `gofmt -w .` 已执行。
- `go tool nsgo i18n` 与 `go mod tidy` 已执行。
- `go tool nsgo check` 通过（catalogs + vet）。
- `go vet ./...` 通过。
- `go test -race ./... -count=1` 全部包零竞态通过。
- `go tool nsgo test -target windows ./...` 全部 32 项原生 Windows 桌面渲染、视觉快照与 DWM 测试通过（`32 passed, 0 failed, 0 skipped`）。
