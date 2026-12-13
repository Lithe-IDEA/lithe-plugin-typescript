# TypeScript & JavaScript Support for Lithe

简体中文 · [English](README.en.md) · [插件版本](https://github.com/Lithe-IDEA/lithe-plugin-typescript/releases) · [功能矩阵](docs/feature-matrix.md) · [0.0.2 发行说明](docs/releases/v0.0.2.md)

在 Lithe Desktop 中编辑 JS、JSX、TS 和 TSX。从 package.json 发现运行脚本及测试，检查声明依赖并启动开发任务。TypeScript Native 7.1.1 RC 和语言服务器随插件提供。

## 安装与版本

本仓库发布未签名的 0.0.2 预览版，适用于支持插件契约 v0 和清单所列能力的近期 Lithe Desktop。下载与系统和处理器架构对应的 ZIP，在 Lithe 插件设置选择“从磁盘安装”，并检查安装审查显示的插件标识、程序和权限。若安装过本地 0.1.0 开发构建，请先卸载。

构建系统任务、测试及启动工程程序可能执行项目代码或访问网络。仅对可信项目授权。

Plugin ID: `io.github.lithe-idea.typescript-support`. Minimum desktop API: 0.

## TypeScript 和 JavaScript

插件内含 TypeScript Native 7.1.1 RC 和 TypeScript 标准库。JS、JSX、TS 和 TSX 提供基础语法行为；插件还内置 Microsoft js-debug 1.151.0，未包含格式化器。

构建窗口按 package.json 的 Scripts 生成任务；dev、start、serve、preview 及冒号变体另生成自动运行配置。自定义运行配置表单仅支持 npm；自动发现优先使用 packageManager 声明，再查找工作区锁文件，最后回退到 npm。冲突锁文件要求 package.json 声明 packageManager。项目依赖请自行安装。使用 pnpm、Yarn 或 Bun 时，请先安装相应工具。

依赖视图显示 package.json 声明的直接依赖范围。test 和 test:* 脚本显示在测试视图。使用本地 Jest 30.5.x 或 Vitest 5.x，且测试脚本为不带额外参数的 jest、vitest 或 vitest run 时，可按单个用例运行；自定义包装命令保留脚本级执行。

New Project 提供离线 JavaScript 和 TypeScript 命令行模板。TypeScript 模板要求 Node 22.18 或更高版本。单线程设置限制编译服务并行度，变更后重启语言服务。调试 JS 和可直接由 Node 执行的 TS 文件时，宿主通过本机回环地址连接调试器。子会话必须连接同一调试进程。

### 0.1.0 开发版的工具安装

缺少 node 或 npm 时，打开插件管理并确认安装 Node.js 24.24.0。宿主校验官方归档的 SHA-256，安装到本插件的托管目录。已有系统命令优先。支持 macOS、Linux 和 Windows 的 x64、arm64。需要支持 `commandInstallers[].buildProvider` 和调试子会话端口复用的新版桌面端。旧版 Core 可能拒绝清单。

`build.sh` 从微软官方 GitHub Release 获取 js-debug，校验固定 SHA-256 并随包分发许可证。`.cache/js-debug-dap-v1.151.0.tar.gz` 是本检出的构建缓存，可跨工作树复制，复用前重新校验。运行插件无需另行下载调试器。

**已知问题：** TypeScript Native 7.1.1 RC 的 50 次快速初始化、补全与关闭测试中，48 次正常退出，2 次以 context canceled 非零退出。7.0.2 对照运行出现 14 次 watcher nil-map panic；切换 RC 后未复现，但关闭竞态仍待解决。

## 后端目录

`backend/cmd/backend` 选择协议模式并注册服务；`backend/internal/language` 管理语言服务，`backend/internal/node` 解析 npm 工程模型和测试，`backend/internal/provider` 接入 SDK，`backend/internal/process` 管理子进程，`backend/internal/workspace` 限制工作区文件访问。Go 模块和 Go 测试独立位于 `backend/`；Host Core 测试脚本位于 `backend/tests/`。

## 日志与安全

操作结果经官方 Go SDK 的 litheLogging v0 上报。运行、构建和测试会启动外部程序；不要在不可信工程上执行。

## 构建、测试和复现

Go 1.27.4 · Git · Bash · zip/unzip · curl · OpenSSL · tar · jq · od · tr

从仓库根目录运行。将固定 Core checkout 到相邻目录：

```bash
git clone https://github.com/Lithe-IDEA/Lithe-core-rust.git ../Lithe-core-rust
git -C ../Lithe-core-rust checkout --detach "$(cat core-revision)"
export LITHE_CORE="$(cd ../Lithe-core-rust && pwd)"
go test -race -count=1 -timeout 120s ./backend/...
go vet ./backend/...
bash build.sh
```

构建脚本临时创建 Go workspace。单独运行 Go 命令前，可运行 `go work init ./backend "$LITHE_CORE/shared/plugins/sdk/go"`。

Host Core 集成测试需要已编译的后端可执行文件和 Core 共享库。以下命令会先构建后端，再运行流程测试（动态库后缀以 macOS 为例）：

```bash
(cd backend && go build -o ../dist/backend ./cmd/backend)
python3 -B backend/tests/core_flow.py "$PWD/dist/backend" /absolute/path/to/liblithe_core.dylib
```

可选：在忽略目录 `dist/runner-fixture` 安装 Jest 30.5.x 和 Vitest 5.x 后，运行 `TEST_FRAMEWORKS=1 go test -race -run TestFrameworks ./backend/internal/node`。设置 `LSP_BIN` 可启用真实语言服务补全测试。
