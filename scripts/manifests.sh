#!/usr/bin/env bash
# Write the package-manager manifests for a published release, from that
# release's own SHA256SUMS: a Homebrew formula, a Scoop manifest, the three
# winget files, and server.json's version for the MCP Registry.
#
# Usage: manifests.sh vX.Y.Z [path/to/SHA256SUMS]
#
# Without a path the checksums are downloaded from the GitHub release, which
# is the only source that matches what users download. Output goes to
# dist/packaging/; server.json at the root is rewritten in place. Nothing is
# published: each file is copied by hand into its tap, bucket or winget-pkgs
# pull request.
#
# Formats were read from the official documentation on 2026-12-12:
#   Homebrew  docs.brew.sh/Formula-Cookbook (a raw binary unpacks as itself,
#             per unpack_strategy/uncompressed.rb, and needs chmod)
#   Scoop     github.com/ScoopInstaller/Scoop/wiki/App-Manifests
#   winget    github.com/microsoft/winget-pkgs/blob/master/doc/Authoring.md
#             (multi-file only; portable; manifest 1.28.0, which the winget-pkgs PR template asks for)
#   Registry  static.modelcontextprotocol.io/schemas/2025-12-11/server.schema.json
set -euo pipefail
cd "$(dirname "$0")/.."

tag="${1:-}"
case "$tag" in
v[0-9]*.[0-9]*.[0-9]*) ;;
*)
	echo "usage: manifests.sh vX.Y.Z [path/to/SHA256SUMS]" >&2
	exit 2
	;;
esac
version="${tag#v}"
base="https://github.com/forgeprint/forgelore/releases/download/$tag"

sums="$(mktemp)"
trap 'rm -f "$sums"' EXIT
if [ -n "${2:-}" ]; then
	cp "$2" "$sums"
else
	curl -fsSL "$base/SHA256SUMS" -o "$sums"
fi

sum() {
	local h
	h="$(awk -v f="$1" '$2 == f || $2 == "*"f { print $1 }' "$sums")"
	if [ -z "$h" ]; then
		echo "SHA256SUMS has no line for $1" >&2
		exit 1
	fi
	echo "$h"
}
darwin_arm64="$(sum forgelore_darwin_arm64)"
darwin_amd64="$(sum forgelore_darwin_amd64)"
linux_arm64="$(sum forgelore_linux_arm64)"
linux_amd64="$(sum forgelore_linux_amd64)"
windows_amd64="$(sum forgelore_windows_amd64.exe)"
windows_arm64="$(sum forgelore_windows_arm64.exe)"
upper() { echo "$1" | tr '[:lower:]' '[:upper:]'; }

out="dist/packaging"
rm -rf "$out"
mkdir -p "$out/homebrew" "$out/scoop" "$out/winget/manifests/f/Forgeprint/Forgelore/$version"

cat > "$out/homebrew/forgelore.rb" <<EOF
class Forgelore < Formula
  desc "Local-first, team-shared memory for coding agents"
  homepage "https://github.com/forgeprint/forgelore"
  license "Apache-2.0"

  on_macos do
    on_arm do
      url "$base/forgelore_darwin_arm64"
      sha256 "$darwin_arm64"
    end
    on_intel do
      url "$base/forgelore_darwin_amd64"
      sha256 "$darwin_amd64"
    end
  end

  on_linux do
    on_arm do
      url "$base/forgelore_linux_arm64"
      sha256 "$linux_arm64"
    end
    on_intel do
      url "$base/forgelore_linux_amd64"
      sha256 "$linux_amd64"
    end
  end

  def install
    os = OS.mac? ? "darwin" : "linux"
    arch = Hardware::CPU.arm? ? "arm64" : "amd64"
    chmod 0755, "forgelore_#{os}_#{arch}"
    bin.install "forgelore_#{os}_#{arch}" => "forgelore"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/forgelore --version")
  end
end
EOF

cat > "$out/scoop/forgelore.json" <<EOF
{
  "version": "$version",
  "description": "Local-first, team-shared memory for coding agents",
  "homepage": "https://github.com/forgeprint/forgelore",
  "license": "Apache-2.0",
  "architecture": {
    "64bit": {
      "url": "$base/forgelore_windows_amd64.exe#/forgelore.exe",
      "hash": "$windows_amd64"
    },
    "arm64": {
      "url": "$base/forgelore_windows_arm64.exe#/forgelore.exe",
      "hash": "$windows_arm64"
    }
  },
  "bin": "forgelore.exe",
  "checkver": "github",
  "autoupdate": {
    "architecture": {
      "64bit": { "url": "https://github.com/forgeprint/forgelore/releases/download/v\$version/forgelore_windows_amd64.exe#/forgelore.exe" },
      "arm64": { "url": "https://github.com/forgeprint/forgelore/releases/download/v\$version/forgelore_windows_arm64.exe#/forgelore.exe" }
    },
    "hash": { "url": "\$baseurl/SHA256SUMS" }
  }
}
EOF

w="$out/winget/manifests/f/Forgeprint/Forgelore/$version"
mv=1.28.0
cat > "$w/Forgeprint.Forgelore.yaml" <<EOF
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.version.$mv.schema.json
PackageIdentifier: Forgeprint.Forgelore
PackageVersion: $version
DefaultLocale: en-US
ManifestType: version
ManifestVersion: $mv
EOF
cat > "$w/Forgeprint.Forgelore.locale.en-US.yaml" <<EOF
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.defaultLocale.$mv.schema.json
PackageIdentifier: Forgeprint.Forgelore
PackageVersion: $version
PackageLocale: en-US
Publisher: Forgeprint
PackageName: Forgelore
PackageUrl: https://github.com/forgeprint/forgelore
License: Apache-2.0
LicenseUrl: https://github.com/forgeprint/forgelore/blob/main/LICENSE
ShortDescription: Local-first, team-shared memory for coding agents
ManifestType: defaultLocale
ManifestVersion: $mv
EOF
cat > "$w/Forgeprint.Forgelore.installer.yaml" <<EOF
# yaml-language-server: \$schema=https://aka.ms/winget-manifest.installer.$mv.schema.json
PackageIdentifier: Forgeprint.Forgelore
PackageVersion: $version
InstallerType: portable
Commands:
- forgelore
Installers:
- Architecture: x64
  InstallerUrl: $base/forgelore_windows_amd64.exe
  InstallerSha256: $(upper "$windows_amd64")
- Architecture: arm64
  InstallerUrl: $base/forgelore_windows_arm64.exe
  InstallerSha256: $(upper "$windows_arm64")
ManifestType: installer
ManifestVersion: $mv
EOF

# The registry checks this version against the npm package's, and the npm
# package proves ownership with "mcpName" in its package.json, which
# scripts/npm-pack.sh writes from v0.3.2 on.
sed -i.bak -E "s/\"version\": \"[0-9]+\.[0-9]+\.[0-9]+[^\"]*\"/\"version\": \"$version\"/g" server.json
rm -f server.json.bak

echo "==> wrote $out/ and server.json for $tag"
find "$out" -type f | sort
