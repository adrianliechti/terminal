#!/usr/bin/env bash
# GoReleaser calls this once per desktop ZIP. Its built-in publishers expect
# CLI binaries, while Terminal needs an .app cask and a Start Menu shortcut.
set -euo pipefail

version=${1:?missing version}
tag=${2:?missing tag}
archive=${3:?missing archive}
homepage=https://github.com/adrianliechti/terminal
url="$homepage/releases/download/$tag/${archive##*/}"
sha=$(shasum -a 256 "$archive" | awk '{print $1}')
if ! grep -Fqx "$sha  ${archive##*/}" "$(dirname "$archive")/terminal-app_checksums.txt"; then
  echo "$archive does not match the GoReleaser checksum" >&2
  exit 1
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

case "${archive##*/}" in
  "terminal-app_${version}_macOS_arm64.zip")
    repo=homebrew-tap
    path=Casks/terminal-app.rb
    bundle_id=com.adrianliechti.terminal
    pin=$(cat "$(dirname "$0")/macos-release-identity")
    [[ "$pin" =~ ^[0-9a-fA-F]{40}$ ]] || exit 1
    identifier="identifier \"$bundle_id\""
    requirement="$identifier and certificate leaf = H\"$pin\""
    /usr/bin/ditto -x -k "$archive" "$work"
    if [[ $version == *-SNAPSHOT-* ]]; then
      /usr/bin/codesign --verify --strict -R="$identifier" "$work/Terminal.app"
    else
      /usr/bin/codesign --verify --strict -R="$requirement" "$work/Terminal.app"
    fi
    cat <<EOF
cask "terminal-app" do
  version "$version"
  sha256 "$sha"

  url "$url"
  name "Terminal"
  desc "Terminal with tabs, panes and profiles"
  homepage "$homepage"

  depends_on arch: :arm64
  depends_on macos: :tahoe

  app "Terminal.app"

  # Check the installed app before clearing its quarantine flag.
  postflight_steps do
    run "/usr/bin/codesign",
        args: ["--verify", "--strict", '-R=$requirement', "{{appdir}}/Terminal.app"]
    run "/usr/bin/xattr", args: ["-dr", "com.apple.quarantine", "{{appdir}}/Terminal.app"]
  end

  uninstall quit: "$bundle_id"
end
EOF
    ;;
  "terminal-app_${version}_Windows_x86_64.zip")
    repo=scoop-bucket
    path=terminal-app.json
    cat <<EOF
{
  "version": "$version",
  "description": "Terminal with tabs, panes and profiles",
  "homepage": "$homepage",
  "license": "MIT",
  "architecture": {
    "64bit": {
      "url": "$url",
      "hash": "$sha"
    }
  },
  "shortcuts": [["Terminal.exe", "Terminal"]]
}
EOF
    ;;
  *)
    echo "Unexpected Terminal app archive: $archive" >&2
    exit 1
    ;;
esac > "$work/manifest"

if [[ ${DRY_RUN:-0} == 1 || $version == *-SNAPSHOT-* ]]; then
  cat "$work/manifest"
  exit 0
fi

: "${GITHUB_TOKEN:?GITHUB_TOKEN is required to publish $path}"
# Keep the token out of the remote URL and the checkout's Git configuration.
auth=(-c credential.helper= -c 'credential.helper=!f() { echo username=x-access-token; echo "password=$GITHUB_TOKEN"; }; f')
git "${auth[@]}" clone --quiet --depth 1 "https://github.com/adrianliechti/$repo.git" "$work/repo"
cd "$work/repo"
mkdir -p "$(dirname "$path")"
cp "$work/manifest" "$path"
git add "$path"
if ! git diff --cached --quiet; then
  git -c user.name="Adrian Liechti" -c user.email=adrian@localhost commit -m "terminal-app $version"
  git "${auth[@]}" push origin HEAD
fi
