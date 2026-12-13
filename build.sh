#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
core=${LITHE_CORE:-../Lithe-core-rust}
pin=$(<core-revision)
# The bundled TypeScript native preview; typescript-<version>.sha512 pins each package.
ts_version=7.1.1-rc
ts_sums=typescript-$ts_version.sha512
go_version=1.27.4
version=$(sed -n 's/^go \([0-9.]*\)$/\1/p' backend/go.mod)
plugin_version=$(sed -n 's/^  "version": "\([^"]*\)".*/\1/p' plugin.json)
[[ $version == "$go_version" ]] || { echo "Expected Go $go_version in backend/go.mod" >&2; exit 1; }
[[ $plugin_version =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] || { echo "Expected MAJOR.MINOR.PATCH in plugin.json" >&2; exit 1; }
[[ $(git -C "$core" rev-parse HEAD) == "$pin" ]] || { echo "Expected Core $pin" >&2; exit 1; }
[[ -z $(git -C "$core" status --porcelain -- shared/plugins/sdk/go) ]] || { echo "Core Go SDK has local changes" >&2; exit 1; }
command -v go >/dev/null
command -v zip >/dev/null
command -v unzip >/dev/null
for tool in curl openssl tar; do command -v "$tool" >/dev/null; done
mkdir -p dist .cache/typescript
scratch=$(mktemp -d "$PWD/dist/build.XXXXXXXX")
trap 'rm -rf "$scratch"' EXIT
export GOWORK="$scratch/go.work"
go work init ./backend "$core/shared/plugins/sdk/go"
# Keep native checks for local builds; CI runs them independently of packaging.
if [[ -z ${GOOS:-} && -z ${GOARCH:-} ]]; then
  (cd backend && go test -race -count=1 -timeout 120s ./...)
  (cd backend && go vet ./...)
fi
id=io.github.lithe-idea.typescript-support
oses=(darwin linux windows)
cpus=(arm64 x64)
if [[ -n "${GOOS:-}" ]]; then oses=("${GOOS}"); fi
if [[ -n "${GOARCH:-}" ]]; then
 case "$GOARCH" in amd64) cpus=(x64) ;; arm64) cpus=(arm64) ;; *) echo "Unsupported GOARCH: $GOARCH" >&2; exit 1 ;; esac
fi
for os in "${oses[@]}"; do
 for cpu in "${cpus[@]}"; do
  tag="$os-$cpu"; suffix=''; arch=$cpu
  if [[ $cpu == x64 ]]; then arch=amd64; fi
  if [[ $os == windows ]]; then suffix=.exe; fi
  stage="$scratch/$tag"; root="$stage/$id"
  mkdir -p "$root/bin"
  cp -R grammars templates l10n icons "$root/"
  cp LICENSE THIRD-PARTY-NOTICES.md "$root/"
  sed "s|bin/backend|bin/backend$suffix|" plugin.json > "$root/plugin.json"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -buildvcs=false -trimpath -ldflags "-X main.version=$plugin_version" -o "$root/bin/backend$suffix" ./backend/cmd/backend
  pkg=${tag/windows/win32}
  sha=$(awk -v k="$pkg" '$1==k {print $2}' "$ts_sums")
  [[ -n $sha ]] || { echo "Missing checksum: $tag" >&2; exit 1; }
  # Reuse a download only while it still matches the pinned checksum.
  tgz=".cache/typescript/typescript-$pkg-$ts_version.tgz"
  if [[ ! -f $tgz || $(openssl dgst -sha512 -binary "$tgz" | openssl base64 -A) != "$sha" ]]; then
    curl --retry 2 --max-time 90 -fsS "https://registry.npmjs.org/@typescript/typescript-$pkg/-/typescript-$pkg-$ts_version.tgz" -o "$scratch/server.tgz"
    [[ $(openssl dgst -sha512 -binary "$scratch/server.tgz" | openssl base64 -A) == "$sha" ]] || { echo "Integrity failure: $tag" >&2; exit 1; }
    mv "$scratch/server.tgz" "$tgz"
  fi
  tar -xzf "$tgz" -C "$stage" package/lib package/LICENSE package/NOTICE.txt
  mv "$stage/package/lib" "$root/server"
  mv "$stage/package/LICENSE" "$stage/package/NOTICE.txt" "$root/server/"
  chmod +x "$root/server/tsc$suffix"
  out="$id-$plugin_version-$tag.zip"
  (cd "$stage" && COPYFILE_DISABLE=1 zip -q -X -r "$out" "$id" && unzip -tq "$out")
  unzip -Z1 "$stage/$out" > "$scratch/archive-files"
  grep -q "^$id/bin/backend$suffix$" "$scratch/archive-files"
  grep -Fxq "$id/server/tsc$suffix" "$scratch/archive-files"
  mv "$stage/$out" dist/
 done
done
