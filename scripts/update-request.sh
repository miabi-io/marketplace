#!/usr/bin/env bash
# Turns an "Update a template" issue into a pull request and reports the outcome on the issue; run from the repository root on main.
set -euo pipefail

base="${BASE_BRANCH:-main}"
number="${ISSUE_NUMBER:?}"
author="${ISSUE_AUTHOR:?}"
author_id="${ISSUE_AUTHOR_ID:?}"
repo="${GITHUB_REPOSITORY:?}"
marker="<!-- template-update -->"
branch="update/issue-${number}"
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
    echo "### ❌ Template update needs changes"
    echo
    cat "$1"
    echo
    echo "Edit this issue to fix it. The check runs again on every edit."
  } >"$report"
  post_report
  git reset -q --hard && git clean -qfd -- official community
  exit 0
}

printf '%s' "${ISSUE_BODY:-}" >"${work}/body.md"
go run ./cmd/marketplace update-request --body "${work}/body.md" --result "${work}/result.json"
result="${work}/result.json"

if [[ "$(jq -r .ok "$result")" != "true" ]]; then
  jq -r '.errors[] | "- " + .' "$result" >"${work}/why.md"
  reject "${work}/why.md"
fi

name=$(jq -r .template "$result")
from=$(jq -r .from "$result")
to=$(jq -r .to "$result")
dir=$(jq -r .path "$result")
breaking=$(jq -r .breaking "$result")
changes=$(jq -r '.changes[]' "$result" | sed 's/^/- /')
pruned=$(jq -r '.pruned // [] | join(", ")' "$result")

if ! go run ./cmd/marketplace lint >"${work}/lint.log" 2>&1; then
  { echo "The catalog validator rejected \`${dir}\`."; echo; echo '```'; tail -n 60 "${work}/lint.log"; echo '```'; } >"${work}/why.md"
  reject "${work}/why.md"
fi
go run ./cmd/marketplace generate >/dev/null 2>&1

title="chore(${name}): bump to template ${to}"
git config user.name "github-actions[bot]"
git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
git switch -q -C "$branch"
git add -A official community export.json registry/index.json
git commit -q -m "$title" -m "$changes" -m "Requested in #${number}." \
  -m "Co-authored-by: ${author} <${author_id}+${author}@users.noreply.github.com>"
git push -q --force origin "$branch"

body="Update requested by @${author} in #${number}: \`${name}\` ${from} → ${to}.

${changes}

Release notes are in \`${dir}/release.yaml\`."
[[ -n "$pruned" ]] && body+="

Removes ${pruned}: a template keeps its newest 5 versions."
[[ "$breaking" == "true" ]] && body+="

**Breaking.** Check that the release notes describe the manual steps, and set \`requiresFrom\` if installs can't skip versions."
body+="

Edits to the issue rebuild this branch.

Closes #${number}"

draft=()
[[ "$breaking" == "true" ]] && draft=(--draft)
pr=$(GH_TOKEN="${PR_TOKEN:-$GH_TOKEN}" gh pr list --repo "$repo" --head "$branch" --state open --json url --jq '.[0].url // empty')
if [[ -n "$pr" ]]; then
  GH_TOKEN="${PR_TOKEN:-$GH_TOKEN}" gh pr edit "$pr" --repo "$repo" --title "$title" --body "$body" >/dev/null
else
  pr=$(GH_TOKEN="${PR_TOKEN:-$GH_TOKEN}" gh pr create --repo "$repo" --base "$base" --head "$branch" --title "$title" --body "$body" "${draft[@]}")
fi

{
  echo "$marker"
  echo "### ✅ Template update ready for review"
  echo
  echo "Pull request: ${pr}"
  echo
  echo "\`${name}\` ${from} → ${to}:"
  echo "$changes"
  [[ -n "$pruned" ]] && echo "- Removes ${pruned} (a template keeps its newest 5 versions)."
  echo
  echo "A maintainer reviews the pull request. Edit this issue to change the tags or notes, and the pull request updates."
} >"$report"
post_report
git switch -q "$base"
