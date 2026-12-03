#!/usr/bin/env bash
set -euo pipefail

component="${1:-widget}"
case "$component" in
  widget)
    prefix=v
    inputs=(widget build server go.mod go.sum .github/workflows/widget-release.yml .github/scripts/next-version.sh .github/scripts/prepare-release.sh .github/scripts/publish-release.sh)
    ;;
  companion)
    prefix=companion-v
    inputs=(companion server build/version go.mod go.sum .github/workflows/companion-release.yml .github/workflows/upload-release-assets.yml .github/scripts/next-version.sh .github/scripts/prepare-release.sh .github/scripts/publish-release.sh .github/scripts/set-companion-version.sh)
    ;;
  *) echo "Usage: $0 [widget|companion]" >&2; exit 1 ;;
esac
inputs+=(':(exclude)**/*.md' ':(exclude)**/docs/**')
latest_tag=""
while IFS= read -r tag; do
  if [[ "$tag" =~ ^${prefix}[0-9]+\.[0-9]+\.[0-9]+$ ]]; then latest_tag="$tag"; break; fi
done < <(git tag --list "${prefix}*" --sort=-version:refname)

# Each release line starts at 1.0.0, independent of the other line.
if [[ -z "$latest_tag" ]]; then echo 1.0.0; exit 0; fi
IFS=. read -r major minor patch <<<"${latest_tag#"$prefix"}"
if (( major < 1 )); then echo 1.0.0; exit 0; fi
# Detect net changes too: reverting all component changes does not need a release.
if git diff --quiet "$latest_tag" HEAD -- "${inputs[@]}"; then exit 0; fi

bump=""
while IFS= read -r commit; do
  message="$(git show -s --format=%B "$commit")"
  subject="${message%%$'\n'*}"
  if ! grep -Eiq '^[[:alnum:]-]+(\([^)]*\))?!?:[[:space:]]+.+' <<<"$subject"; then continue; fi
  if grep -Eiq '^[[:alnum:]-]+(\([^)]*\))?!:' <<<"$subject" || grep -Eiq '^BREAKING[ -]CHANGE:[[:space:]]' <<<"$message"; then
    bump=major; break
  elif grep -Eiq '^feat(\([^)]*\))?:' <<<"$subject"; then
    bump=minor
  elif [[ -z "$bump" ]]; then bump=patch; fi
done < <(git rev-list "$latest_tag..HEAD" -- "${inputs[@]}")
case "$bump" in
  major) major=$((major + 1)); minor=0; patch=0 ;;
  minor) minor=$((minor + 1)); patch=0 ;;
  patch) patch=$((patch + 1)) ;;
  *) exit 0 ;;
esac
printf '%s.%s.%s\n' "$major" "$minor" "$patch"
