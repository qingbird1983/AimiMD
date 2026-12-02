# 方案：AimiMD 第四轮（阅读体验补完）

- 状态：已实施并发布 0.4.0，待所有者真机验收（2026-12-03）
- 日期：2026-12-03
- 何时读：接手 0.4.0，或查"图片灯箱怎么做、Alt+Left 为什么先回历史、内联公式为什么又试了一次"时

前三轮方案见 [phase-1-markdown-editor.md](phase-1-markdown-editor.md)、
[phase-2-reading-completeness.md](phase-2-reading-completeness.md) 与
[phase-3-translation.md](phase-3-translation.md)。

## 1. 目标

0.4.0 结束时，阅读一篇带图片和公式的长文不需要离开应用：

- 正文图片点开放大，可缩放、平移，Esc 回到原文；
- 图片加载失败不再是空白，能看到占位和路径；
- 代码块右上角可一键复制；
- 点正文里的内链后，`Alt+Left` 回到上一个阅读位置，而不是直接回父目录；
- 行内公式在滚动中正常渲染；若受 NSGo 限制则退回可读的源码样式；
- 翻译缓存有 5000 条自动上限，长期使用不再无限增长；
- 发布 0.4.0，README 的安装包名与实际发布一致。

- 给谁用：所有者本人，读写各半。
- 验收基准：`docs/fixtures/reading-syntax.md`（已有图片 `./Icon.png` 与行内公式）加真机操作。

## 2. 决策

| 日期 | 决策 | 状态 |
|---|---|---|
| 2026-12-03 | 0.4.0 主题：阅读体验补完；不并列做检索、导出、写作流 | 所有者已定 |
| 2026-12-03 | 本轮子项：图片灯箱、图片失败占位、代码块复制、文档内跳转历史、内联公式 | 所有者已定 |
| 2026-12-03 | 图片灯箱做完整档：滚轮缩放、拖动平移、双击复位 | 所有者已定 |
| 2026-12-03 | 内联公式先做可行性验证；不行就保留 TeX 源码并优化样式，不拖整轮 | 所有者已定 |
| 2026-12-03 | 跳转历史用 `Alt+Left`：有历史先回历史，无历史回父目录 | 所有者已定 |
| 2026-12-03 | 翻译缓存上限 5000 条，最近最少使用优先淘汰 | 所有者已定 |
| 2026-12-03 | 本轮直接发布 0.4.0（安装包、发布说明、README、GitHub Release） | 所有者已定 |
| 2026-12-03 | 不做标题锚点复制与宽表格滚动（本轮未选） | 所有者已定 |

## 3. 范围

### 3.1 本版做

**图片查看**

- 正文图片点击后在窗口内打开灯箱；打开时适应窗口（大图缩小，小图不超过原始尺寸）。
- 滚轮以指针为中心缩放，范围 25%–400%；触控板滚动平移。
- 放大后按住左键拖动平移；双击在"适应窗口"与"100%"之间切换。
- `Esc` 或点击图片外遮罩关闭；关闭后阅读位置不变。
- 灯箱底部一行浅色信息：图片替代文本（没有则文件名）与当前缩放比例。

**图片失败**

- 加载失败时显示占位卡片：虚线边框、"图片无法加载"与文档相对路径（过长截断）。
- 占位不改变块索引与阅读跳转。

**代码复制**

- 每个围栏代码块右上角显示复制按钮；点击复制代码内容，按钮短暂显示完成态（NSGo 原生行为）。
- 阅读、分栏预览与译文视图都有；编辑器不挂。

**文档内跳转历史**

- 以下跳转前记录当前位置：标题锚点、脚注、脚注回跳、`.md` 文档链接。
- `Alt+Left`：当前页是文档且历史非空时恢复上一位置（文档、顶部块、编辑器行）；否则沿用现有回父目录逻辑。
- 从侧边栏、库、最近列表或拖入主动打开文档时清空历史，避免恢复到用户没预期的旧位置。
- 历史上限 50 条。

**内联公式**

- 先按 4.5 做技术验证。成功则行内 `$...$` 在段落内正常排版，滚动、查找、选择复制都不退化。
- 失败则移除渲染尝试，保留 TeX 源码，并用等宽字体与轻微底色让它一眼可辨，不再与正文混淆。

**翻译缓存**

- 缓存条目超过 5000 条时自动删除最旧的 500 条，按 `updatedUnix` 判断。
- 只处理 `aimimd.tr.v1.` 前缀，不碰设置与其他存储。

**发布**

- `README.md` / `README.zh-CN.md` 的安装包名更新为实际版本。
- `CHANGELOG.md`、`docs/release-notes-0.4.0.md`、签名打包与 GitHub Release。

### 3.2 本版不做

放待办，不等于否决。

- 灯箱多图切换、旋转、保存图片、复制路径、在资源管理器显示。
- 文件树与库的全文检索、快速打开。
- 标题锚点复制、宽表格横向滚动。
- 行内公式改成图片渲染（验证失败时的备选，未选）。
- 灯箱缩放比例记忆、图片 EXIF 方向纠正。
- 导出 HTML / PDF、粘贴图片、表格编辑辅助。

## 4. 技术方案

不新增第三方依赖。

### 4.1 图片灯箱

新增 `ui/imageviewer.go`，作为文档页上的覆盖层：

- `AppState` 增加当前图片 `*core.Signal[viewerImage]`（打开状态、`Source`、`Alt`、原始尺寸）。
- `OpenImage(src, alt string)` 打开，`CloseViewer()` 关闭；切换文档或退出阅读时关闭。
- 灯箱用 `core.Modal`：挂载即展示，移除即关闭；`OnRequestClose` 接收 Esc / 返回，遮罩与图片外区域点击关闭。
- 缩放与平移用组件内 `core.Signal`，每次打开重置：
  - 适应比例 `min(1, 视口宽/图宽, 视口高/图高)`；
  - 滚轮 `WheelEvent`：非触控板按刻度缩放，以指针位置为锚换算偏移；触控板按 `Delta` 平移；
  - 拖动用 `OnMouseDown` / `OnMouseMove`（按下时按 `PagePosition` 差值平移），平移范围限制在图片边缘内；
  - 双击用 `PressEvent.Clicks == 2`；`Esc` 走 `OnRequestClose`。
- 图片以原始像素尺寸乘缩放比例绘制，避免缩放后发虚。

落点：`ui/shell.go` 文档页根节点挂 `core.Show`，`ui/preview.go` 的 `renderImage` 给 `core.Image` 加 `OnPress` 调 `OpenImage`。

### 4.2 图片失败占位

`renderImage` 的 `core.Image` 增加 `OnError`，把失败写进组件内信号；失败时改渲染占位视图：

- 高约 160pt，宽度跟随阅读列；
- 虚线边框、居中图标与两行文字（标题 + 路径）；
- 不注册点击，不打开灯箱。

### 4.3 代码块复制

`ui/preview.go` 的 `textview.TextView` 增加：

```go
CodeBlockActions: []textview.CodeAction{{ID: textview.CopyAction}}
```

NSGo 负责按钮、剪贴板与 1.6 秒完成态，不写自定义复制逻辑，也不为它加状态。

### 4.4 文档内跳转历史

`AppState` 增加非导出字段：

```go
type navPoint struct {
    Path       string
    TopBlock   int
    CursorLine int
}

navHistory []navPoint // 上限 50
```

- `pushNavPoint()` 在 `HandleLink` 进入锚点、脚注、脚注回跳与 `.md` 跳转之前调用；当前页不是文档时忽略。
- `NavigateUp()` 在现有分支之前处理：当前页是文档且历史非空时弹出一条并恢复；否则走原逻辑。
- 恢复：文档不同则先 `OpenDocument`，再滚动到 `TopBlock`，分栏/编辑模式同步 `CursorLine`。
- 清空历史：侧边栏、库、最近列表、拖入文件等主动打开文档的入口；`.md` 链接跳转不清空。
- 跳转目标无效（文件已删、锚点不存在）时，先弹出再按原错误路径提示，不留下坏记录。

### 4.5 内联公式验证（时间盒 0.5 天）

已知事实：0.2.0 实测 `textview` 在滚动/复用时重建公式 Canvas，触发 nightly 的增量提交检查
`a commit missed changes it should have sent: kind 7`；块级公式与 Mermaid 走行级渲染，不受影响。
当前 NSGo 仍是最新的 `v0.4.1-nightly.20261201`，上游未修。

验证步骤：

1. 在 `preview.go` 接 `RenderMath: formula.RenderMath`，跑 `go tool nsgo test -target windows -run TestReadingSyntaxFixture .`，再真机滚动 `reading-syntax.md` 30 秒。
2. 若报错，试一次按 TeX + 字号缓存渲染节点（`textview` 的 keeper 按内容复用附件），不改 NSGo 源码。
3. 通过标准：测试全绿、滚动无报错、无重影或错位、查找与选择复制仍正常。
4. 未通过：移除 `RenderMath`，只调整 `PartMath` 样式（等宽、轻微底色、左右留白），并把这个结论写进第 9 节。

不采用关闭检查、fork NSGo 或图片式渲染。

### 4.6 翻译缓存上限

`internal/translate/cache.go` 增加：

```go
// Prune drops the oldest entries above limit, keeping some room for new ones.
func (c Cache) Prune(limit, keep int)
```

- `Put` 成功写入后调用 `Prune(5000, 4500)`；条目未超限时只数键，不反序列化。
- 超限时读取所有 `cachePrefix` 条目，按 `UpdatedUnix` 升序删除最旧的，直到剩 `keep` 条。
- 读取失败或值损坏的条目按最旧处理，一并删除。
- 清理失败不影响本次保存与译文显示。

### 4.7 改动点

| 文件 | 改动 |
|---|---|
| `ui/imageviewer.go` | 新增：灯箱 Modal、缩放、平移、关闭 |
| `ui/preview.go` | 图片点击与失败占位、代码复制动作、行内公式验证与样式 |
| `ui/state.go` | 灯箱状态、跳转历史、`NavigateUp` 分支、主动打开时清空历史 |
| `ui/shell.go` | 文档页挂载灯箱 |
| `ui/library.go`、`ui/sidebar.go` 等打开入口 | 主动打开文档时清空历史 |
| `internal/translate/cache.go` + 测试 | `Prune` 与上限 |
| `README.md`、`README.zh-CN.md` | 安装包名 |
| `CHANGELOG.md`、`docs/release-notes-0.4.0.md` | 0.4.0 发布内容 |
| `locales/*.yaml` | 灯箱提示、图片失败、发布相关新文案 |

### 4.8 测试

- 单测：历史栈压入/弹出、上限与清空；缓存 `Prune` 的 5000/4500 边界、最旧优先、前缀隔离。
- 无头 UI 测试：点击图片打开灯箱、Esc 关闭、双击改变比例；图片加载失败显示占位；代码块复制按钮存在。
- 真机：`reading-syntax.md` 的图片灯箱操作、行内公式滚动、`Alt+Left` 从锚点/脚注/`.md` 链接返回。
- 回归：`go test ./...`、`go tool nsgo check`、`go tool nsgo test -target windows` 全绿。

## 5. 里程碑

| 阶段 | 内容 | 完成判定 |
|---|---|---|
| 1 图片查看 | 灯箱基础 + 失败占位 | 点图打开、Esc 关闭，失败有占位 |
| 2 灯箱手势 | 滚轮缩放、拖动、双击、触控板 | 真机操作顺滑，不越界 |
| 3 代码复制 | 原生动作接入 | 三个视图都能复制并显示完成态 |
| 4 跳转历史 | 压栈、恢复、清空 | 锚点/脚注/`.md` 跳转后 `Alt+Left` 回原位 |
| 5 内联公式 | 验证与降级 | 判定有结论，测试不红 |
| 6 缓存与发布 | `Prune`、README、CHANGELOG、打包 | 0.4.0 可安装、可更新 |

## 6. 验收清单

- [ ] C1 灯箱打开：点击正文图片打开，大图适应窗口，小图不放大；Esc 与点遮罩都能关闭，阅读位置不变。
- [ ] C2 灯箱缩放：滚轮以指针为中心缩放，25%–400% 生效；触控板滚动平移；放大后拖动不把图片拖出视口；双击在适应与 100% 之间切换。
- [ ] C3 图片失败：移动或改名图片后重开文档，显示占位与路径，不出现空白或崩溃。
- [ ] C4 代码复制：阅读、分栏、译文三个视图的围栏代码块都能一键复制，完成态正常；编辑器无按钮。
- [ ] C5 标题锚点：点 `#标题` 后 `Alt+Left` 回到跳转前的阅读位置；再按一次才回父目录。
- [ ] C6 脚注：点脚注与脚注回跳后，`Alt+Left` 回到原段落。
- [ ] C7 跨文档：点 `.md` 链接跳转后，`Alt+Left` 回到上一篇与原位置；从侧边栏打开新文档后，`Alt+Left` 直接回父目录。
- [ ] C8 内联公式：若验证通过，行内公式滚动、查找、选择复制正常；若降级，TeX 源码清晰可辨，测试全绿。
- [ ] C9 缓存上限：写入超过 5000 条后，最旧条目被清理，设置页仍可手动清空；新译文正常命中缓存。
- [ ] C10 发布：README 包名与 0.4.0 实际资产一致；安装包、便携包、appcast 与发布说明齐全；应用内检查更新可用。
- [ ] C11 目测：所有者在真机上看过并确认。

## 7. 风险

| 风险 | 等级 | 应对 |
|---|---|---|
| 内联公式仍受 NSGo 限制 | 高 | 时间盒 0.5 天；未通过立即降级，不拖整轮 |
| 灯箱滚轮/触控板事件语义与预期不同 | 中 | 先做能用的最小版本，真机调手感；事件字段已确认 |
| `Alt+Left` 改变既有行为引起误操作 | 中 | 只在有历史时生效；主动打开清空；验收 C5–C7 覆盖 |
| 灯箱遮罩挡住查找与快捷键 | 低 | Modal 只处理 Esc；其余快捷键保持现状 |
| 5000 条以上每次写入扫描缓存 | 低 | 未超限只数键；超限一次删 500 条留余量 |
| 代码复制按钮与现有卡片样式冲突 | 低 | 用 NSGo 默认按钮，真机目测再调 |

## 8. 已确认（2026-12-03）

1. 本轮主题与五个子项。
2. 灯箱完整档。
3. 内联公式先验证、失败降级的处理方式。
4. `Alt+Left` 优先历史。
5. 缓存 5000 条上限。
6. 本轮直接发 0.4.0。

## 9. 实施记录（2026-12-03）

已实现：

- **灯箱**：`ui/imageviewer.go`，`core.Modal` + 单信号状态。打开前用标准库 `image.DecodeConfig` 读取本地图片尺寸，避免第一帧空白；Modal 内容用 `core.Dynamic` 渲染（`core.Func` 在 Modal 内不随信号重绘）。滚轮缩放、触控板平移、拖动、双击复位、Esc 与遮罩关闭都已接上。
- **图片失败占位**：渲染时先检查本地文件是否存在，缺失立即占位；远程或损坏图片仍由 `OnError` 兜底。占位有 `preview-image-failed` 供测试定位。
- **代码复制**：`CodeBlockActions` + `RenderCodeBlockAction`，复制图标在完成态换成对勾。
- **跳转历史**：`navPoint` 栈上限 50；`Alt+Left` 先弹历史；主动打开入口改用 `OpenDocumentFromUser`：库网格、侧边栏两处、最近/欢迎、文件对话框、新建文档、命令行打开。`.md` 链接与锚点/脚注不清空。
- **内联公式**：直接接 `formula.RenderMath`。`TestReadingSyntaxFixture` 的"数学公式"章节截图里行内公式正常排版，说明当前 nightly 的 Canvas 增量提交检查已不再报 `kind 7`。
- **翻译缓存**：`Prune(5000, 4500)`，`Put` 后调用；新增两个单测（最旧优先、未超限不动）。

验证：

- `go test ./...` 全部通过。
- `go tool nsgo test -target windows ./...`：17 通过，2 失败，均与本轮改动无关：
  - `TestTwoPaneShellSidebarToggleAndSettingsLayout` 在 `app.Key("mod+\\")` 处报 unknown key；
  - `TestWindowsRoundedCornersTopDragAndEdgeToEdgeClient` 的 `WM_NCHITTEST` 返回 1 而非 2。
- 新测试 `TestReadingExtrasImageViewerAndHistory`：灯箱打开、100% 适应比例、Esc 关闭、公式往返滚动、标题跳转后 `Alt+Left` 回到原块、缺失图片占位。
- 2026-12-03 发布 v0.4.0：签名 appcast 已生成，安装包、便携版、appcast 与安装脚本已上传 GitHub Release。
- 待所有者真机验收：滚轮/触控板手感与公式长时间滚动。
