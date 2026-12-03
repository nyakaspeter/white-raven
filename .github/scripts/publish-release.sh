#!/usr/bin/env bash
set -euo pipefail
component="${1:?component required}"
notes=(--generate-notes)
if [[ -n "${PREVIOUS_TAG:-}" ]]; then notes+=(--notes-start-tag "$PREVIOUS_TAG"); fi
if gh release view "$RELEASE_TAG" --repo "$GITHUB_REPOSITORY" >/dev/null 2>&1; then
  if [[ "$component" == widget ]]; then
    gh release upload "$RELEASE_TAG" release-assets/* --repo "$GITHUB_REPOSITORY" --clobber
  fi
  exit 0
fi
if [[ "$component" == widget ]]; then
  gh release create "$RELEASE_TAG" release-assets/* --repo "$GITHUB_REPOSITORY" \
    --target "$GITHUB_SHA" --title "Widget $RELEASE_TAG" --latest "${notes[@]}"
else
  # Keep the new companion release hidden until a platform upload succeeds.
  gh release create "$RELEASE_TAG" --repo "$GITHUB_REPOSITORY" --target "$GITHUB_SHA" \
    --title "Companion ${RELEASE_TAG#companion-}" --draft --latest=false "${notes[@]}"
fi
