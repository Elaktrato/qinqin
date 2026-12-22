#!/usr/bin/env bash
# prep.sh WT BRANCH NEWNUM : worktree, merge develop, keep-both changelog, take ours on version, renumber
set -e
cd /home/user/qinqin
[ -d .claude/worktrees/$1 ] || { git fetch -q origin $2; git worktree add -q .claude/worktrees/$1 -b $2 origin/$2; }
cd .claude/worktrees/$1
git fetch -q origin develop
git merge --no-edit origin/develop >/dev/null 2>&1 || true
U=$(git diff --name-only --diff-filter=U)
echo "conflicts: $U"
for f in $U; do case $f in
  docs/contracts/version/version.json|server/internal/api/version.go) git checkout --ours $f;;
  docs/contracts/CHANGELOG.md|docs/superpowers/plans/*|docs/releases/NEXT.md|docs/i18n/*/REVIEW.md) python3 /home/user/qq-tools/bin/keepboth.py $f;;
  *) echo "MANUAL: $f";;
esac; done
old=$(grep -oP 'ContractVersion = \K[0-9]+' server/internal/api/version.go)
echo "old $old new $3"
if [ -n "$3" ] && [ "$old" != "$3" ]; then
  sed -i "s/ContractVersion = $old/ContractVersion = $3/" server/internal/api/version.go
  sed -i "s/\"contract\": $old/\"contract\": $3/g" docs/contracts/version/version.json
  sed -i "0,/(contract $old)/s//(contract $3)/" docs/contracts/CHANGELOG.md
fi
grep -n '^## ' docs/contracts/CHANGELOG.md | head -4
grep -rln '^<<<<<<<' . --include=* 2>/dev/null | grep -v node_modules | head
# no auto add; resolve MANUAL files first
