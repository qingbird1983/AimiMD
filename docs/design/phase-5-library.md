# 方案：AimiMD 第五轮（库的宫格、列表与排序）

- 状态：已实施，待所有者真机验收（2026-12-03）
- 日期：2026-12-03
- 何时读：接手库页，或查"缩略图为什么不是截图、叠纸怎么动、卡片为什么不跟着窗口缩、排序怎么存的"
- 参考实现：Quiet.md `src/folder_card.rs`、`src/folder_page.rs`、`src/thumb_text.rs`、`src/thumb_style.rs`

前四轮方案见 [phase-1-markdown-editor.md](phase-1-markdown-editor.md)、
[phase-2-reading-completeness.md](phase-2-reading-completeness.md)、
[phase-3-translation.md](phase-3-translation.md) 与
[phase-4-reading-polish.md](phase-4-reading-polish.md)。

## 1. 目标

库页从"文件夹列表 + 几行文字摘要"变成 Quiet.md 那样的资料架：

- 文档卡片里是一页真实的 Markdown 排版（标题、正文、表格、代码、图片），不是截图，也不是纯文本摘要；
- 文件夹卡片是三层纸：前纸是第一个子文档的真实首页，后两张是微微错开的纸边；
- 指针落在卡片上，纸逐张升起、卡片轻微上浮、阴影加深，`+` 与 `…` 淡入；
- 卡片随窗口宽度等比缩放：窗口越宽列越多，卡片在区间内跟着放大；窄到放不下时先减列，再缩卡；
- 右上角可切换宫格/列表，可按修改时间、创建时间、最近访问、标题排序，文件夹优先可开关；
- 右键菜单与截图的 Quiet.md 对齐（按 AimiMD 的能力裁剪），置顶的条目排在最前。

- 给谁用：所有者本人，读写各半。
- 验收基准：`docs/fixtures/` 下的示例文档加一个真实笔记目录，在 1x 与 2x 屏各看一次。

## 2. 决策

| 日期 | 决策 | 状态 |
|---|---|---|
| 2026-12-03 | 缩略图是真排版，不用截图；图片按原图加载、显示尺寸约束 | 所有者已定 |
| 2026-12-03 | 宫格、列表、排序一起做，一次交付 | 所有者已定 |
| 2026-12-03 | 卡片随窗口等比缩放，列数优先 | 所有者已定 |
| 2026-12-03 | 不引入拖拽重排、拖入文件夹、多选批处理 | 本轮未选 |
| 2026-12-03 | 不做"下载"；桌面版没有下载语义，文档卡不出现该项 | 本轮未选 |
| 2026-12-03 | 缩略图加载真实图片，只约束显示尺寸 | 所有者已定 |
| 2026-12-03 | 动效用 `AnimatedValue` + `Spring` 逐帧弹簧，对齐 Quiet.md | 所有者已定 |

## 3. 范围

### 3.1 本版做

**宫格**

- 卡片整体固定 5:6（Quiet.md 原值，`folder_page.rs:1020`）：宽度由容器均分，高度 = 宽度 × 6/5；文档卡用 `AspectRatio 5/6` 保持，文件夹卡的 SVG 需要像素尺寸，由 `OnLayout` 量宽度后设 `Height = Pt(宽 × 6/5)`。字号与间距按列数档位，同一列数内拖动窗口只改尺寸，不重建卡片。
- 文档卡：缩略区显示文档前 24 个块的真排版（字号约为正文的 0.3 倍），底部 24pt 渐隐到卡片背景；图片按该文档所在目录解析相对路径，宽 100%、最高 54×s，失败回退占位；标题与元信息在缩略区下方，不被遮住。
- 文件夹卡：封套与封面各是一条 SVG 路径（`folderPlateSVG` / `folderFrontSVG`），几何取自 Quiet.md `folder_card.rs` 的 `back_plate` / `glass`：tab 占卡片高 6%、平顶宽 40%、斜肩落到 48.6%；封面左顶 59%、右顶 62%，在 44% 宽处斜降，圆角 18。封面是玻璃渐变——顶部 `stop-opacity 0.68`，42% 高度后 0.97，底部 1，纸张上的字会透出来、越往下越白；再加 1pt 描边把封面与白纸分开。两张纸 84% 宽、80% 高、`top 13.4%`，前纸是第一个子文档的真实缩略图（优先文件夹自己的文档，其次子目录），后纸是简化的标题条与灰线；纸张带 2pt/8pt 的柔和阴影。
- 卡片 hover：整卡上浮 3pt、阴影加深；前纸上升 6pt 并放大 3%，后两张分别上升 5/7pt；`+`（新建子文档）与 `…`（菜单）淡入；`Active` 时纸下沉 2pt。
- 卡片按下打开文件夹或文档；右键菜单与 `…` 菜单同源。

**列表**

- 表头四列：标题、修改时间、创建时间、最近访问；行高 48，悬停整行浅底，当前文档/文件夹选中。
- 行首图标区分文件夹与文档，标题省略号截断；时间列用等宽数字。
- 双击行与单击一致（打开）；右键同宫格菜单。
- 空文件夹、无工作区沿用现有空状态。

**视图与排序**

- 右上角工具栏新增"布局"按钮，菜单两组：
  - 视图：宫格（默认）/ 列表；
  - 排序：手动、最近访问、最近修改、创建时间、标题；
  - 分隔线后：文件夹优先（勾选）。
- 排序与视图存进 `Settings`，重启保留。
- "手动"就是工作区扫描顺序（目录与文件各按名称）；拖拽排序留待以后，文档里不假装支持。
- 置顶：`Settings.Pinned` 存绝对路径；排序时置顶组先于普通组，组内仍按所选排序。

**右键菜单**

| 动作 | 文件夹 | 文档 | 现有能力 |
|---|---|---|---|
| 新建子文档 | ✓ | — | `OpenPromptNewFile(dir)` |
| 在新窗口中打开 | ✓ | ✓ | 文件夹用 `OpenURL(file://)`；文档用系统默认程序 |
| 创建副本 | ✓ | ✓ | `workspace.Duplicate` |
| 移动到… | ✓ | ✓ | `PickDirectories` + `workspace.Move` |
| 在文件资源管理器中显示 | ✓ | ✓ | `desktop.RevealFile` |
| 添加到置顶 / 取消置顶 | ✓ | ✓ | 新增 `Settings.Pinned` |
| 重命名 | ✓ | ✓ | `OpenPromptRename` |
| 删除 | ✓ | ✓ | `DeleteTarget` → 回收站 |

**数据**

- `Entry.CreatedAt`：Windows 读 `CreationTime`，其他平台回退 `ModTime`。
- `Session.Opened`：`map[路径]Unix 秒`，打开文档时写入；列表"最近访问"读这里，读不到显示 `—`。
- `Settings.LibraryView`：`"grid"` / `"list"`，默认 `grid`。
- `Settings.LibrarySort`：`"manual"` / `"visited"` / `"modified"` / `"created"` / `"title"`，默认 `manual`。
- `Settings.LibraryFoldersFirst`：默认 `true`。
- `Settings.Pinned`：`[]string`，默认空。

### 3.2 本版不做

放待办，不等于否决。

- 拖拽卡片重排、把文档拖进文件夹（Quiet.md 有）。
- 多选与批量移动/删除。
- 缩略图里的 Mermaid/公式渲染；显示为带边框的源码块。
- 新窗口内的完整 AimiMD（本轮"在新窗口中打开"交给系统默认程序）。
- 导出/下载、打印、分享。
- 列表的列宽拖拽与自定义列。

## 4. 现状与差距

| 位置 | 现状 | 差距 |
|---|---|---|
| `ui/library.go` | `core.List` 宫格，列数 1–5，卡宽 212，缩略区固定 176 高 | 卡片不随列宽缩放；缩略区只有 4 行纯文本摘要 |
| `folderCardBody` | 单张纸 + 子文档标题列表 | 没有三层纸、没有倾斜与飘起 |
| `docCardBody` | `markdown.CardSnippet` 去语法的纯文本 | 没有标题层级、表格、代码块的版面 |
| `LibraryView` | 无 hover 上浮、无阴影动画、无卡片按钮 | 动效只到边框颜色 |
| 视图 | 只有宫格 | 没有列表、没有视图菜单 |
| 排序 | `workspace.Scan` 按名称排 | 没有运行时排序、没有持久化 |
| 右键菜单 | 重命名、显示、删除 | 缺新建子文档、副本、移动、置顶、系统打开 |
| 时间 | 只有 `ModTime` | 没有创建时间与最近访问 |

## 5. 方案

### 5.1 缩略图：真排版，缓存文档

不截图，也不把 Markdown 转成 HTML。直接用现有 `nsui.TextView` 渲染：

- 读文件头部 16 KiB（`workspace.ReadHead`），截到最后一个完整行；
- `textview.ParseWith(src, textview.Options{NoHTML: true, NoAlerts: false, Frontmatter: true}, ...)` 得到 `textview.Document`；
- 只取前 24 个顶层块，frontmatter 块整体丢弃（标题由卡片标签承担）；
- 缓存键与现有 snippet 相同：`小写路径|ModTime|Size`；缓存值 `{markdown string, doc textview.Document}`；
- 卡片拿到 `Document` 后交给 `nsui.TextView{Document: doc}`，`StyleOf` 用小字号版本：

| Part | 缩略图样式 |
|---|---|
| Root | `FontSize: 5×s`，`LineHeight: 7.2×s`，`Gap: 4×s` |
| Heading1–3 | `6.5/5.8/5.2×s`，Semibold，上下边距 3×s |
| Paragraph | `5×s`，`LineHeight: 7.2×s` |
| Code block | `4.2×s`，等宽，浅底，圆角 2 |
| Table | 单元格 `4.2×s`，细线 |
| Image | 100% 宽、最高 `54×s`，`Cover`，圆角 2；相对路径按该文档目录解析，失败回退灰块 |
| Rule | 1pt 线，上下 3×s |

其中 `s = 列宽 / 220`，与卡片缩放同一个比例。

瓶颈与对策：

- 解析在主线程外做（goroutine + `CX.Post`），卡片先画骨架（浅灰块 + 文件名），文档到了再替换；
- 每张卡只建 24 个块，列表虚拟化只渲染可见行，一屏约 12 卡；
- 缓存超过 400 项时按最近最少使用淘汰；切换工作区时清空（沿用 `clearPreviewCaches`）；
- 图片按原图解码，只在布局上约束到 `72×s`；大图仍可能拖慢首屏，若真机掉帧，下一步再加按显示尺寸的缩略缓存。

### 5.2 叠纸与动效

结构（一个卡片缩略区，`Position: Relative`）：

```
folder (relative, 宽 × 6/5)
├─ plate      SVG, 全幅, 斜切 tab 的封套
├─ sheets     absolute, 全幅, 裁剪到卡片圆角
│  ├─ paperBack   11% / 11%,  84% × 80%, rotate 2.5°, 标题条 + 灰线
│  └─ paperFront   8% / 13.4%, 84% × 80%, 第一个子文档的真实缩略图
├─ front      SVG, 全幅, 斜切顶边的玻璃封面（0.68 → 0.97 → 1）
└─ titleRow   absolute, 底部 14s, 标题 + 项数 + `+` / `…`
```

- 两个 SVG 用 `viewBox="0 0 257 310"`，`Width/Height` 由卡片 `OnLayout` 量得的宽度算成 `Pt`：Canvas 系节点的百分比尺寸在只有 `AspectRatio` 的父级里解析不出高度，之前画出来只有半张卡；
- 封面渐变填色的十六进制值按主题 `Surface` 生成并缓存（`sync.Map`），`currentColor` 在渐变 stop 里不跟随 `Style.Color`；
- 封面用 1pt 描边（`Surface` 与 `Text` 混合 12%）分开白封面与白纸；纸张用 `ShadowColor: Text 8%`、`ShadowOffset: 2`、`ShadowRadius: 8`；
- 卡片最外层 `core.View` 挂 `OnMouseEnter` / `OnMouseLeave`（`core.MouseEvent`），驱动每一层自己的 `*core.AnimatedValue`（0–1）；
- 进入 `core.Spring(v, 1, cfg)`，离开 `core.Spring(v, 0, cfg)`；参数对齐 Quiet.md 的 `Fade::new`：

| 节点 | Stiffness | Damping | 目标 |
|---|---|---|---|
| 整卡 | 320 | 24 | `translateY(-3)`，阴影加深 |
| 前纸 | 260 | 21 | `translateY(-6)` |
| 后纸 | 230 | 18 | `translateY(-9)` + `rotate(-2.5°)` |
| `+` / `…` | 260 | 21 | 透明度 0 → 1 |

- 绑定方式：`Style.Animated = &core.AnimatedStyle{TranslateY: core.Mul(v, core.Constant(-3)), Rotate: core.Mul(v, core.Constant(2.5)), ShadowRadius: core.Add(core.Mul(v, core.Constant(5)), core.Constant(3)), ShadowOpacity: core.Mul(v, core.Constant(0.10))}`；
- 按压：`OnPress` 先把一个 dip 值 `Set(1)`，再 `Spring(dip, 0, cfg)`，`TranslateY` 上叠加 `core.Mul(dip, core.Constant(2))`，形成下沉回弹；
- 减少动效：`cx.Env().ReduceMotion()` 为真时，`v.Set(target)` 直接到位，不跑弹簧；
- `Transition` 只留给边框与背景色，不再承担纸的运动。

### 5.3 等比缩放

`LibraryView` 根节点 `OnLayout` 拿内容宽度 `W`：

```
usable = W - 64                     // 与现有左右留白一致
cols   = clamp(floor((usable + 20) / 240), 1, 8)
scale  = 档位[cols]                   // 1.30/1.18/1.08/1.00/0.94/0.88/0.82/0.76
cardW  = (usable - 20*(cols-1)) / cols
cardH  = cardW * 6 / 5                // Quiet.md 的 5:6 卡片比例
```

- 卡片 `Width: 100%`、`AspectRatio: 5/6`，高度由宽度算出；标题字号用档位 `scale`。
- `List.NumColumns = cols`，`EstimatedSize ≈ 311 + 20*scale`，实际行高由测量修正。
- 只有列数变化才更新指标并重建网格；窗口连续拖动时 List 重新测量行高，但不重建卡片节点。

### 5.4 列表视图

- 一个 `core.List`，`EstimatedSize: 48`，行内 `Direction: Row`；
- 列宽：标题 `FlexGrow 1`，其余三列各 `150*s`，表头同宽；
- 行样式：`Group: "lib-row"`，`Hover: 背景 colors.Hover()`，选中用 `nsui.Alpha(colors.Text(), 0.08)`（与侧栏选中同档）；
- 文件夹行在标题前显示文件夹图标与子文档数；文档行显示文件图标；
- 时间格式：今天 `HH:mm`，昨天 `昨天 HH:mm`，本年 `M月D日 HH:mm`，往年 `YYYY年M月D日`；
- 最近访问无记录时显示 `—`，不参与该列排序的置底。

### 5.5 排序

排序在 `ui/library.go` 的 `libraryEntries()` 里做，不改 `workspace.Scan` 的存储顺序：

```
1. Pin 组优先（Pinned 里有的在前）
2. 文件夹优先（可选）：目录在前
3. 所选 key：
   manual   名称（目录、文件各自按 Name 比较，保持扫描顺序的稳定感）
   visited  Session.Opened[path] 降序；无记录置底
   modified ModTime 降序
   created  CreatedAt 降序
   title    DisplayName 升序（大小写不敏感）
```

- `manual` 下的文件夹优先与扫描顺序一致，不额外打乱；
- 排序结果用 `core.NewMemoFunc`，依赖 `TreeVersion`、排序设置、`Session.Opened` 版本号；
- 置顶切换后立即重排，不重扫目录。

### 5.6 菜单

宫格卡片与列表行共用一个 `nsui.ContextMenu` 构造器，按 `entry.IsDir` 增删项：

- 文件夹：新建子文档 / 在新窗口中打开 / 创建副本 / 移动到… / 在资源管理器中显示 / 置顶 / 重命名 / 删除
- 文档：在新窗口中打开 / 创建副本 / 移动到… / 在资源管理器中显示 / 置顶 / 重命名 / 删除
- 删除保持现有二次确认对话框；移动到用 `PickDirectories` 选目标目录，成功后刷新并保留当前位置。

"在新窗口中打开"：

- 文件夹与文档都用 `cx.OpenURL("file://"+path)` 交给系统：文件夹进资源管理器，文档进系统默认 Markdown 程序；
- 打开失败时退回应用内打开并提示，不静默失败。

## 6. 数据与接口变更

| 文件 | 变更 |
|---|---|
| `internal/workspace/workspace.go` | `Entry` 加 `CreatedAt time.Time`；`scanDir` 填值 |
| `internal/workspace/time_windows.go`（新） | `createdTime(info os.FileInfo) time.Time` 读 `CreationTime` |
| `internal/workspace/time_other.go`（新） | 回退 `info.ModTime()` |
| `internal/session/store.go` | `Settings` 加 `LibraryView`、`LibrarySort`、`LibraryFoldersFirst`、`Pinned`；`Session` 加 `Opened map[string]int64`；`Normalize` 填默认 |
| `ui/state.go` | 加缩略图缓存 `thumbCache`、`thumbInFlight`、`ThumbFor(entry)`；`RecordDocOpened(path)`；`TogglePin(path)`；`MoveEntry(path)` |
| `ui/library.go` | 拆 `libraryGrid` / `libraryList` / `libraryCard` / `libraryThumb` / `libraryMetrics` / `librarySortMenu`；重写 `folderCardBody`、`docCardBody` |
| `ui/shell.go` | header 右侧加布局菜单按钮（宫格图标），菜单含视图、排序、文件夹优先 |
| `ui/tokens.go` | 加 `cardLift` 等动效 token，避免散落魔法数 |
| `locales/zh-Hans.yaml`、`locales/en.yaml` | 视图、排序、菜单项、时间占位文案；改完跑 `go tool nsgo i18n` |

缓存数据结构：

```go
type thumbDoc struct {
    ModTime time.Time
    Size    int64
    Doc     textview.Document
}
```

不缓存 `TextView` 节点树，只缓存 `Document`；卡片重建时把 `Document` 交给 `nsui.TextView` 的 `Document` 字段。

## 7. 实施顺序

1. **数据**：`Entry.CreatedAt`、`Session.Opened`、`Settings` 四项与 `Normalize`。（已完成 2026-12-03）
2. **缩略图**：缓存、异步读取、`libraryThumb`、小字号 `StyleOf`、图片按目录解析、渐隐。（已完成）
3. **宫格卡片**：等比尺寸、三层纸、hover 动效、`+` 与 `…`。（卡片与三层纸、弹簧已完成；`+`/`…` 暂以右键菜单承担）
4. **列表**：列布局、时间格式、选中与悬停。（已完成）
5. **排序**：`libraryEntries`、菜单、持久化、置顶。（已完成）
6. **菜单**：统一构造器、移动、副本、系统打开。（已完成）
7. **文案与测试**：locale、`go tool nsgo i18n`、单测、真机检查。（已完成，真机待验收）

每步结束都要 `go build ./...`，第 2、3、5 步后各跑一次应用看真实观感。

## 8. 验收

- `go test ./...`、`go vet ./...` 通过；
- 现有 `TestWorkspaceLibraryCardGridAndBreadcrumbs` 不回归（保留 `library-view`、`library-grid`、文档标题文本）；
- 新增测试：
  - `workspace`：`CreatedAt` 在 Windows 非零、其他平台等于 `ModTime`；
  - `library`：五种排序的顺序、置顶优先、文件夹优先开关；
  - 缩略图：16 KiB 截断落在完整行、frontmatter 被丢弃、缓存键随 ModTime 变化；
  - app：宫格 → 列表 → 宫格切换后仍能打开同一个文档；
- 真机：1920、1366、1024、820 宽各看一次，卡片随宽度缩放、列数 8/5/4/3 变化，hover 动效不掉帧；
- 长目录：1000 个 Markdown 文件，进入目录首帧出骨架，2 秒内可见卡片逐步填充，滚动不卡死。

## 9. 风险

- **性能**：每张卡一次 `textview.Parse` 仍可能吃掉 1–3ms，一屏 12 张就是 12–36ms；对策是只解析可见卡片、缓存 `Document`、截断 24 块。若仍不够，降级为"标题 + 段落 + 代码块"的轻量结构缩略。
- **图片解码**：缩略图按原图解码，手机相机大图会占内存与时间；显示尺寸不能减小解码成本。真机掉帧时，下一步按 `72×s` 生成缩略缓存。
- **清晰度**：5pt 中文在 1x 屏是纹理，不是可读正文；这是缩略图的预期，不当作缺陷。2x 屏明显更好。
- **弹簧开销**：一屏 12 卡 × 4 个动画值，共 48 条曲线由平台动画图每帧评估，不占 Go 主线程；但低端机要实测，卡顿时退回 `Transition`。
- **列宽变化重建**：拖动窗口时 `List` 会重排行，hover 状态会丢；可接受，不在拖动中做动效。
- **Windows 创建时间**：部分文件系统/网络盘读不到，`CreatedAt` 回退 `ModTime`，排序会把两者混在一起；文档里写清。
- **最近访问**：只记录应用内打开，资源管理器里打开的文件不会更新；不读文件系统的 LastAccessTime（Windows 默认不更新）。
- **全绝对定位的父级测量为 0×0**：一个只有 `Position: Absolute` 子节点、自身没有确定尺寸的 `View`，量出来是 0×0，并把子节点全部裁掉。Canvas、SVG 的百分比宽高在这里解析不出高度，之前文件夹卡只画出半张卡就是这个原因。做法是让父级有真实尺寸（`OnLayout` 量宽度后设 `Height: Pt(...)`，或四边 inset 撑满一个已定尺寸的盒子）。
- **插值颜色不能带 alpha**：`AnimatedStyle` 的填色由 `core.Interpolate` 插值时，`RGBA(0xffffff, 0.12)` 这类半透明色会画成接近实色。过渡中的填色用不透明色；需要透明度就留在普通 `Style.Background` 上，或用 `Opacity` 单独控制。
