#!/usr/bin/env bash
# Works through Backlog.md tasks one at a time: implement, check, fix, mark Done.
# A task whose checks pass but whose acceptance criteria stay open (e.g. a
# human visual review) is a partial completion: it is committed, pushed, and
# opened as a draft PR with the task left In Progress, then the runner moves
# on to the next task instead of stopping.
# Each task gets its own branch stacked on the previous task's branch
# (the first on the branch checked out when the script starts, normally main),
# pushed, and opened as a PR. Merge the PRs in creation order.
# Usage: ./backlog-runner.sh                  # next ready task each time, in Backlog's order,
#                                             # skipping tasks labelled 'manual'
#        ./backlog-runner.sh TASK-4 TASK-7    # only these tasks, in this order (explicit
#                                             # arguments override the 'manual' label)
set -euo pipefail

MODEL="${MODEL:-halo-lemo/Muse-Glimmer-1.5-30B-GGUF-Q8_0}"
SMALL_MODEL="${SMALL_MODEL:-halo-flm/qwen4:35b-a3b}"
CHECK="${CHECK:-./scripts/check.sh}"
REMOTE="${REMOTE:-origin}"
ACTIVE="${ACTIVE:-In Progress}"; DONE="${DONE:-Done}"; TODO="${TODO:-To Do}"
SKIP_LABEL="${SKIP_LABEL:-manual}"   # auto mode skips tasks carrying this label
BLOCKED_FILE=".runner-blocked"       # agent writes a reason here instead of faking a blocked task
MAX_ATTEMPTS="${MAX_ATTEMPTS:-3}"
TIMEOUT="${TIMEOUT:-90m}"
LOGS="${LOGS:-$HOME/.cache/backlog-runner/$(basename "$PWD")}"   # outside the repo
mkdir -p "$LOGS"

command -v gh >/dev/null || { echo "gh CLI not found; needed to push branches and open PRs."; exit 1; }
gh auth status >/dev/null 2>&1 || { echo "gh is not authenticated; run 'gh auth login' first."; exit 1; }

available_models="$(crush models 2>/dev/null || true)"
for m in "$MODEL" "$SMALL_MODEL"; do
  grep -Fxq "$m" <<<"$available_models" || { echo "Model $m not found via 'crush models' (display names such as 'Muse 1.5' are not accepted by crush run -m; use the provider/model id from crushrc)."; exit 1; }
done

start_branch="$(git branch --show-current)"
[[ -n "$start_branch" ]] || { echo "Detached HEAD; check out a branch (normally main) first."; exit 1; }
parent="$start_branch"   # first task branches off this; each later task off the previous task's branch

# gh pr create resolves --base on the remote, so the base branch must exist
# there. A local-only start branch (e.g. runner-fix) otherwise fails after
# the agent has done the work: "Base ref must be a branch" / "No commits
# between <base> and <head>". Push the base first, failing fast if it
# cannot be pushed; later parents are already pushed task branches.
push_parent_if_needed() {
  local branch="$1" remote_sha=""
  git rev-parse --verify --quiet "refs/remotes/$REMOTE/$branch" >/dev/null \
    && remote_sha="$(git rev-parse "refs/remotes/$REMOTE/$branch")"
  if [[ "$remote_sha" != "$(git rev-parse "$branch")" ]]; then
    git push -q -u "$REMOTE" "$branch" || {
      echo "Cannot push base branch $branch to $REMOTE; stopping before any agent run."; exit 1; }
  fi
}
push_parent_if_needed "$parent"

slug() { printf '%s' "$1" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//' | cut -c1-40 | sed 's/-$//'; }

# First ready task without the skip label: in the first status, with every dependency finished.
next_ready() {
  backlog task list --ready --json | jq -r --arg l "$SKIP_LABEL" \
    '.tasks[] | select(((.labels // []) | index($l)) == null) | .id' | head -n1
}

queue=("$@"); last=""; done_count=0; partial_count=0
while :; do
  if (( $# )); then
    (( ${#queue[@]} )) || break
    id="${queue[0]}"; queue=("${queue[@]:1}")
    if backlog task view "$id" --json 2>/dev/null | jq -e --arg l "$SKIP_LABEL" '.task.labels // [] | index($l)' >/dev/null; then
      echo "==> $id is labelled $SKIP_LABEL; running anyway because it was named explicitly."
    fi
  else
    id="$(next_ready)"
    [[ -n "$id" ]] || break
    [[ "$id" != "$last" ]] || { echo "$id is still listed as ready after its run; stopping."; exit 1; }
  fi
  last="$id"

  [[ -z "$(git status --porcelain)" ]] || { echo "Working tree not clean before $id; stopping."; exit 1; }

  details="$(backlog task view "$id" --plain)"
  title="$(sed -n 's/^# [^ ]* - //p' <<<"$details" | head -n1)"; title="${title:-backlog task}"
  task_branch="task/$(tr '[:upper:]' '[:lower:]' <<<"$id")"
  s="$(slug "$title")"; [[ -n "$s" ]] && task_branch="$task_branch-$s"
  if git show-ref --verify --quiet "refs/heads/$task_branch"; then
    echo "Branch $task_branch already exists; resolve it before rerunning."; exit 1
  fi
  git checkout -q -b "$task_branch" "$parent"
  echo "==> $id: $title (branch $task_branch off $parent)"
  backlog task edit "$id" -s "$ACTIVE" >/dev/null

  rules="You are running unattended under the backlog runner. Work only on backlog task $id.
Follow AGENTS.md and run the project's checks before you finish. Check off each acceptance criterion as you meet it.
Do not commit, push, create branches, or open pull requests; the runner does all of that.
Do not change the task's status; the runner does that.
If an acceptance criterion needs something unavailable in this environment (another OS or machine, a human's judgement, visual review, an external service), do the rest of the task anyway: check off only the criteria you verified, leave the rest unchecked, and record in the task notes what a human still needs to check. The runner will open a draft PR and leave the task In Progress for those. Only if none of the task can be done without it, stop before changing anything: write a one-line reason to the file $BLOCKED_FILE in the repo root, leave the working tree otherwise clean, and end. Never check off a criterion you did not verify."
  prompt="$rules

$details"
  cont=(); passed=false; blocked=false; agent_failed=false

  for ((attempt = 1; attempt <= MAX_ATTEMPTS; attempt++)); do
    if timeout "$TIMEOUT" crush run -y -q -m "$MODEL" --small-model "$SMALL_MODEL" "${cont[@]}" "$prompt" >>"$LOGS/$id.agent.log" 2>&1; then
      agent_failed=false
    else
      echo "  agent run $attempt exited non-zero; skipping checks"
      agent_failed=true
      (( attempt < MAX_ATTEMPTS )) && continue
      break
    fi
    if [[ -f "$BLOCKED_FILE" ]]; then
      reason="$(head -n1 "$BLOCKED_FILE")"; rm -f "$BLOCKED_FILE"
      backlog task edit "$id" --append-notes "Runner: BLOCKED — ${reason:-no reason given}" --add-label "$SKIP_LABEL" -s "$TODO" >/dev/null || true
      echo "  blocked: ${reason:-no reason given}; labelled $SKIP_LABEL, status back to $TODO."
      [[ -z "$(git status --porcelain | grep -v '^.. backlog/' || true)" ]] || { echo "Blocked run left non-Backlog changes; stopping instead of discarding them."; exit 1; }
      git add -A
      if ! git diff --cached --quiet; then git commit -q -m "$id: blocked, labelled $SKIP_LABEL"; fi
      [[ "$(git rev-parse HEAD)" != "$(git rev-parse "$parent")" ]] \
        || { echo "Stopped at $id: no commits on $task_branch beyond $parent; nothing to open a PR for."; exit 1; }
      push_parent_if_needed "$parent"
      git push -q -u "$REMOTE" "$task_branch" || { echo "Push of blocked branch $task_branch failed; stopping."; exit 1; }
      pr_url="$(gh pr create --base "$parent" --head "$task_branch" --title "$id: blocked, labelled $SKIP_LABEL" \
        --body "Bookkeeping only: $id is blocked and labelled $SKIP_LABEL, so auto mode skips it.

Reason: ${reason:-no reason given}

Stacked on \`$parent\` — merge that PR first, then this one.")" \
        || { echo "gh pr create failed for blocked $task_branch (branch is pushed); stopping."; exit 1; }
      echo "  pushed $task_branch, PR: $pr_url (bookkeeping only); next task branches off $task_branch."
      parent="$task_branch"
      blocked=true; break
    fi
    if bash -c "$CHECK" >"$LOGS/$id.check.log" 2>&1; then passed=true; break; fi
    echo "  checks failed (attempt $attempt/$MAX_ATTEMPTS)"
    cont=(--continue)
    prompt="$rules
The checks failed. Fix these failures without starting other work.

$(tail -n 150 "$LOGS/$id.check.log")"
  done

  if $blocked; then continue; fi

  if $agent_failed; then
    backlog task edit "$id" --append-notes "Runner: agent exited non-zero after $MAX_ATTEMPTS attempts; checks were not run." >/dev/null || true
    echo "Stopped at $id: agent exited non-zero after $MAX_ATTEMPTS attempts. Branch $task_branch left checked out with uncommitted changes. Logs: $LOGS"; exit 1
  fi

  if ! $passed; then
    backlog task edit "$id" --append-notes "Runner: checks still failing after $MAX_ATTEMPTS attempts." >/dev/null || true
    echo "Stopped at $id: checks still failing. Branch $task_branch left checked out with uncommitted changes. Logs: $LOGS"; exit 1
  fi

  # Backlog refuses Done while acceptance criteria are open. That is a partial
  # completion, not a failure: publish as a draft PR, leave the task In
  # Progress, and move on to the next task.
  partial=false
  if ! backlog task edit "$id" -s "$DONE" >>"$LOGS/$id.check.log" 2>&1; then
    backlog task edit "$id" --append-notes "Runner: checks pass, but Backlog refused Done; opening a draft PR and leaving the task $ACTIVE. Review the open acceptance criteria." >/dev/null || true
    partial=true
  fi

  git add -A
  if ! git diff --cached --quiet; then git commit -q -m "$id: $title"; fi
  [[ "$(git rev-parse HEAD)" != "$(git rev-parse "$parent")" ]] \
    || { echo "Stopped at $id: no commits on $task_branch beyond $parent; nothing to open a PR for."; exit 1; }
  push_parent_if_needed "$parent"
  git push -q -u "$REMOTE" "$task_branch" || { echo "Push of $task_branch failed; stopping before PR creation."; exit 1; }
  pr_body="Implements $id.

Checks: \`$CHECK\` passed.

Stacked on \`$parent\` — merge that PR first, then this one."
  if $partial; then
    pr_body+="

Partial completion: checks pass but some acceptance criteria remain open (see the task notes). The task is left $ACTIVE; finish the open criteria before merging."
    pr_url="$(gh pr create --draft --base "$parent" --head "$task_branch" --title "$id: $title" --body "$pr_body")" \
      || { echo "gh pr create failed for $task_branch (branch is pushed); stopping."; exit 1; }
    partial_count=$((partial_count + 1))
    echo "  partial: committed $(git rev-parse --short HEAD), pushed $task_branch, draft PR: $pr_url; $id left $ACTIVE"
  else
    pr_url="$(gh pr create --base "$parent" --head "$task_branch" --title "$id: $title" --body "$pr_body")" \
      || { echo "gh pr create failed for $task_branch (branch is pushed); stopping."; exit 1; }
    done_count=$((done_count + 1))
    echo "  committed $(git rev-parse --short HEAD), pushed $task_branch, PR: $pr_url"
  fi
  parent="$task_branch"
done
echo "Finished $done_count completed task(s) and $partial_count partial task(s) as draft PRs. Stacked PRs were opened from $start_branch; merge them in creation order."
