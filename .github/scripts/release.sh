#!/usr/bin/env bash
set -euo pipefail

base=$(git rev-parse origin/releases)
previous=$(git show "$base:values.yaml")
value() {
  awk -v key="$1:" '$1 == key { print $2 }' <<<"$previous"
}

backend_tree=$(git rev-parse "$GITHUB_SHA:backend")
frontend_tree=$(git rev-parse "$GITHUB_SHA:frontend")
backend=false
frontend=false
if [[ $backend_tree != "$(value backendTree)" ]]; then backend=true; fi
if [[ $frontend_tree != "$(value frontendTree)" || ${REBUILD_FRONTEND:-} == true ]]; then frontend=true; fi

case "$1" in
  plan)
    printf 'base=%s\nbackend=%s\nfrontend=%s\n' "$base" "$backend" "$frontend"
    exit 0 ;;
  publish)
    [[ $base == "$BASE" ]] || { echo "Release branch changed during build" >&2; exit 1; } ;;
  *) exit 2 ;;
esac

git fetch origin master
if ! git diff --quiet "$GITHUB_SHA" origin/master -- frontend/ backend/; then
  echo "Newer application changes on master, skipping stale build."
  exit 0
fi
if [[ $backend == false ]]; then BACKEND_DIGEST=$(value backendDigest); fi
if [[ $frontend == false ]]; then FRONTEND_DIGEST=$(value frontendDigest); fi
for digest in "$BACKEND_DIGEST" "$FRONTEND_DIGEST"; do
  [[ $digest =~ ^sha256:[a-f0-9]{64}$ ]] || { echo "Invalid release digest" >&2; exit 1; }
done

git config user.name 'github-actions[bot]'
git config user.email '41898282+github-actions[bot]@users.noreply.github.com'
blob=$(git hash-object -w --stdin <<YAML
backendDigest: $BACKEND_DIGEST
frontendDigest: $FRONTEND_DIGEST
backendTree: $backend_tree
frontendTree: $frontend_tree
YAML
)
tree=$(printf '100644 blob %s\tvalues.yaml\n' "$blob" | git mktree)
commit=$(git commit-tree "$tree" -p "$base" -m "chore(release): publish $GITHUB_SHA")
git push origin "$commit:refs/heads/releases"
