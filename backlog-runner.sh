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
PR_DESC_FILE=".pr-description.md"     # agent writes the PR description here; runner uses it, then deletes it
MAX_ATTEMPTS="${MAX_ATTEMPTS:-3}"
TIMEOUT="${TIMEOUT:-90m}"
SLUG_TIMEOUT="${SLUG_TIMEOUT:-2m}"   # naming call only; a slow model falls back to the deterministic slug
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

# Branch slug: a brief description — at most the first four words of the title,
# with trailing function words dropped so it does not end mid-phrase.
slug() {
  local -a words=()
  read -ra words <<<"$1"
  (( ${#words[@]} > 4 )) && words=("${words[@]:0:4}")
  while (( ${#words[@]} > 1 )); do
    case "${words[-1],,}" in
      and|or|the|a|an|to|into|of|for|on|in|with|from|by) words=("${words[@]:0:${#words[@]}-1}") ;;
      *) break ;;
    esac
  done
  printf '%s' "${words[*]}" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//'
}

# Descriptive branch suffix: ask the small model for a brief slug based on the
# task. The task/task-N prefix stays deterministic; only this suffix is
# model-chosen, so any failure or non-conforming reply falls back to slug.
branch_slug() {
  local title="$1" details="$2" out=""
  out="$(cd "$(mktemp -d)" && timeout "$SLUG_TIMEOUT" crush run -y -q -m "$SMALL_MODEL" \
    "Suggest a git branch slug for this backlog task. Do not use any tools and do not edit any files. Reply with ONLY the slug: lowercase words joined by hyphens, at most four words, no other text. Example: document-edit-preview-tabs

Task: $title

$(printf '%s' "$details" | head -c 3000)" 2>/dev/null || true)"
  out="$(printf '%s' "$out" | tr -d '\r' | grep -m1 -v '^[[:space:]]*$' | tr '[:upper:]' '[:lower:]' | sed -E 's/^[^a-z0-9]*//; s/[^a-z0-9-]+$//')"
  if [[ "$out" =~ ^[a-z0-9]+(-[a-z0-9]+){0,3}$ ]]; then
    printf '%s' "$out"; return
  fi
  slug "$title"
}

# A description is usable only if it describes the work: both sections present
# and more than a one-liner. Quality beyond that is the prompt's job.
valid_pr_description() {
  [[ -s "$PR_DESC_FILE" ]] || return 1
  grep -q '^## Summary' "$PR_DESC_FILE" && grep -q '^## Changes' "$PR_DESC_FILE" \
    && (( $(wc -l <"$PR_DESC_FILE") >= 6 ))
}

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
  s="$(branch_slug "$title" "$details")"; [[ -n "$s" ]] && task_branch="$task_branch-$s"
  if git show-ref --verify --quiet "refs/heads/$task_branch"; then
    echo "Branch $task_branch already exists; resolve it before rerunning."; exit 1
  fi
  git checkout -q -b "$task_branch" "$parent"
  rm -f "$PR_DESC_FILE"
  echo "==> $id: $title (branch $task_branch off $parent)"
  backlog task edit "$id" -s "$ACTIVE" >/dev/null

  rules="You are running unattended under the backlog runner. Work only on backlog task $id.
Follow AGENTS.md and run the project's checks before you finish. Check off each acceptance criterion as you meet it.
Do not commit, push, create branches, or open pull requests; the runner does all of that.
Do not change the task's status; the runner does that.
Before you finish, write the pull-request description to $PR_DESC_FILE in the repo root. It is the only record of the work in the PR, so describe what was done, not the process of doing it:
- ## Summary: 1-3 sentences on what changed and its user-visible effect. Do not restate the task title and do not say 'Implements $id'.
- ## Changes: bullets of concrete behaviour and the files/components changed; note anything bundled in or deferred.
- ## Validation: only checks and benchmarks actually run, with results. Mention $CHECK here only, never as the whole description. Add a ## Status section only if an acceptance criterion remains unverified.
Do not describe commit/push/PR mechanics, runner internals, or checking off criteria. Do not add a stacking/base note; the runner appends it. Leave the file uncommitted; the runner reads it, then deletes it before committing.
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
    if ! bash -c "$CHECK" >"$LOGS/$id.check.log" 2>&1; then
      echo "  checks failed (attempt $attempt/$MAX_ATTEMPTS)"
      cont=(--continue)
      prompt="$rules
The checks failed. Fix these failures without starting other work. Update $PR_DESC_FILE if your fix changes the work.

$(tail -n 150 "$LOGS/$id.check.log")"
      continue
    fi
    if valid_pr_description; then passed=true; break; fi
    echo "  checks passed, but $PR_DESC_FILE is missing or incomplete (attempt $attempt/$MAX_ATTEMPTS)"
    cont=(--continue)
    prompt="$rules
The checks passed, but $PR_DESC_FILE is missing or incomplete: it needs a ## Summary and a ## Changes section describing the work actually done (see the rules above). Do not change any code; write it from the task and 'git diff $parent' / 'git status'."
  done

  if $blocked; then continue; fi

  if $agent_failed; then
    backlog task edit "$id" --append-notes "Runner: agent exited non-zero after $MAX_ATTEMPTS attempts; checks were not run." >/dev/null || true
    echo "Stopped at $id: agent exited non-zero after $MAX_ATTEMPTS attempts. Branch $task_branch left checked out with uncommitted changes. Logs: $LOGS"; exit 1
  fi

  if ! $passed; then
    backlog task edit "$id" --append-notes "Runner: checks or PR description still incomplete after $MAX_ATTEMPTS attempts." >/dev/null || true
    echo "Stopped at $id: checks or PR description still incomplete. Branch $task_branch left checked out with uncommitted changes. Logs: $LOGS"; exit 1
  fi

  # Backlog refuses Done while acceptance criteria are open. That is a partial
  # completion, not a failure: publish as a draft PR, leave the task In
  # Progress, and move on to the next task. Any other failure (invalid $DONE,
  # task-file write error, ...) stops the run instead of publishing a draft.
  partial=false
  if ! done_out="$(backlog task edit "$id" -s "$DONE" 2>&1)"; then
    printf '%s\n' "$done_out" >>"$LOGS/$id.check.log"
    if ! grep -q 'Unchecked acceptance criteria' <<<"$done_out" \
      || ! backlog task view "$id" --json 2>/dev/null | jq -e '(.task.acceptanceCriteriaCompleted // 0) < (.task.acceptanceCriteriaCount // 0)' >/dev/null; then
      echo "Stopped at $id: marking $DONE failed for a reason other than open acceptance criteria; not publishing a partial PR. See $LOGS/$id.check.log"; exit 1
    fi
    backlog task edit "$id" --append-notes "Runner: checks pass, but Backlog refused Done; opening a draft PR and leaving the task $ACTIVE. Review the open acceptance criteria." >>"$LOGS/$id.check.log" 2>&1 \
      || { echo "Stopped at $id: recording the partial-completion note failed; not publishing a draft PR. See $LOGS/$id.check.log"; exit 1; }
    partial=true
  fi

  # Snapshot the agent-written description outside the repo, then drop the
  # working-tree copy so it is never committed.
  cp "$PR_DESC_FILE" "$LOGS/$id.pr-body.md"
  if [[ "$parent" == "$start_branch" ]]; then
    printf '\nBased on `%s`.\n' "$parent" >>"$LOGS/$id.pr-body.md"
  else
    printf '\nStacked on `%s` — merge that PR first, then this one.\n' "$parent" >>"$LOGS/$id.pr-body.md"
  fi
  rm -f "$PR_DESC_FILE"
  git add -A
  if ! git diff --cached --quiet; then git commit -q -m "$id: $title"; fi
  [[ "$(git rev-parse HEAD)" != "$(git rev-parse "$parent")" ]] \
    || { echo "Stopped at $id: no commits on $task_branch beyond $parent; nothing to open a PR for."; exit 1; }
  push_parent_if_needed "$parent"
  git push -q -u "$REMOTE" "$task_branch" || { echo "Push of $task_branch failed; stopping before PR creation."; exit 1; }
  if $partial; then
    pr_url="$(gh pr create --draft --base "$parent" --head "$task_branch" --title "$id: $title" \
      --body-file "$LOGS/$id.pr-body.md")" \
      || { echo "gh pr create failed for $task_branch (branch is pushed); stopping."; exit 1; }
    partial_count=$((partial_count + 1))
    echo "  partial: committed $(git rev-parse --short HEAD), pushed $task_branch, draft PR: $pr_url; $id left $ACTIVE"
  else
    pr_url="$(gh pr create --base "$parent" --head "$task_branch" --title "$id: $title" \
      --body-file "$LOGS/$id.pr-body.md")" \
      || { echo "gh pr create failed for $task_branch (branch is pushed); stopping."; exit 1; }
    done_count=$((done_count + 1))
    echo "  committed $(git rev-parse --short HEAD), pushed $task_branch, PR: $pr_url"
  fi
  parent="$task_branch"
done
echo "Finished $done_count completed task(s) and $partial_count partial task(s) as draft PRs. Stacked PRs were opened from $start_branch; merge them in creation order."
