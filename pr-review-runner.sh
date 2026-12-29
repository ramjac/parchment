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
[[ -n "$start_branch" ]] || { echo "Detached HEAD; check out a branch first."; exit 1; }
[[ -z "$(git status --porcelain)" ]] || { echo "Working tree not clean; commit or stash changes before running."; exit 1; }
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
    # Retarget only if the current parent PR (the most recent PR from $base)
    # merged into the default branch. Any historical merged PR from a reused
    # branch, or a merge into another stacked branch, does not count.
    parent="$(gh pr list --head "$base" --state all --limit 200 --json number,state,baseRefName \
      --jq 'if length == 0 then empty else (max_by(.number) | "\(.number) \(.state) \(.baseRefName)") end' \
      2>>"$LOGS/pr-$pr.log")" || { echo "Could not look up parent PR for $base; stopping."; exit 1; }
    read -r parent_num parent_state parent_base <<<"$parent"
    if [[ -z "${parent_num:-}" || "$parent_state" != "MERGED" || "$parent_base" != "$default" ]]; then
      echo "#$pr is stacked on $base, whose current parent PR has not merged into $default; skipping."
      continue
    fi
    gh pr edit "$pr" --base "$default" >>"$LOGS/pr-$pr.log" 2>&1
    echo "#$pr: parent #$parent_num ($base) merged into $default; retargeted to $default."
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
