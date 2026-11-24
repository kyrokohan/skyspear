#!/bin/sh
# Runs the tests under the race detector, each test in a process of its own and as many at once
# as there are CPUs. Most tests make a world each, one after another, so go test alone keeps one
# CPU busy for each package; here they share the whole machine. RUN and SKIP narrow them as make
# check's do, as awk patterns on a test's name: it runs if it matches RUN and does not match SKIP.
# SHARD=k/n keeps the k-th of every n tests left, so that n machines share them out by turns, the
# long tests and the short ones alike. Run it from the repository's root, through make racequeue.
set -eu
RUN=${RUN:-}
SKIP=${SKIP:-}
SHARD=${SHARD:-1/1}
k=${SHARD%/*}
n=${SHARD#*/}
case "$SHARD" in
*[!0-9/]* | */*/*) k=0 ;;
[0-9]*/[0-9]*) ;;
*) k=0 ;;
esac
[ "$k" -ge 1 ] && [ "$k" -le "$n" ] || { echo "SHARD is k/n with k from 1 to n, such as 1/2, and is \"$SHARD\"" >&2; exit 1; }
cpus=$(getconf _NPROCESSORS_ONLN)
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT

go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}} {{.Dir}}{{end}}' ./... |
	awk -v b="$bin" 'NF { e = $1; gsub("/", "_", e); print $1, $2, b "/" e ".test" }' > "$bin/packages"
[ -s "$bin/packages" ] || { echo "no packages with tests" >&2; exit 1; }
awk '{ print $1, $3 }' "$bin/packages" | xargs -P "$cpus" -L 1 sh -c 'go test -race -c -o "$2" "$1"' sh

while read -r _ dir exe; do
	(cd "$dir" && "$exe" -test.list '.*') | awk -v d="$dir" -v e="$exe" '/^(Test|Example|Fuzz)/ { print d, e, $1 }'
done < "$bin/packages" |
	awk -v run="$RUN" -v skip="$SKIP" '(run == "" || $3 ~ run) && (skip == "" || $3 !~ skip)' |
	awk -v k="$k" -v n="$n" '(NR - 1) % n == k - 1' > "$bin/tests"
[ -s "$bin/tests" ] || { echo "no tests match RUN, SKIP and SHARD" >&2; exit 1; }
echo "$(wc -l < "$bin/tests" | tr -d ' ') tests, shard $SHARD, $cpus at a time, under the race detector"

# A failing test prints its own output; the others print nothing.
xargs -P "$cpus" -L 1 sh -c 'cd "$1" && out=$("$2" -test.run "^$3\$" -test.timeout 20m 2>&1) || { printf "FAIL %s\n%s\n" "$3" "$out"; exit 1; }' sh < "$bin/tests"
echo "All race tests passed!"
