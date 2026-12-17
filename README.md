# Tacode

一个用 Go 和 [MyGo](https://github.com/egoist/mygo) 写的 macOS 纯文本编辑器。每个文稿一个窗口。编辑区用 MyGo 的原生编辑器，Markdown 预览按需创建。关闭最后一个文稿后应用退出。

## 使用

打开 `dist/Tacode.app`，可以直接输入，也可以把文件拖入窗口。

| 操作 | 入口 |
| --- | --- |
| 新建、打开、保存、另存为 | ⌘N、⌘O、⌘S、⇧⌘S |
| 查找 | ⌘F |
| 整篇复制 | 右上角的双页按钮，预览时也复制原文 |
| 预览 Markdown 或返回编辑 | 眼睛按钮或 ⇧⌘P |
| 打开网址 | 在正文中按住 ⌘ 点击高亮的 HTTP 或 HTTPS 链接 |
| 选择字体与字号 | Tacode → 设置… 或 ⌘,；显示菜单支持 ⌘= / ⌘- / ⌘0 |
| 跟随系统、浅色或深色 | 显示菜单 |
| 关闭文稿、退出 | ⌘W、⌘Q，未保存的修改会触发提醒 |

支持 UTF-8 纯文本，包括 TXT、Markdown、日志和无扩展名的文本文件。保留 UTF-8 BOM 和原有换行符。二进制数据和无效编码会被拒绝。Markdown 预览只读取文稿所在目录及子目录中的本地图片，不会自动请求网络图片。

应用包声明了 TXT 与 Markdown 文稿图标。Finder 实际显示的图标取决于默认打开方式和缩略图设置。若要使用 Tacode 作为默认编辑器，在 Finder 中选中文件，按 ⌘I，在“打开方式”中选 Tacode，再点“全部更改”。两种格式可分别设置。应用不会更改 Dock 中的固定项目和系统的最近使用设置。

## 语法高亮

按文件名自动识别 MyGo 内置语言，另存为或重载后自动更新。未命名文稿、TXT、日志、未识别的文件以及正文超过 2 MiB 的文稿只高亮网址。所有模式都支持 ⌘ 点击 HTTP/HTTPS 链接。高亮仅影响显示，不启动语言服务器。

## 字体

默认的 Tacode Mono 采用 [Sarasa Mono SC 1.0.44](https://github.com/be5invis/Sarasa-Gothic/releases/tag/v1.0.44) 的拉丁字母、数字、标点等字形，汉字交给 macOS 的冬青黑体简体中文。默认 14 点字号下，英文字母宽 7 点，汉字宽 14 点。制表位间隔为 4 个英文字符。组合字符、特殊符号和 emoji 的实际宽度取决于字体。

设置中可以搜索本机字体。样例下的提示基于实际测得的字符宽度，选中后会同时更新所有窗口和 Markdown 预览，不会将字体写入文稿。新增系统字体后重启 Tacode 即可选择。已选字体被卸载时自动回退到默认字体。

## 本地构建与测试

在 macOS 上使用 Go 1.27.3 和系统自带的 sips、iconutil、codesign。构建脚本生成当前架构的应用，采用本机临时签名，未做 Apple 公证。

```sh
./scripts/build.sh
open dist/Tacode.app
```

```sh
source scripts/go-env.sh
"$GO" test -trimpath ./...
"$GO" vet -trimpath ./...
```

构建已包含所需字体。若需要重新生成字体子集，可从上面的版本下载 `SarasaMonoSC-TTF-Unhinted-1.0.44.7z`，将 Regular、Bold 两个 TTF 解压到同一目录，在安装 FontTools 的环境运行 `python3 scripts/font-subset.py 字体目录`。修改后的字体改名为 Tacode Mono，遵循 [SIL OFL 1.1](assets/fonts/OFL.txt)。[图标说明](assets/README.md) 和 [依赖许可](packaging/Notices.txt) 随源码提供。
