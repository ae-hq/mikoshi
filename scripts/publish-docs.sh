#!/usr/bin/env bash
# Publishes one version of the docs to the gh-pages branch and leaves the other
# version untouched: "stable" lives at the root and "next" in the next folder.
#
# Usage: scripts/publish-docs.sh <dist folder> <stable|next> <commit>
set -euo pipefail

dist=$(cd "$1" && pwd)
channel=$2
commit=$3
branch=gh-pages

case "$channel" in
  stable | next) ;;
  *)
    echo "Unknown channel: $channel" >&2
    exit 2
    ;;
esac

worktree=$(mktemp -d)
trap 'git worktree remove --force "$worktree"' EXIT
git worktree add --quiet --detach "$worktree"

# The other version may be published at the same time, so start again from the
# latest state when the push is rejected.
for _ in 1 2 3 4 5; do
  # Fetch from the worktree: each one has its own FETCH_HEAD.
  if git -C "$worktree" fetch --quiet origin "$branch"; then
    git -C "$worktree" checkout --quiet --force --detach FETCH_HEAD
  else
    git -C "$worktree" checkout --quiet --orphan "$branch-new"
    git -C "$worktree" rm -r --quiet --force .
  fi

  if [ "$channel" = stable ]; then
    find "$worktree" -mindepth 1 -maxdepth 1 ! -name .git ! -name next -exec rm -r {} +
    cp -R "$dist/." "$worktree/"
  else
    rm -rf "$worktree/next"
    cp -R "$dist" "$worktree/next"
  fi
  touch "$worktree/.nojekyll"

  git -C "$worktree" add --all
  if git -C "$worktree" diff --cached --quiet; then
    echo "The $channel docs are already published"
    exit 0
  fi
  git -C "$worktree" commit --quiet --message "docs: publish $channel from $commit"
  if git -C "$worktree" push --quiet origin "HEAD:refs/heads/$branch"; then
    echo "Published the $channel docs from $commit"
    exit 0
  fi
  sleep 3
done

echo "Could not push to $branch" >&2
exit 1
