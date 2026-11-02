#!/usr/bin/env bash
# Builds the signed APT index for one release and attaches it to the GitHub
# Release. The index is cumulative: it starts from the index of the previous
# release and adds this release's .deb files. apt.<domain>/<product>/ redirects
# to these assets (services/packages in eos/eos):
#   dists/trixie/InRelease, Release, Release.gpg       -> apt-InRelease, apt-Release, apt-Release.gpg
#   dists/trixie/main/binary-<arch>/Packages[.gz|.xz]  -> apt-main-binary-<arch>-Packages[.gz|.xz]
#   pool/main/<x>/<name>/<name>_<version>_<arch>.deb   -> the .deb in release v<version>
#
# Usage: apt-index.sh <tag> <dist-dir>
# Env:   GH_TOKEN, GITHUB_REPOSITORY, GPG_FINGERPRINT, GPG_PASSPHRASE
set -euo pipefail

tag="$1"
dist="$2"
suite=trixie
archs=(amd64 arm64)

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

# Previous index: the newest other release that has one.
# No `| head`: under pipefail, head closing the pipe early kills gh with
# SIGPIPE (exit 141). Take the first line in the shell instead.
prev="$(gh api "repos/${GITHUB_REPOSITORY}/releases" --paginate \
  --jq ".[] | select(.draft | not) | select(.tag_name != \"${tag}\") | select(any(.assets[]; .name == \"apt-main-binary-amd64-Packages\")) | .tag_name")"
prev="${prev%%$'\n'*}"
if [ -n "$prev" ]; then
  echo "previous index: ${prev}"
  gh release download "$prev" --repo "$GITHUB_REPOSITORY" --dir "$work/prev" \
    --pattern 'apt-main-binary-*-Packages'
else
  echo "no previous index, starting fresh"
  mkdir -p "$work/prev"
fi

# Place the new packages where the index says they are.
shopt -s nullglob
debs=("$dist"/*.deb)
if [ ${#debs[@]} -eq 0 ]; then
  echo "no .deb files in ${dist}" >&2
  exit 1
fi
for deb in "${debs[@]}"; do
  name="$(dpkg-deb --field "$deb" Package)"
  dir="$work/repo/pool/main/${name:0:1}/${name}"
  mkdir -p "$dir"
  cp "$deb" "$dir/"
done

for arch in "${archs[@]}"; do
  bin="$work/repo/dists/${suite}/main/binary-${arch}"
  mkdir -p "$bin"
  new="$(cd "$work/repo" && dpkg-scanpackages --multiversion --arch "$arch" pool/ 2>/dev/null)"
  {
    if [ -s "$work/prev/apt-main-binary-${arch}-Packages" ]; then
      # Stanzas end with a blank line; keep exactly one between old and new.
      # shellcheck disable=SC1003 # sed '$a\' adds a missing final newline
      sed -e '$a\' "$work/prev/apt-main-binary-${arch}-Packages" | sed -e '/./,$!d'
      echo
    fi
    printf '%s\n' "$new"
  } | cat -s > "$bin/Packages"
  gzip -9nk "$bin/Packages"
  xz -9k "$bin/Packages"
done

cd "$work/repo/dists/${suite}"
apt-ftparchive \
  -o APT::FTPArchive::Release::Origin=eoscloud \
  -o APT::FTPArchive::Release::Label=eoscloud \
  -o APT::FTPArchive::Release::Suite="$suite" \
  -o APT::FTPArchive::Release::Codename="$suite" \
  -o APT::FTPArchive::Release::Components=main \
  -o APT::FTPArchive::Release::Architectures="${archs[*]}" \
  release . > Release
gpg_args=(--batch --yes --pinentry-mode loopback --passphrase "$GPG_PASSPHRASE" --local-user "$GPG_FINGERPRINT")
gpg "${gpg_args[@]}" --clearsign --output InRelease Release
gpg "${gpg_args[@]}" --armor --detach-sign --output Release.gpg Release

out="$work/out"
mkdir -p "$out"
cp InRelease "$out/apt-InRelease"
cp Release "$out/apt-Release"
cp Release.gpg "$out/apt-Release.gpg"
for arch in "${archs[@]}"; do
  for f in Packages Packages.gz Packages.xz; do
    cp "main/binary-${arch}/${f}" "$out/apt-main-binary-${arch}-${f}"
  done
done

gh release upload "$tag" --repo "$GITHUB_REPOSITORY" --clobber "$out"/apt-*
echo "attached APT index to ${tag}:"
ls -1 "$out"
