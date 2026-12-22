#!/usr/bin/env bash
# LeetCode の問題用の雛形を作る。
#
# 使い方:
#   scripts/init-problem.sh <lang> "<番号>. <タイトル>"
#   例: scripts/init-problem.sh go "200. Number of Islands"
#
# 作るもの（go の場合）:
#   golang/200_NumberOfIslands/memo.md
#   golang/200_NumberOfIslands/step{1,2,3}/step{1,2,3}.go
set -euo pipefail

usage() {
	echo "usage: $0 <lang> \"<number>. <title>\"" >&2
	echo "  e.g. $0 go \"200. Number of Islands\"" >&2
	exit 1
}

[[ $# -eq 2 ]] || usage
lang=$1
problem=$2

# "200. Number of Islands" -> number=200, title="Number of Islands"
if [[ ! $problem =~ ^[[:space:]]*([0-9]+)\.[[:space:]]*(.+[^[:space:]])[[:space:]]*$ ]]; then
	echo "error: problem must look like \"200. Number of Islands\"" >&2
	exit 1
fi
number=${BASH_REMATCH[1]}
title=${BASH_REMATCH[2]}

case $lang in
go | golang)
	lang_dir=golang
	ext=go
	;;
*)
	echo "error: unsupported lang: $lang (supported: go)" >&2
	exit 1
	;;
esac

# 単語の頭を大文字にしてつなげる。記号は捨てる。
# "Linked List Cycle II" -> "LinkedListCycleII"
pascal=$(printf '%s' "$title" | awk '{
	out = ""
	for (i = 1; i <= NF; i++) {
		w = $i
		gsub(/[^A-Za-z0-9]/, "", w)
		out = out toupper(substr(w, 1, 1)) substr(w, 2)
	}
	print out
}')

# LeetCode の URL の slug。小文字にして、英数字・空白・ハイフン以外を捨て、空白をハイフンにする。
# "Pow(x, n)" -> "powx-n"
slug=$(printf '%s' "$title" | tr '[:upper:]' '[:lower:]' |
	sed -E 's/[^a-z0-9 -]//g; s/[ -]+/-/g; s/^-//; s/-$//')

branch="${number}_$(printf '%s' "$slug" | tr '-' '_')"

repo_root=$(cd "$(dirname "$0")/.." && pwd)
dir="$repo_root/$lang_dir/${number}_${pascal}"

if [[ -e $dir ]]; then
	echo "error: already exists: ${dir#"$repo_root"/}" >&2
	exit 1
fi

mkdir -p "$dir"

cat >"$dir/memo.md" <<EOF
# ${number}. ${title}

<https://leetcode.com/problems/${slug}/description/>

## 制約

-

## Step1

### 計算量

- 時間計算量:
- 空間計算量:

## Step2

## Step3

- Step2の実装を練習
EOF

for step in 1 2 3; do
	mkdir -p "$dir/step$step"
	case $ext in
	go)
		printf 'package step%d\n' "$step" >"$dir/step$step/step$step.go"
		;;
	esac
done

echo "created ${dir#"$repo_root"/}"
(cd "$repo_root" && find "${dir#"$repo_root"/}" -type f | sort | sed "s/^/  /")
echo
echo "branch name: $branch"
echo "  git switch -c $branch"
