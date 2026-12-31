#!/bin/sh
set -eu

name='Terminal'
identifier=com.adrianliechti.terminal
mode=${2:-development}

# Self-signed certificates are omitted by find-identity -v.
identities=$(/usr/bin/security find-identity -p codesigning)
# Setup writes this file for the first release. It belongs into Git.
pins="$(dirname "$0")/macos-release-identity"
pin=$(cat "$pins" 2>/dev/null || true)
has_identity() {
  [ -n "$1" ] || return 1
  printf '%s\n' "$identities" | awk -v hash="$1" 'toupper($2) == toupper(hash) { found=1 } END { exit !found }'
}

case "$mode" in
  release)
    # Publishing always requires the certificate pinned by the cask.
    if [ -z "$pin" ]; then
      echo "There is no release identity. Run 'task setup:signing' and commit $pins." >&2
      exit 1
    fi
    identity=$pin
    ;;
  development|snapshot)
    identity=${TERMINAL_MACOS_IDENTITY:-}
    if [ "${1:-}" = --setup ] || [ -z "$identity" ]; then
      # Prefer the pin when a local key and the release key have the same name.
      if has_identity "$pin"; then
        identity=$pin
      else
        identity=$(printf '%s\n' "$identities" | awk -F'"' -v name="$name" '
          $2 == name { split($1, fields, " "); print fields[2] }
        ' | sort -u)
      fi
    fi
    # find-certificate -c also matches longer names, including old development keys.
    if [ -z "$identity" ] && /usr/bin/security find-certificate -a -c "$name" -Z 2>/dev/null |
        grep -Fq "\"labl\"<blob>=\"$name\""; then
      echo "Cannot access the private key for $name. Check Keychain Access." >&2
      exit 1
    fi
    ;;
  *) echo "Expected development, snapshot or release." >&2; exit 1 ;;
esac

# Only the explicit setup task can create a key. A build must never rotate it.
if [ "${1:-}" = --setup ]; then
  if [ -n "$identity" ]; then
    echo "Keeping the existing $name certificate."
    exit 0
  fi

  umask 077
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  password=$(/usr/bin/openssl rand -hex 32)
  /usr/bin/openssl req -x509 -newkey rsa:3072 -sha256 -days 3650 -passout "pass:$password" \
    -subj "/CN=$name" -keyout "$work/key.pem" -out "$work/cert.pem" \
    -addext 'basicConstraints=critical,CA:FALSE' \
    -addext 'keyUsage=critical,digitalSignature' -addext 'extendedKeyUsage=critical,codeSigning'
  /usr/bin/openssl pkcs12 -export -name "$name" -passin "pass:$password" -passout "pass:$password" \
    -inkey "$work/key.pem" -in "$work/cert.pem" -out "$work/identity.p12"
  /usr/bin/security import "$work/identity.p12" -P "$password" -x -T /usr/bin/codesign
  if [ -z "$pin" ]; then
    /usr/bin/openssl x509 -in "$work/cert.pem" -noout -fingerprint -sha1 | sed 's/.*=//; s/://g' >"$pins"
    echo "Commit $pins: releases are signed with this certificate from now on."
  fi
  exit 0
fi

target=${1:?missing macOS app}
case "${target##*/}" in
  "$name.app")
    /usr/bin/codesign --verify --strict -R="identifier \"$identifier\"" "$target"
    ;;
  *) echo "Unexpected signing target $target" >&2; exit 1 ;;
esac
requirement="identifier \"$identifier\""

if [ -z "$identity" ] && [ "$mode" != release ]; then
  echo "Using ad hoc signing. Run 'task setup:signing' once for stable local signing." >&2
  identity=-
else
  case "$identity" in
    *[!0-9a-fA-F]*|'') echo "Expected a single macOS signing certificate fingerprint." >&2; exit 1 ;;
  esac
  if [ "${#identity}" != 40 ]; then
    echo "Expected a 40-character macOS signing certificate fingerprint." >&2
    exit 1
  fi
  if ! has_identity "$identity"; then
    echo "Missing $name signing identity $identity. Import the certificate and its private key into Keychain." >&2
    exit 1
  fi
  requirement="$requirement and certificate leaf = H\"$identity\""
fi

# Only local builds can link to the system icon. Homebrew's extraction sandbox
# rejects that link, so packaged apps keep the catalog built from appicon.png.
system=/System/Applications/Utilities/Terminal.app/Contents
if [ "$mode" = development ] && [ -r "$system/Resources/Assets.car" ] &&
    icon=$(/usr/bin/plutil -extract CFBundleIconName raw "$system/Info.plist" 2>/dev/null); then
  /bin/ln -sf "$system/Resources/Assets.car" "$target/Contents/Resources/Assets.car"
  /usr/bin/plutil -replace CFBundleIconName -string "$icon" "$target/Contents/Info.plist"
fi

/usr/bin/codesign --force --sign "$identity" --identifier "$identifier" "$target"
/usr/bin/codesign --verify --strict -R="$requirement" "$target"
