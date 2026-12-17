<div align="center">

<img src="docs/images/icon.png" alt="Tacode 图标" width="128" height="128" />

# Tacode

**为中文写作与日常纯文本而生的 macOS 原生轻量编辑器**

每文稿一窗口 · 中英文 2∶1 严格等宽 · 按需 Markdown 预览 · 轻量词法语法高亮

[![Release](https://img.shields.io/github/v/release/Abelliuxl/tacode?style=flat-square&color=0d7471&label=Release)](https://github.com/Abelliuxl/tacode/releases/latest)
[![Platform](https://img.shields.io/badge/macOS-Apple%20Silicon%20%26%20Intel-24282b?style=flat-square&logo=apple&logoColor=white)](https://github.com/Abelliuxl/tacode/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.27%20%2B%20MyGo-00ADD8?style=flat-square&logo=go&logoColor=white)](https://github.com/egoist/mygo)
[![Zero CGO](https://img.shields.io/badge/CGO-Disabled-5ec0b8?style=flat-square)](#本地构建与测试)
[![License](https://img.shields.io/github/license/Abelliuxl/tacode?style=flat-square&color=6c7278)](LICENSE)

[**📥 下载最新版**](https://github.com/Abelliuxl/tacode/releases/latest) · [**🌐 项目主页**](https://abelliuxl.github.io/tacode/) · [**✨ 核心特性**](#核心特性) · [**⌨️ 快捷键**](#快捷键与操作) · [**🛠️ 从源码构建**](#本地构建与测试)

</div>

<br />

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/editor-dark.png" />
    <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/editor-light.png" />
    <img src="docs/screenshots/editor-light.png" alt="Tacode 编辑界面" width="840" />
  </picture>
</p>

<p align="center">
  <sub>↑ 随 GitHub 外观自动切换浅色暖纸 / 深色石墨主题 · 中英文表格与制表位严格 2∶1 对齐</sub>
</p>

---

## 核心特性

- **中英文 2∶1 严格等宽排版** — 内置基于 [Sarasa Mono SC 1.0.44](https://github.com/be5invis/Sarasa-Gothic/releases/tag/v1.0.44) 裁剪的 `Tacode Mono`，拉丁字母、数字与标点和 macOS 冬青黑体简体中文严格保持 `1∶2` 宽度（默认 14 pt 下英文 7 pt、汉字 14 pt），同时修正中文后的 Tab 制表位对齐，让表格、清单与代码注释始终齐整。
- **纸面浅色与沉静深色** — 浅色采用暖象牙纸面（`#fdfcf8`）与深青绿点缀（`#0d7471`），深色采用沉静石墨灰（`#1c1e20`）与柔光青绿（`#5ec0b8`）；主题注入全部原生控件，支持跟随系统、浅色或深色自由切换。
- **按需 Markdown 预览（本地沙箱）** — 点击右上角眼睛按钮或按 `⇧⌘P` 随时切换 680 px 舒适阅读排版；预览视图按需创建、返回编辑即释放并完整保留光标选区；图片加载通过 `os.OpenRoot` 仅限文稿目录及子目录，**绝不自动请求网络图片**。
- **轻量词法语法高亮 & ⌘ 点击链接** — 按文件名自动识别 MyGo 内置语言，仅做纯词法着色、不启动语言服务器；未命名文稿、`.txt`、`.log` 及正文超过 2 MiB 的大文件自动降级为仅高亮网址；所有模式下按住 `⌘` 点击 HTTP/HTTPS 链接均可直接打开。
- **严谨的 UTF-8 文稿读写** — 每文稿一窗口，关闭最后一个窗口即干净退出；支持拖放文件入窗，原样保留 UTF-8 BOM 与原有换行符（LF / CRLF / 混合换行）；遇到二进制数据或无效 UTF-8 编码直接拒绝，保护原文件不被破坏。
- **纯 Go + MyGo 原生构建** — 基于 Go 1.27 与 [MyGo](https://github.com/egoist/mygo) 构建，全程 `CGO_ENABLED=0`，无 Electron、无 WebView、无后台常驻进程，启动即写。

---

## 界面预览

### Markdown 阅读预览与轻量代码高亮

<table>
  <tr>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/preview-dark.png" />
        <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/preview-light.png" />
        <img src="docs/screenshots/preview-light.png" alt="Markdown 预览模式" width="100%" />
      </picture>
      <br />
      <sub><strong>Markdown 预览</strong>（<code>⇧⌘P</code>）· 680 px 纸感阅读排版</sub>
    </td>
    <td width="50%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/code-dark.png" />
        <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/code-light.png" />
        <img src="docs/screenshots/code-light.png" alt="轻量语法高亮" width="100%" />
      </picture>
      <br />
      <sub><strong>轻量词法高亮</strong> · 注释内网址依然支持 <code>⌘</code> 点击</sub>
    </td>
  </tr>
</table>

### 字体对齐检测与经典 Finder 文稿图标

<table>
  <tr>
    <td width="56%" align="center">
      <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/settings-dark.png" />
        <source media="(prefers-color-scheme: light)" srcset="docs/screenshots/settings-light.png" />
        <img src="docs/screenshots/settings-light.png" alt="字体与字号设置" width="380" />
      </picture>
      <br />
      <sub><strong>设置窗口</strong>（<code>⌘,</code>）· 实时测量 2∶1 字符宽度，支持 11–28 pt 字号</sub>
    </td>
    <td width="44%" align="center">
      <img src="docs/images/txt-icon.png" alt="TXT 文档图标" width="116" />
      &nbsp;&nbsp;&nbsp;
      <img src="docs/images/md-icon.png" alt="MD 文档图标" width="116" />
      <br /><br />
      <sub><strong>配套 Finder 文稿图标</strong><br />专为纯文本（TXT）与 Markdown（MD）设计</sub>
    </td>
  </tr>
</table>

---

## 下载与安装

前往 [**GitHub Releases**](https://github.com/Abelliuxl/tacode/releases/latest) 下载对应架构的 `.dmg` 安装镜像，打开后将 `Tacode.app` 拖入 `Applications`（应用程序）即可。

| 安装包 | 适用机型 | 说明 |
| --- | --- | --- |
| `Tacode-v0.1.0-macOS-arm64.dmg` | Apple Silicon（M1 / M2 / M3 / M4） | 体积最小，推荐 Apple 芯片用户 |
| `Tacode-v0.1.0-macOS-x86_64.dmg` | Intel Mac | 适用于 x86_64 架构 Mac |
| `Tacode-v0.1.0-macOS-universal.dmg` | Apple Silicon + Intel 通用 | 单包兼容全系列 Mac |

> [!NOTE]
> **关于首次打开时的 macOS 安全提示（未公证说明）**
>
> 当前发布的安装包采用本机 ad-hoc 临时签名，未经过 Apple 开发者公证（Notarization）。从浏览器下载后首次启动时，macOS 可能会提示“无法验证开发者”或“已损坏”。可任选以下方式放行：
>
> 1. **终端一行命令（推荐）**：将 `Tacode.app` 拖入 `/Applications` 后，运行：
>    ```sh
>    xattr -dr com.apple.quarantine /Applications/Tacode.app
>    ```
> 2. **系统设置放行**：在“系统设置 → 隐私与安全性”底部点击“仍要打开”。

### 设为 Finder 默认编辑器

应用包声明了 `TXT` 与 `Markdown` 文稿类型图标。若希望双击文本或 Markdown 文件时默认用 Tacode 打开：

1. 在 Finder 中选中任意 `.txt` 或 `.md` 文件，按 `⌘I` 打开“显示简介”。
2. 在**打开方式**中选择 **Tacode**。
3. 点击**全部更改…**（两种格式可分别设置）。

> Tacode 不会修改 Dock 固定项或系统的最近使用设置。

---

## 快捷键与操作

打开 `Tacode.app` 即可直接开始输入，也可以直接将文件拖入窗口打开。

| 操作 | 快捷键 / 入口 |
| --- | --- |
| 新建 / 打开 / 保存 / 另存为 | `⌘N` · `⌘O` · `⌘S` · `⇧⌘S` |
| 查找 | `⌘F` |
| 整篇复制（预览时同样复制原文） | 右上角双页按钮 |
| 预览 Markdown / 返回编辑 | 右上角眼睛按钮 或 `⇧⌘P` |
| 打开正文中的 HTTP/HTTPS 链接 | 按住 `⌘` 点击高亮网址 |
| 放大 / 缩小 / 恢复默认字号 | `⌘=` · `⌘-` · `⌘0`（支持 `11–28 pt`） |
| 字体与字号设置 | `Tacode → 设置…` 或 `⌘,` |
| 跟随系统 / 浅色 / 深色主题 | 菜单栏 → **显示** |
| 关闭文稿 / 退出应用 | `⌘W` · `⌘Q`（未保存修改自动提醒） |

---

## 字体与语法高亮细节

### 字体（Tacode Mono）

- 默认 `Tacode Mono` 选用 [Sarasa Mono SC 1.0.44](https://github.com/be5invis/Sarasa-Gothic/releases/tag/v1.0.44) 的拉丁字母、数字与标点字形，汉字交给 macOS 系统自带的**冬青黑体简体中文**。
- 默认 `14 pt` 字号下，英文字母宽 `7 pt`，汉字宽 `14 pt`，制表位宽度为 4 个英文字符；组合字符、特殊符号与 emoji 的实际宽度取决于字体。
- 在设置窗口中可搜索本机全部已安装字体，样例下方的绿/琥珀色圆点基于**实际塑形测得的字符宽度**给出 2∶1 对齐提示；切换后即时同步所有窗口与 Markdown 预览，不修改文稿内容；若已选字体被卸载则自动回退至默认字体。

### 语法高亮与编码边界

- 按文件名自动匹配 MyGo 内置分词器，另存为或重载文稿后自动更新，仅影响显示、不改变 Tab 行为，也不启动语言服务器。
- 未命名文稿、`.txt`、`.log`、未识别扩展名以及正文超过 **2 MiB** 的文稿仅高亮 HTTP/HTTPS 链接，保持极速滚动与编辑体验。
- 支持 UTF-8 纯文本（包括 TXT、Markdown、日志、常见代码与无扩展名文本），原样保留 UTF-8 BOM 与换行符，拒绝二进制 NUL 与无效 UTF-8 字节序列。

---

## 本地构建与测试

环境要求：macOS、Go `1.27.3` 及系统自带的 `sips`、`iconutil`、`codesign`、`hdiutil`。

```sh
# 1. 本地构建、ad-hoc 签名并同步安装到 /Applications/Tacode.app
./scripts/build.sh
open /Applications/Tacode.app
```

```sh
# 2. 运行全部单元测试与静态检查
source scripts/go-env.sh
"$GO" test -trimpath ./...
"$GO" vet -trimpath ./...
```

```sh
# 3. 构建多架构 Release 发行包（arm64 / x86_64 / universal DMG + SHA256SUMS）
./scripts/release.sh v0.1.0
```

### 重新生成字体子集（可选）

仓库已包含构建所需的 `TacodeMono-Regular.ttf` 与 `TacodeMono-Bold.ttf`。如需自行重切字体子集：

1. 从 [Sarasa Gothic v1.0.44](https://github.com/be5invis/Sarasa-Gothic/releases/tag/v1.0.44) 下载 `SarasaMonoSC-TTF-Unhinted-1.0.44.7z`，将 Regular、Bold 两个 TTF 解压到同一目录。
2. 在安装了 `fonttools` 的 Python 环境中运行：
   ```sh
   python3 scripts/font-subset.py <字体目录>
   ```

---

## 开源许可与致谢

- **Tacode 源码**：基于 [MIT License](LICENSE) 开源。
- **GUI 框架**：基于 [MyGo](https://github.com/egoist/mygo) 构建。
- **内置字体**：`Tacode Mono` 衍生自 Sarasa Mono SC 1.0.44，遵循 [SIL OFL 1.1](assets/fonts/OFL.txt)。
- **图标与第三方声明**：详见 [图标说明](assets/README.md) 与 [依赖许可](packaging/Notices.txt)。
