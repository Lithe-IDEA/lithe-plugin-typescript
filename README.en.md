# TypeScript & JavaScript Support for Lithe

[简体中文](README.md) · English · [Releases](https://github.com/Lithe-IDEA/lithe-plugin-typescript/releases) · [Feature matrix](docs/feature-matrix.md) · [v0.1.0 notes](docs/releases/v0.1.0.md)

Edit JS, JSX, TS and TSX in Lithe Desktop. Discover scripts and tests from package.json, inspect declared dependencies and launch development tasks. TypeScript Native 7.1.1 RC and its language server are bundled.

## Install and compatibility

This repository publishes unsigned v0.1.0 previews for recent Lithe Desktop versions supporting plugin contract v0 and the declared capabilities. Download the ZIP for your OS and CPU, choose Install from Disk in Lithe plugin settings, and review the plugin ID, programs and permissions. Uninstall any locally built 0.1.0 package first.

Build tasks, tests and run targets can execute project code or access the network. Only grant execution permission to trusted projects.

Plugin ID: `io.github.lithe-idea.typescript-support`. Minimum desktop API: 0.

## TypeScript and JavaScript

The package includes TypeScript Native 7.1.1 RC and the TypeScript standard library. JS, JSX, TS and TSX have basic grammar support. The package bundles Microsoft js-debug 1.151.0. No formatter is included.

The build window turns package.json scripts into tasks. dev, start, serve and preview names, including colon variants, also create automatic run entries. The manual run form is npm-only. Automatic discovery prefers packageManager, then workspace lockfiles, then npm. Conflicting locks require an explicit packageManager declaration. Install project dependencies yourself. Projects using pnpm, Yarn or Bun need that manager installed separately.

The dependency view lists declared direct dependency ranges. test and test:* scripts appear in the test view. With local Jest 30.5.x or Vitest 5.x and a plain jest, vitest or vitest run script, individual tests can be run. Custom wrappers retain script-level execution.

New Project offers offline JavaScript and TypeScript CLI starters. The TypeScript starter needs Node 22.18 or later. The single-thread option limits language-service parallelism and takes effect after restart. For JS and directly executable TS files, the host connects to the debugger over loopback. Child sessions must connect to the same adapter process.

### Installing tools in the 0.1.0 development build

If node or npm is missing, confirm the Node.js 24.24.0 installation in plugin management. The host checks the official archive against its SHA-256 and installs it in managed storage for this plugin. System commands take precedence. Downloads cover x64 and arm64 on macOS, Linux and Windows. This build requires desktop support for `commandInstallers[].buildProvider` and shared child debug endpoints. Older Core revisions may reject the manifest.

`build.sh` verifies the pinned SHA-256 of the Microsoft GitHub release and packages js-debug with its license. The checkout-local `.cache/js-debug-dap-v1.151.0.tar.gz` may be copied between worktrees and is rechecked before reuse. Debugging requires no separate adapter download.

**Known issue:** Of 50 rapid initialize, completion and shutdown tests with TypeScript Native 7.1.1 RC, 48 exited normally and two ended with a nonzero context canceled error. A 7.0.2 control run had 14 watcher nil-map panics. The RC removed that panic in this run, but the shutdown race remains.

## Backend layout

`backend/cmd/backend` selects protocol mode and registers services. `backend/internal/language` manages the language server, `backend/internal/node` reads npm project models and tests, `backend/internal/provider` wires the SDK, `backend/internal/process` manages child processes, and `backend/internal/workspace` confines file access. The Go module and tests live under `backend/`; Host Core test scripts are in `backend/tests/`.

## Logs and safety

Operation results use the official Go SDK litheLogging v0. Run, build and test start external programs; do not execute untrusted projects.

## Build, test and reproduce

Go 1.27.4 · Git · Bash · zip/unzip · curl · OpenSSL · tar · jq · od · tr

Run from the repository root. Check out the pinned Core to a sibling directory:

```bash
git clone https://github.com/Lithe-IDEA/Lithe-core-rust.git ../Lithe-core-rust
git -C ../Lithe-core-rust checkout --detach "$(cat core-revision)"
export LITHE_CORE="$(cd ../Lithe-core-rust && pwd)"
go test -race -count=1 -timeout 120s ./backend/...
go vet ./backend/...
bash build.sh
```

The build script creates a temporary Go workspace. For standalone Go commands, first run `go work init ./backend "$LITHE_CORE/shared/plugins/sdk/go"`.

Host Core integration needs a built backend executable and the Core shared library. Build and run it with (the library suffix below is for macOS):

```bash
(cd backend && go build -o ../dist/backend ./cmd/backend)
python3 -B backend/tests/core_flow.py "$PWD/dist/backend" /absolute/path/to/liblithe_core.dylib
```

Optional: install Jest 30.5.x and Vitest 5.x under ignored `dist/runner-fixture`, then run `TEST_FRAMEWORKS=1 go test -race -run TestFrameworks ./backend/internal/node`. Set `LSP_BIN` to enable real language-server completion testing.
