#!/usr/bin/env bash
set -euo pipefail
# Run only after the replacement companion packages have been verified.
repository="nyakaspeter/white-raven"
tag="${1:?Usage: cleanup-legacy-companion-assets.sh companion-vX.Y.Z}"
if [[ ! "$tag" =~ ^companion-v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then exit 1; fi
release="$(gh release view "$tag" --repo "$repository" --json isDraft,assets)"
if [[ "$(jq -r '.isDraft' <<<"$release")" != false ]]; then
  echo "Replacement companion release is still a draft." >&2; exit 1
fi
# Retire old assets only when every previously shipped platform has a replacement.
legacy="$(gh api --paginate "repos/$repository/releases?per_page=100" --jq '.[] | select(.tag_name | test("^v[0-9]+\\.[0-9]+\\.[0-9]+$")) | .assets[] | select(.name | startswith("whiteraven-companion-")) | [.id, .name] | @tsv')"
for suffix in windows-x64.exe linux-x64.AppImage macos-universal.zip android.apk; do
  if grep -Fq -- "-$suffix" <<<"$legacy" && ! jq -e --arg suffix "-$suffix" '.assets | any(.name | endswith($suffix))' <<<"$release" >/dev/null; then
    echo "Replacement release is missing $suffix; no old assets were removed." >&2; exit 1
  fi
done
while IFS=$'\t' read -r id name; do
  [[ -n "$id" ]] || continue
  echo "Removing old companion download: $name"
  gh api --method DELETE "repos/$repository/releases/assets/$id"
done <<<"$legacy"
