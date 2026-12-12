# TypeScript & JavaScript Support — 0.1.0 development build

本地开发包，未签名、未发布。固定 npm @typescript/typescript-<platform> 7.1.1-rc，构建时按 typescript-7.1.1-rc.sha512 校验，随包带 tsc、标准库和 LICENSE、NOTICE。无需 Node 运行语言服务器。 不会在运行时下载资源。

## Build

Go 1.27.4, bash, zip, unzip, curl, OpenSSL, tar. Set LITHE_CORE to a clean local checkout at 7b9c5fdd20532ef0d4f6398679537efc89e58058 (contract v1, official Go SDK). Run bash build.sh. The script verifies the SDK source revision, creates a disposable Go workspace, tests and vets, and cross-builds six ZIPs under dist/. No persistent server cache is shared across worktrees. For direct tests run go work init . "$LITHE_CORE/shared/plugins/sdk/go" once in a fresh clone; then set LSP_BIN to the absolute path of the extracted server/tsc and run go test -count=1 -timeout 25s ./... .

## Feature matrix · 2026-12-12

| Capability / evidence | macOS arm64 | macOS x64, Windows & Linux x64/arm64 |
|---|---|---|
| ZIP, manifest, l10n, entries (build.sh, plugin.json) | checked | checked, not executed |
| Activation and setting plans (main_test.go) | passed | not run |
| Direct TypeScript 7.1.1-rc completion + shutdown (integration_test.go) | 48/50 clean exits; 2 context canceled | not run |
| npm script discovery and execution (provider_test.go, TEST_TOOL=1) | passed | not run |
| Desktop install, grammar rendering, translation, multi-language session sharing, logs, uninstallation and read-only audit | pending | pending |
| Automatic and saved manual launch, blocked untrusted run (tests/core_flow.py) | passed via Core | not run |
| JS and TS template startup; npm script tests (features_test.go, tests/core_flow.py) | passed | not run |
| Package manager selection and dependency groups (features_test.go) | passed | not run |
| Jest 30.5.2 and Vitest 5.1.2 case selection (runner_test.go) | passed | not run |

Development only: [upstream watcher race](https://github.com/microsoft/typescript-go/pull/4845). Same 50-session test on macOS arm64: 7.0.2 had 14 nil-map panics. RC had none, but two nonzero exits. Do not release until shutdown is verified.

## Project workflows

Use Node >=22.18 for the TypeScript starter. Run targets: dev, start, serve and preview (including colon variants). Automatic and task runs select npm, pnpm, Yarn or Bun via packageManager or project/ancestor locks. Ambiguous locks need explicit selection. The manual form is npm-specific. Dependencies are declared ranges, not a resolved lock graph. Script tests are always available when declared. Plain jest (30.5.x) and vitest / vitest run (5.x) scripts with local installations support per-case discovery. No runtime installation. A compatible external stdio JavaScript DAP must be configured; JS debugging is unverified.

Optional framework fixtures in a clean clone: install with npm install --prefix dist/runner-fixture --ignore-scripts --no-audit --no-fund vitest@5.1.2 jest@30.5.2, then TEST_FRAMEWORKS=1 go test -run TestFrameworks -timeout 70s .

## Host integration

On macOS, run python3 -B tests/core_flow.py /absolute/path/to/backend /absolute/path/to/liblithe_core.dylib from the repo or extracted package (use the script's absolute path there). Tested against desktop Core 0dfed6aecc45c9da6ae054c334afe5d33dee3496. The test copies starters to temporary workspaces and emulates desktop target selection; it exercises real SDK stdio and Core planning/decoding, not GUI installation or clicks. Use TEST_TOOL=1 and LSP_BIN together with go test -race -count=1 -timeout 155s ./... for local tools.

## Permissions and logging

project.generate provides offline starters, process.build runs user-requested project tools in trusted workspaces, debug.launch starts the configured adapter. Project tools may execute project code and use the network. Model discovery itself reads project data. The separate --build backend uses SDK litheLogging v0 for request outcomes (INFO success, ERROR failures, cancellation excluded); no private logs. Host observes language server and adapter lifecycles. Desktop log routing, cancellation cleanup, translated UI and install review still need verification.
