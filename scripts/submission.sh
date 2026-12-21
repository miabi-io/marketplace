#!/usr/bin/env bash
# Turns a "Submit a template" issue into a pull request and reports the outcome on the issue; run from the repository root on main.
set -euo pipefail

base="${BASE_BRANCH:-main}"
number="${ISSUE_NUMBER:?}"
author="${ISSUE_AUTHOR:?}"
author_id="${ISSUE_AUTHOR_ID:?}"
tier="${TIER:-auto}"
repo="${GITHUB_REPOSITORY:?}"
marker="<!-- template-submission -->"
branch="submission/issue-${number}"
work=$(mktemp -d)
report="${work}/report.md"

# Only the comment github-actions[bot] wrote is edited, so a contributor can't plant one the bot overwrites.
post_report() {
  local id
  id=$(gh api --paginate "repos/${repo}/issues/${number}/comments" \
    --jq ".[] | select(.user.login == \"github-actions[bot]\" and (.body | startswith(\"${marker}\"))) | .id" | head -n1)
  if [[ -n "$id" ]]; then
    gh api -X PATCH "repos/${repo}/issues/comments/${id}" -F body=@"$report" >/dev/null
  else
    gh api -X POST "repos/${repo}/issues/${number}/comments" -F body=@"$report" >/dev/null
  fi
}

reject() {
  {
    echo "$marker"
    echo "### ❌ Template submission needs changes"
    echo
    cat "$1"
    echo
    echo "Edit this issue to fix it. The check runs again on every edit."
  } >"$report"
  post_report
  git reset -q --hard && git clean -qfd -- official community
  exit 0
}

log_block() {
  echo "<details><summary>$1</summary>"
  echo
  echo '```'
  tail -n 60 "$2"
  echo '```'
  echo "</details>"
}

printf '%s' "${ISSUE_BODY:-}" >"${work}/body.md"
go run ./cmd/marketplace submit --body "${work}/body.md" --author "$author" --tier "$tier" --result "${work}/result.json"
result="${work}/result.json"

if [[ "$(jq -r .ok "$result")" != "true" ]]; then
  jq -r '.errors[] | "- " + .' "$result" >"${work}/why.md"
  reject "${work}/why.md"
fi

name=$(jq -r .name "$result")
display=$(jq -r .display_name "$result")
version=$(jq -r .version "$result")
source=$(jq -r .source "$result")
dir=$(jq -r .dir "$result")
update=$(jq -r .update "$result")
reason=$(jq -r .tier_reason "$result")

go run ./cmd/marketplace lock "$name" >"${work}/lock.log" 2>&1 || true
if ! go run ./cmd/marketplace lint >"${work}/lint.log" 2>&1; then
  { echo "The catalog validator rejected \`${dir}\`."; echo; log_block "lint output" "${work}/lint.log"; } >"${work}/why.md"
  reject "${work}/why.md"
fi
if ! go run ./cmd/marketplace check-images "$name" >"${work}/images.log" 2>&1; then
  { echo "An image in \`${dir}\` does not resolve in its registry. Check the image names and tags."; echo; log_block "check-images output" "${work}/images.log"; } >"${work}/why.md"
  reject "${work}/why.md"
fi
go run ./cmd/marketplace generate >/dev/null 2>&1

if [[ "$update" == "true" ]]; then
  title="feat(${name}): publish template ${version}"
else
  title="feat(${name}): add ${source} template ${display}"
fi
git config user.name "github-actions[bot]"
git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
git switch -q -C "$branch"
git add -A official community export.json registry/index.json
git commit -q -m "$title" -m "Submitted in #${number}." \
  -m "Co-authored-by: ${author} <${author_id}+${author}@users.noreply.github.com>"
git push -q --force origin "$branch"

notes=$(jq -r '(.notes // [])[] | "- " + .' "$result")
body="Template submitted by @${author} in #${number}.

| | |
|---|---|
| Template | \`${name}\` ${version} |
| Folder | \`${dir}\` |
| Tier | ${source}: ${reason} |

${notes}

Edits to the issue rebuild this branch. To change the tier, label the issue \`tier:official\` or \`tier:community\`.

Closes #${number}"

pr=$(GH_TOKEN="${PR_TOKEN:-$GH_TOKEN}" gh pr list --repo "$repo" --head "$branch" --state open --json url --jq '.[0].url // empty')
if [[ -n "$pr" ]]; then
  GH_TOKEN="${PR_TOKEN:-$GH_TOKEN}" gh pr edit "$pr" --repo "$repo" --title "$title" --body "$body" >/dev/null
else
  pr=$(GH_TOKEN="${PR_TOKEN:-$GH_TOKEN}" gh pr create --repo "$repo" --base "$base" --head "$branch" --title "$title" --body "$body")
fi

{
  echo "$marker"
  echo "### ✅ Template submission accepted for review"
  echo
  echo "Pull request: ${pr}"
  echo
  echo "- \`${name}\` ${version} goes to \`${dir}\`."
  echo "- Tier **${source}**: ${reason}."
  [[ -n "$notes" ]] && echo "$notes"
  echo
  echo "A maintainer reviews the pull request. Edit this issue to change the template, and the pull request updates."
} >"$report"
post_report
git switch -q "$base"
