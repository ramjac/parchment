#!/usr/bin/env bash
# Runs the review-pull-request skill on each open, published (non-draft) PR,
# one at a time, oldest first; the skill merges, closes, or comments on each.
# A stacked PR is retargeted to the default branch once the PR below it has
# merged, and skipped while that PR is still open.
# Usage: ./pr-merge-runner.sh   (start on a branch with no uncommitted changes)
set -euo pipefail

MODEL="${MODEL:-halo-lemo/Muse-Glimmer-1.5-30B-GGUF-Q8_0}"
SMALL_MODEL="${SMALL_MODEL:-halo-flm/qwen4:35b-a3b}"
TIMEOUT="${TIMEOUT:-60m}"
LOGS="${LOGS:-$HOME/.cache/pr-merge-runner/$(basename "$PWD")}"   # outside the repo
PROMPT="Use the review-pull-request skill on the PR on the branch currently checked out."
mkdir -p "$LOGS"

start_branch="$(git branch --show-current)"
default="$(gh repo view --json defaultBranchRef -q .defaultBranchRef.name)"
# Published PRs from branches in this repo (not forks), oldest first.
prs="$(gh pr list --state open --limit 200 --json number,isDraft,isCrossRepository \
  --jq 'map(select((.isDraft or .isCrossRepository) | not)) | sort_by(.number)[].number')"

for pr in $prs; do
  # Read the PR fresh: an earlier PR in this run may have merged under it.
  info="$(gh pr view "$pr" --json state,baseRefName --jq '"\(.state) \(.baseRefName)"')"
  read -r state base <<<"$info"
  [[ "$state" == OPEN ]] || { echo "#$pr is $state; skipping."; continue; }
  if [[ "$base" != "$default" ]]; then
    merged="$(gh pr list --head "$base" --state merged --json number --jq length)"
    if (( merged == 0 )); then echo "#$pr is stacked on $base, which hasn't merged; skipping."; continue; fi
    gh pr edit "$pr" --base "$default" >>"$LOGS/pr-$pr.log" 2>&1
    echo "#$pr: $base has merged; retargeted to $default."
  fi

  gh pr checkout "$pr" >>"$LOGS/pr-$pr.log" 2>&1 || { echo "Could not check out #$pr; stopping."; exit 1; }
  echo "==> #$pr ($(git branch --show-current))"
  timeout "$TIMEOUT" crush run -y -q -m "$MODEL" --small-model "$SMALL_MODEL" "$PROMPT" >>"$LOGS/pr-$pr.log" 2>&1 \
    || { echo "Agent failed or timed out on #$pr; stopping. Log: $LOGS/pr-$pr.log"; exit 1; }
  [[ -z "$(git status --porcelain)" ]] \
    || { echo "#$pr left uncommitted changes on $(git branch --show-current); stopping before the next checkout."; exit 1; }
  echo "  #$pr is now $(gh pr view "$pr" --json state -q .state)"
done

git checkout -q "$start_branch"
echo "Done. Logs: $LOGS"
