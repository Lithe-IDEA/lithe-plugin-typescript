# Feature matrix · 2026-12-13

| Capability / evidence | macOS arm64 | macOS x64, Windows & Linux x64/arm64 |
|---|---|---|
| ZIP, manifest, localization, TypeScript payload and platform paths (`build.sh`) | built and archive-checked | cross-built and archive-checked; not run natively |
| Provider registration and initialization | Go unit tests and Host Core flow passed | cross-build only |
| TypeScript Native completion and shutdown (`backend/internal/language/completion_test.go`) | 48/50 clean exits; 2 context canceled | not run |
| npm script model, package-manager selection and dependencies (`backend/internal/node`) | Go unit tests passed | cross-build only |
| Streamed script/test output, process-tree cancellation, coded localized errors, installed dependency versions | Go unit tests passed | cross-build only; Windows `taskkill /T` path not run |
| Jest 30.5.2 and Vitest 5.1.2 case selection (`TEST_FRAMEWORKS=1`) | passed | not run |
| JavaScript and TypeScript starters, launch and script discovery (`backend/tests/core_flow.py`) | Host Core integration passed | not run |
| Node.js 24.24.0 and npm installation archives (`backend/tests/installer.py`) | SHA-256, layout and commands checked | all five other archives checked |
| Bundled js-debug 1.151.0 and npm (`backend/tests/packaged_flow.py`) | Node archive on PATH, build, discovery, test, run, SDK diagnostics, JS and TS breakpoints, evaluation, continue and package hash passed | Linux x64 runs in CI. Other native flows pending |
| Desktop installation, grammar rendering, localization UI, debugger and uninstall | pending | pending |

The Host Core flow exercises stdio, Core planning and decoded launch/test selections. It does not automate desktop UI installation or real JavaScript breakpoints. Those workflows need host-side validation.
