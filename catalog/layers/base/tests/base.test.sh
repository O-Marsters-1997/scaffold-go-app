#!/usr/bin/env bash
set -u
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

check() {
  if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1: want $2 got $3"; fail=1; fi
}

proj=$tmp/proj
cp -R "$here/files" "$proj"
find "$proj" -name '*.tmpl' | while read -r f; do
  sed 's/\[\[ \.Name \]\]/demo/g' "$f" >"${f%.tmpl}"
  rm "$f"
done

check "CLAUDE.md is @AGENTS.md" "@AGENTS.md" "$(cat "$proj/CLAUDE.md")"
check "AGENTS.md names project" "# demo" "$(head -1 "$proj/AGENTS.md")"
check "AGENTS.md indexes base doc" "1" "$(grep -c 'docs/agents/base.md' "$proj/AGENTS.md")"

run() { printf '%s' "$2" | (cd "$proj" && .claude/hooks/run.sh "$1") >/dev/null 2>&1; echo $?; }
bash_in() { printf '{"tool_input":{"command":"%s"}}' "$1"; }

git -C "$proj" init -q -b feature
check "push to main blocked" 2 "$(run PreToolUse "$(bash_in 'git push origin main')")"
check "push HEAD:main blocked" 2 "$(run PreToolUse "$(bash_in 'git push origin HEAD:main')")"
check "push feature allowed" 0 "$(run PreToolUse "$(bash_in 'git push origin feature')")"
check "bare push on feature allowed" 0 "$(run PreToolUse "$(bash_in 'git push')")"
check "unrelated command allowed" 0 "$(run PreToolUse "$(bash_in 'ls')")"
git -C "$proj" checkout -q -b main
check "bare push on main blocked" 2 "$(run PreToolUse "$(bash_in 'git push')")"
check "unknown event passes" 0 "$(run Nope '{}')"

bin=$tmp/bin
mkdir "$bin"
fake_gh() { printf '#!/bin/sh\necho "%s"\n' "$1" >"$bin/gh"; chmod +x "$bin/gh"; }
runci() { printf '%s' "$(bash_in "$1")" | (cd "$proj" && PATH="$bin:$PATH" .claude/hooks/run.sh PreToolUse) >/dev/null 2>&1; echo $?; }
fake_gh "build	fail	1m	https://x"
check "merge with red check blocked" 2 "$(runci 'gh pr merge 3')"
check "ready with red check blocked" 2 "$(runci 'gh pr ready 3')"
check "non-merge gh allowed" 0 "$(runci 'gh pr view 3')"
fake_gh "build	pass	1m	https://x"
check "merge with green check allowed" 0 "$(runci 'gh pr merge 3')"


git -C "$proj" -c user.email=a@b -c user.name=n commit -q --allow-empty -m base
git -C "$proj" branch -f feature2
git -C "$proj" checkout -q -b clash
echo ours >"$proj/f"; git -C "$proj" add f; git -C "$proj" -c user.email=a@b -c user.name=n commit -qm ours
git -C "$proj" checkout -q -b theirs feature2
echo theirs >"$proj/f"; git -C "$proj" add f; git -C "$proj" -c user.email=a@b -c user.name=n commit -qm theirs
git -C "$proj" update-ref refs/remotes/origin/main theirs
git -C "$proj" checkout -q clash
check "check-conflicts fails on conflict" 1 "$(cd "$proj" && just check-conflicts >/dev/null 2>&1; echo $?)"
git -C "$proj" update-ref refs/remotes/origin/main feature2
check "check-conflicts passes when clean" 0 "$(cd "$proj" && just check-conflicts >/dev/null 2>&1; echo $?)"
check "push refs/heads/main blocked" 2 "$(run PreToolUse "$(bash_in 'git push origin HEAD:refs/heads/main')")"
check "push +main blocked" 2 "$(run PreToolUse "$(bash_in 'git push origin +main')")"
check "git -C push main blocked" 2 "$(run PreToolUse "$(bash_in 'git -C sub push origin main')")"
fake_gh "build	pending	1m	https://x"
check "merge with pending check blocked" 2 "$(runci 'gh pr merge 3')"

if command -v just >/dev/null; then
  out=$(cd "$proj" && just --list 2>&1)
  for r in default check-conflicts ci; do
    case "$out" in *"$r"*) echo "ok   just lists $r" ;; *) echo "FAIL just lists $r"; fail=1 ;; esac
  done
fi
exit $fail
