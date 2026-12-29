#!/usr/bin/env bash
# Runs the review-comments skill on each of your open PRs that has unresolved
# review threads, one at a time, oldest PR first.
# Usage: ./review-comments-runner.sh                    # all open PRs by @me, oldest first
#        ./review-comments-runner.sh 339 341            # only these PRs, in this order
# Start on a branch with no uncommitted changes. The agent fixes, checks,
# commits, pushes, and resolves threads on each PR's own branch; the runner
# verifies the checks pass and that HEAD was pushed before moving on.
set -euo pipefail

MODEL="${MODEL:-halo-lemo/Muse-Glimmer-1.5-30B-GGUF-Q8_0}"
SMALL_MODEL="${SMALL_MODEL:-halo-flm/qwen4:35b-a3b}"
CHECK="${CHECK:-./scripts/check.sh}"
MAX_ATTEMPTS="${MAX_ATTEMPTS:-3}"
TIMEOUT="${TIMEOUT:-60m}"
LOGS="${LOGS:-$HOME/.cache/review-comments-runner/$(basename "$PWD")}"   # outside the repo
mkdir -p "$LOGS"

command -v gh >/dev/null || { echo "gh CLI not found; needed to list PRs and read review threads."; exit 1; }
command -v crush >/dev/null || { echo "crush not found; needed to run the agent."; exit 1; }
command -v git >/dev/null || { echo "git not found."; exit 1; }
command -v timeout >/dev/null || { echo "timeout not found."; exit 1; }
gh auth status >/dev/null 2>&1 || { echo "gh is not authenticated; run 'gh auth login' first."; exit 1; }

available_models="$(crush models 2>/dev/null || true)"
for m in "$MODEL" "$SMALL_MODEL"; do
  grep -Fxq "$m" <<<"$available_models" || { echo "Model $m not found via 'crush models' (display names such as 'Muse 1.5' are not accepted by crush run -m; use the provider/model id from crushrc)."; exit 1; }
done

start_branch="$(git branch --show-current)"
[[ -n "$start_branch" ]] || { echo "Detached HEAD; check out a branch first."; exit 1; }
[[ -z "$(git status --porcelain)" ]] || { echo "Working tree not clean; commit or stash changes before running."; exit 1; }

# Paginated: a PR can have more than 100 review threads, and --paginate
# applies the --jq filter per page, so the caller sums the per-page counts.
UNRESOLVED='query($owner: String!, $name: String!, $number: Int!, $endCursor: String) {
  repository(owner: $owner, name: $name) { pullRequest(number: $number) {
    reviewThreads(first: 100, after: $endCursor) {
      pageInfo { hasNextPage endCursor }
      nodes { isResolved } } } } }'

# Sets COUNT to the number of unresolved threads on PR $1.
# Verifies the PR is open first (the thread query succeeds for closed and
# merged PRs too). Returns 0 on success, 1 if the PR is not open (skip it),
# 2 on a real API error (stop the run).
unresolved_count() {
  local pr="$1" state out
  state="$(gh pr view "$pr" --json state --jq .state 2>>"$LOGS/pr-$pr.log")" \
    || { echo "Failed to read state of #$pr; stopping. Log: $LOGS/pr-$pr.log"; return 2; }
  case "$state" in
    OPEN) ;;
    CLOSED|MERGED) echo "#$pr: no longer open (state: $state); skipping."; return 1 ;;
    *) echo "Unexpected state '$state' for #$pr; stopping."; return 2 ;;
  esac
  out="$(gh api graphql --paginate -f query="$UNRESOLVED" -F owner='{owner}' -F name='{repo}' -F number="$pr" \
    --jq '[.data.repository.pullRequest.reviewThreads.nodes[]? | select(.isResolved | not)] | length' \
    2>>"$LOGS/pr-$pr.log")" || { echo "Failed to count unresolved threads on #$pr; stopping. Log: $LOGS/pr-$pr.log"; return 2; }
  COUNT="$(awk '{ s += $1 } END { print s + 0 }' <<<"$out")"
  [[ "$COUNT" =~ ^[0-9]+$ ]] || { echo "Unexpected thread count for #$pr: '$COUNT'; stopping."; return 2; }
  return 0
}

prs=()
if (( $# )); then
  for arg in "$@"; do
    [[ "$arg" =~ ^[0-9]+$ ]] || { echo "PR numbers must be integers, got '$arg'. Usage: $0 [PR...]"; exit 1; }
    prs+=("$arg")
  done
else
  pr_list="$(gh pr list --author "@me" --state open --limit 200 --json number --jq 'sort_by(.number)[].number')" \
    || { echo "gh pr list failed; stopping."; exit 1; }
  while IFS= read -r n; do [[ -n "$n" ]] && prs+=("$n"); done <<<"$pr_list"
fi
(( ${#prs[@]} )) || { echo "No open PRs by @me with the given criteria; nothing to do."; exit 0; }

processed=0
for pr in "${prs[@]}"; do
  rc=0; unresolved_count "$pr" || rc=$?
  case "$rc" in
    0) ;;
    1) continue ;;
    *) exit 1 ;;
  esac
  if (( COUNT == 0 )); then echo "#$pr: no unresolved comments; skipping."; continue; fi

  [[ -z "$(git status --porcelain)" ]] || { echo "Working tree not clean before #$pr; stopping."; exit 1; }

  # Refuse to discard unpushed local commits on the PR's branch, then reset
  # any stale local branch to the remote head before the agent starts.
  head_info="$(gh pr view "$pr" --json headRefName,headRefOid --jq '[.headRefName, .headRefOid] | @tsv' 2>>"$LOGS/pr-$pr.log")" \
    || { echo "Could not read head branch of #$pr; stopping."; exit 1; }
  IFS=$'\t' read -r branch remote_sha <<<"$head_info"
  if git show-ref --verify --quiet "refs/heads/$branch" && [[ "$(git rev-parse "$branch")" != "$remote_sha" ]] \
     && ! git merge-base --is-ancestor "$branch" "$remote_sha"; then
    echo "Local branch $branch has commits not on #$pr's remote head; refusing to discard them. Push or stash first."
    exit 1
  fi
  gh pr checkout -f "$pr" >>"$LOGS/pr-$pr.log" 2>&1 || { echo "Could not check out #$pr; stopping."; exit 1; }
  echo "==> #$pr ($(git branch --show-current)): $COUNT unresolved comment(s)"

  rules="You are running unattended under the review-comments runner. Work only on PR #$pr (branch $branch), using the review-comments skill.
Follow AGENTS.md and run the project's checks before you finish.
Do not merge or rebase onto main, and do not resolve merge conflicts by merging main; only fix the unresolved review threads on this PR.
For each unresolved review thread: if it points to a real issue, fix it, run the checks, commit and push to this PR's branch, then resolve the thread after pushing. If it is not a real issue, reply to the thread explaining why; do not resolve it.
Never merge the PR, never touch other PRs or branches, and leave the working tree clean when you finish."
  prompt="$rules

Handle the unresolved review threads on PR #$pr. List the unresolved threads first and work through them one at a time."
  cont=(); passed=false; agent_failed=false

  for ((attempt = 1; attempt <= MAX_ATTEMPTS; attempt++)); do
    if timeout "$TIMEOUT" crush run -y -q -m "$MODEL" --small-model "$SMALL_MODEL" "${cont[@]}" "$prompt" >>"$LOGS/pr-$pr.log" 2>&1; then
      agent_failed=false
    else
      echo "  agent run $attempt exited non-zero; skipping checks"
      agent_failed=true
      (( attempt < MAX_ATTEMPTS )) && continue
      break
    fi
    if bash -c "$CHECK" >"$LOGS/pr-$pr.check.log" 2>&1; then passed=true; break; fi
    echo "  checks failed (attempt $attempt/$MAX_ATTEMPTS)"
    cont=(--continue)
    prompt="$rules
The checks failed. Fix these failures on PR #$pr without starting other work.

$(tail -n 150 "$LOGS/pr-$pr.check.log")"
  done

  if $agent_failed; then
    echo "Stopped at #$pr: agent exited non-zero after $MAX_ATTEMPTS attempts. Branch $branch left checked out. Log: $LOGS/pr-$pr.log"; exit 1
  fi
  if ! $passed; then
    echo "Stopped at #$pr: checks still failing after $MAX_ATTEMPTS attempts. Branch $branch left checked out. Logs: $LOGS"; exit 1
  fi

  # A clean tree is not enough: the agent must also have pushed. Compare
  # local HEAD with the PR's remote head, so a commit made but not pushed
  # stops the run instead of stranding it on the local branch.
  [[ -z "$(git status --porcelain)" ]] \
    || { echo "#$pr left uncommitted changes on $branch; stopping before the next checkout."; exit 1; }
  remote_head="$(gh pr view "$pr" --json headRefOid --jq .headRefOid 2>/dev/null || true)"
  [[ -n "$remote_head" && "$(git rev-parse HEAD)" == "$remote_head" ]] \
    || { echo "#$pr: local HEAD $(git rev-parse HEAD) does not match remote head ${remote_head:-unknown}; the agent may not have pushed. Stopping."; exit 1; }
  processed=$((processed + 1))
  echo "  #$pr: checks pass and HEAD is pushed."
done

git checkout -q "$start_branch"
echo "Done. Handled $processed PR(s). Logs: $LOGS"
