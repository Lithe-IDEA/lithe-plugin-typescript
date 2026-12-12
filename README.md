# TypeScript & JavaScript Support — 0.1.0 development build

本地开发包，未签名、未发布。固定 npm @typescript/typescript-<platform> 7.0.2，构建时按 typescript-7.0.2.sha512 校验，随包带 tsc、标准库和 LICENSE、NOTICE。无需 Node 运行语言服务器。 不会在运行时下载资源。

## Build

Go 1.27.4, bash, zip, unzip, curl, OpenSSL, tar. Set LITHE_CORE to a clean local checkout at 7b9c5fdd20532ef0d4f6398679537efc89e58058 (contract v1, official Go SDK). Run bash build.sh. The script verifies the SDK source revision, creates a disposable Go workspace, tests and vets, and cross-builds six ZIPs under dist/. No persistent server cache is shared across worktrees. For direct tests run go work init . "$LITHE_CORE/shared/plugins/sdk/go" once in a fresh clone; then set LSP_BIN to the absolute path of the extracted server/tsc and run go test -count=1 -timeout 25s ./... .

## Feature matrix · 2026-12-12

| Capability / evidence | macOS arm64 | macOS x64, Windows & Linux x64/arm64 |
|---|---|---|
| ZIP, manifest, l10n, entries (build.sh, plugin.json) | checked | checked, not executed |
| Activation and setting plans (main_test.go) | passed | not run |
| Direct TypeScript 7.0.2 completion (integration_test.go) | passed | not run |
| npm script discovery and execution (provider_test.go, TEST_TOOL=1) | passed | not run |
| Desktop install, grammar rendering, translation, multi-language session sharing, logs, uninstallation and read-only audit | pending | pending |

Basic lexical grammars only. npm: read package.json scripts; the host executes npm run. No package manager auto-selection yet. No test tree, debugger, or LSP selector yet. Use a trusted workspace. The host starts the Go backend (backend.launch) and server (languageServer.launch) on language activation. Settings take effect on restart.

## Build provider

process.build: on-demand own process (same binary, --build). Reads bounded files within the workspace. Task commands are executed by the host, not by model discovery. Verify desktop integration before release.

## Logging

Backend: SDK litheLogging v0, launch.resolve success INFO; launch.invalidRequest / launch.unknownLanguage ERROR, cancellation not failure. Host observes server startup and lifecycle in the plugin channel. No custom log files, high-frequency handlers or fallback paths. Verify failure, shutdown, cancellation and log routing in Lithe before release.
