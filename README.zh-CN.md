<div align="center">

<img src="assets/Icon.png" alt="AimiMD" width="84" height="84" />

# AimiMD

**安静的本地优先原生 Markdown 阅读与写作工具**

[English](README.md) | 简体中文

[![Release](https://img.shields.io/github/v/release/qingbird1983/AimiMD?style=flat-square)](https://github.com/qingbird1983/AimiMD/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![Platform](https://img.shields.io/badge/Platform-Windows%20x64-0078D6?style=flat-square)](https://github.com/qingbird1983/AimiMD/releases)
[![Listed on Awesome NSGo](https://awesomensgo.dev/badge.svg)](https://awesomensgo.dev/apps/aimimd)

</div>

---

AimiMD 是一款基于 **Go** 与 **[NSGo](https://github.com/nsgo-dev/nsgo) v0.4.0** 构建的本地 Markdown 原生桌面阅读与写作工具——无 Electron、无 WebView，轻快安静、纯粹专注于本地纯文本 Markdown 文件，无需登录、无云端绑定。

## 界面预览

| 浅色阅读模式 | 深色阅读模式 |
| :---: | :---: |
| ![浅色阅读模式](docs/screenshots/read-light.png) | ![深色阅读模式](docs/screenshots/read-dark.png) |

| 分栏编辑与实时预览 | 文库卡片网格视图 |
| :---: | :---: |
| ![分栏模式](docs/screenshots/split-light.png) | ![文库卡片视图](docs/screenshots/library-light.png) |

<p align="center">
  <img src="docs/screenshots/settings-appearance.png" alt="设置页外观与毛玻璃透明度调节" width="760" />
</p>

## 核心特性

- **原生桌面质感**：无边框两栏原生窗口，支持 Windows 11 原生圆角、通栏拖拽标题栏、统一线宽的自定义窗口控制按钮、纯白浅色阅读区与中性深色主题，以及支持 `0%`–`100%` 实时透明度调节的 Windows 11 亚克力（Acrylic）半透明毛玻璃侧栏。
- **文件夹即文库**：直接打开任意本地文件夹作为文库，提供可拖拽调宽的树形侧栏、面包屑导航与虚拟化卡片网格（展示文件夹叠页与文档首段摘要），支持新建、重命名、在资源管理器中显示及移到回收站。
- **快速打开与全库搜索**：`Ctrl+P` 按文件名在全部已打开项目中跳转，空查询先列最近打开的文档；`Ctrl+K` 搜命令；`Ctrl+Shift+F` 搜当前项目的正文并直达命中行。
- **图片与分享**：插入图片时自动复制到文档同级的 `assets/` 并写入相对链接；导出单文件 HTML，本地图片直接内嵌，可用浏览器打印为 PDF。
- **阅读 / 分栏 / 仅编辑三模式**：使用 `Ctrl+\` 随时切换沉浸式阅读、左右同步分栏编辑与纯源码编辑，告别繁杂标签页干扰。
- **舒适排版与大纲目录**：基于 Goldmark 与 Chroma 代码高亮的虚拟化分块渲染；文档左侧提供实时定位的标题大纲；支持自定义正文字号、正文列宽（`640` / `720` / `880` / 全宽）与行高（`1.6` / `1.85` / `2.1`）。
- **内联查找与替换**：不遮挡正文的顶部内联搜索条，兼容阅读、分栏与编辑模式，支持区分大小写、全词匹配、正则表达式与仅选区搜索。
- **本地文件安全读写**：
  - 无损保留原文件编码（`UTF-8`、`UTF-8 BOM`、`UTF-16 LE`、`UTF-16 BE`）与换行符（`LF` / `CRLF`）。
  - 无法识别的非 UTF 编码文件自动以只读模式打开，避免破坏原文件。
  - 支持防抖自动保存（停止输入约 1 秒写入），并具备外部磁盘修改检测与冲突保护（覆盖磁盘 / 放弃更改并重载 / 另存副本）。
- **文档翻译阅读**：默认使用免费接口把外文文档整篇翻译成简体中文，设置里可选 Google、Microsoft、Yandex、爱词霸；需要更高质量时可切换任意 OpenAI 兼容 LLM（已预填 DeepSeek）。按块后台回填，完成一块显示一块；代码与公式原样保留，译文按原文块与引擎缓存，再次打开不再请求。免费引擎失败且已配置 LLM Key 时自动回退。译文只读、不写回文件，左侧大纲同步显示中文标题。
- **阅读细节**：正文图片点击打开灯箱，支持滚轮缩放、拖动平移与双击适应窗口；代码块一键复制；行内公式在段落内正常排版；点过文档内链接后，`Alt+Left` 回到离开时的阅读位置，没有历史时仍返回上一级目录。
- **双语界面**：内置 **简体中文** 与 **English**，支持实时无缝切换。

## 下载与安装（Windows x64）

### 方式一：从 GitHub Releases 下载

前往 [Releases 页面](https://github.com/qingbird1983/AimiMD/releases) 下载：

- **安装版**：`aimimd-0.4.3-windows-x64-setup.exe`（推荐）
- **绿色便携版**：`aimimd-0.4.3-windows-x64-portable.zip`（解压后直接运行 `AimiMD.exe`）

### 方式二：PowerShell 一键安装

```powershell
irm https://github.com/qingbird1983/AimiMD/releases/latest/download/install.ps1 | iex
```

> **提示**：推荐使用 Windows 11 以获得完整的半透明亚克力（Acrylic）侧栏材质与系统圆角体验；在 Windows 10 上会自动平滑回退为简洁的纯色中性侧栏。

## 常用快捷键

| 快捷键 | 功能 |
| :--- | :--- |
| `Ctrl+O` | 打开 Markdown 文件 |
| `Ctrl+Shift+O` | 打开文件夹（文库） |
| `Ctrl+N` | 新建 Markdown 文档 |
| `Ctrl+P` | 快速打开文档 |
| `Ctrl+K` | 命令面板 |
| `Ctrl+Shift+F` | 全库内容搜索 |
| `Ctrl+S` | 保存 |
| `Ctrl+Shift+S` | 另存为… |
| `Ctrl+\` | 循环切换视图模式（阅读 / 分栏 / 仅编辑） |
| `Ctrl+T` | 翻译文档 / 返回原文 |
| `Alt+←` | 有跳转历史时回到上一阅读位置，否则返回上一级文件夹 |
| `Ctrl+F` | 查找 |
| `Ctrl+H` | 查找与替换 |
| `F3` / `Shift+F3` | 下一个 / 上一个匹配项 |
| `Ctrl+,` | 打开 / 关闭设置 |
| `Esc` | 关闭查找条或退出设置 |

## 本地开发与构建

### 环境要求

- Go `1.27+`（项目通过 `go.mod` 的 `tool` 指令自动管理 NSGo CLI 工具链）

### 常用命令

```bash
# 启动本地原生桌面开发模式
go tool nsgo dev

# 修改 locales/*.yaml 后重新生成本地化代码
go tool nsgo i18n

# 执行本地化校验与静态检查
go tool nsgo check

# 运行全部单元测试与无头界面测试
go tool nsgo test ./...

# 运行 Windows 原生窗口与渲染快照测试
go tool nsgo test -target windows ./...

# 构建 Windows x64 可执行文件与安装包（输出到 dist/）
go tool nsgo build -target windows_x64

# 发布版还需要更新签名私钥，否则不会生成 appcast：
# NSGO_UPDATES_KEY=... go tool nsgo build -target windows_x64 -release-notes docs/release-notes-<version>.md
# 把安装包、便携包与 appcast-<target>.xml 一并上传到 GitHub Release。
```

## 目录结构

```text
AimiMD/
├── app.go                 # 应用入口、快捷键、系统菜单与生命周期
├── window_windows.go      # Windows 原生圆角与无边框标题栏拖拽集成
├── theme.json             # 浅色（纯白主区）与深色中性灰配色方案
├── nsgo.yaml              # NSGo 应用元信息、文件关联与发布配置
├── assets/                # 应用图标资源
├── docs/                  # 设计文档与界面截图
├── locales/               # 简体中文与英文国际化配置及生成代码
├── internal/
│   ├── document/          # 保留编码与行尾的安全文件读写及冲突检测
│   ├── markdown/          # 分块解析、标题大纲与中英文字数统计
│   ├── session/           # 用户设置与最近文库会话持久化
│   ├── translate/         # OpenAI 兼容客户端、分块筛选与翻译缓存
│   └── workspace/         # 文件夹树扫描、面包屑与文档增删改
└── ui/                    # 原生两栏外壳、毛玻璃侧栏、卡片文库、预览、编辑器与设置页
```

首轮架构与交互设计说明请参阅 [docs/design/phase-1-markdown-editor.md](docs/design/phase-1-markdown-editor.md)。

## 开源协议

本项目基于 [MIT License](LICENSE) 开源。
