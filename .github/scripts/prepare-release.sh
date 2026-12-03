#!/usr/bin/env bash
set -euo pipefail
component="${1:?component required}"
case "$component" in
  widget) prefix=v ;;
  companion) prefix=companion-v ;;
  *) exit 1 ;;
esac
existing_tag=""
previous_tag=""
while IFS= read -r tag; do
  if [[ "$tag" =~ ^${prefix}[0-9]+\.[0-9]+\.[0-9]+$ ]]; then existing_tag="$tag"; break; fi
done < <(git tag --points-at HEAD --sort=-version:refname)
while IFS= read -r tag; do
  if [[ "$tag" =~ ^${prefix}[0-9]+\.[0-9]+\.[0-9]+$ && "$tag" != "$existing_tag" ]]; then previous_tag="$tag"; break; fi
done < <(git tag --sort=-version:refname)
if [[ -n "$existing_tag" ]]; then
  version="${existing_tag#"$prefix"}"
else
  version="$(bash .github/scripts/next-version.sh "$component")"
fi
if [[ -z "$version" ]]; then
  echo 'release=false' >> "$GITHUB_OUTPUT"
  exit 0
fi
{
  echo release=true
  echo "version=$version"
  echo "tag=$prefix$version"
  echo "previous_tag=$previous_tag"
} >> "$GITHUB_OUTPUT"
echo "Preparing $component $version"
