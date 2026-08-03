#!/usr/bin/env bash
# Tag and publish shelfwatch Go module for the public module proxy / pkg.go.dev.
# Usage:
#   ./scripts/publish.sh --dry-run   # run tests only
#   ./scripts/publish.sh             # tag v$VERSION and push
#   ./scripts/publish.sh v0.2.0      # tag a specific version
set -euo pipefail
cd "$(dirname "$0")/.."

VERSION_FILE="shelfwatch/version.go"
DEFAULT_VERSION="$(grep -E 'Version\s*=' "$VERSION_FILE" | sed -E 's/.*"([^"]+)".*/\1/')"

DRY_RUN=0
TAG=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    v*)
      TAG="$1"
      shift
      ;;
    *)
      echo "error: unknown argument: $1" >&2
      exit 1
      ;;
  esac
done

if [[ -z "$TAG" ]]; then
  TAG="v${DEFAULT_VERSION}"
fi

echo "Running tests…"
go test ./...

if [[ "$DRY_RUN" -eq 1 ]]; then
  echo "dry-run: would tag and push ${TAG}"
  exit 0
fi

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "error: not a git repository; init and push to GitHub before publishing" >&2
  exit 1
fi

if git rev-parse "$TAG" >/dev/null 2>&1; then
  echo "error: tag ${TAG} already exists" >&2
  exit 1
fi

git tag -a "$TAG" -m "Release ${TAG}"
git push origin "$TAG"
echo "Published ${TAG}. pkg.go.dev will index github.com/ParallelDots/shelfwatch-go-sdk@${TAG}"
