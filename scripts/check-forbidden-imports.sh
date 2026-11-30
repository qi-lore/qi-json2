#!/usr/bin/env bash
#
# check-forbidden-imports.sh enforces the import boundary of the qi-json2
# constitution:
#
#   V.  No External Dependencies     - the shipped module (including its tests
#       and benchmarks) MUST NOT import encoding/json. The nested, non-shipped
#       bench/ module is the sole carve-out and is excluded here.
#   VI. No Reflection in the Runtime - the shipped runtime MUST NOT use reflect
#       or unsafe; reflection is permitted only in the build-time generator,
#       which runs at build time and is never imported by the runtime path.
#
# Every shipped .go file (outside bench/) is scanned for import specs of
# "reflect", "unsafe" or "encoding/json". A violating file MUST be listed in the
# allowlist below, with a reason. The allowlist is TRANSITIONAL: it holds only
# the build-time generator (permitted by VI) and the legacy T003 reflection
# encoder and its tests, which are removed by T013/T017. It MUST shrink to empty
# as the pivot lands: a stale entry (a file that no longer exists, or no longer
# imports a forbidden package) fails the check so the list cannot silently rot.
#
# Usage: run from the repository root (no arguments).
set -euo pipefail

# Allowlist: one "path<TAB>reason" entry per line. Keep it short and shrinking.
allowlist=$(cat <<'EOF'
cmd/qi-json2-gen/main.go	build-time generator; reflection is permitted by VI
internal/json/encode_core.go	legacy T003 reflection encoder; removed by T013/T017
internal/json/encode_fields.go	legacy T003 reflection encoder; removed by T013/T017
internal/json/encode_gen.go	legacy T003 codegen target; removed by T013/T017
internal/json/encode_generated.go	legacy T003 generated specialization; removed by T013/T017
internal/json/encode_gen_test.go	legacy T003 test (encoding/json + reflect); removed by T013/T017
encode_test.go	legacy T003 test (encoding/json); removed by T013/T017
EOF
)

forbidden='reflect unsafe encoding/json'

# import_specs prints the string-literal of every import spec in a Go file,
# ignoring comments and string literals outside the import block. It relies on
# gofmt-canonical formatting (enforced by `make verify`): a block import has
# "import (" on its own line and ")" at column 0; a single import is
# `import "x"`.
import_specs() {
	awk '
		/^import[[:space:]]*\(/ { inblock = 1; next }
		inblock && /^\)/         { inblock = 0; next }
		inblock                  { print; next }
		/^import[[:space:]]+/    { print }
	' "$1"
}

is_allowed_file() {
	printf '%s\n' "$allowlist" | cut -f1 | grep -qxF "$1"
}

fail=0
violations_seen=' '

# Scan every shipped .go file in the working tree — tracked and untracked but
# not ignored — so a new file is guarded before it is committed. bench/ is a
# separate module and is excluded.
while IFS= read -r file; do
	[ -z "$file" ] && continue
	# A tracked file deleted from the working tree (its removal not yet
	# committed) has no content to scan.
	[ -f "$file" ] || continue
	specs="$(import_specs "$file")"

	hit=''
	for pkg in $forbidden; do
		if printf '%s\n' "$specs" | grep -qE "(\"|/)$pkg\""; then
			hit="$pkg"
			break
		fi
	done
	[ -z "$hit" ] && continue

	if is_allowed_file "$file"; then
		violations_seen="$violations_seen$file "
	else
		echo "::error title=forbidden-imports file=$file::$file imports \"$hit\", which constitution V/VI forbids in the shipped module."
		fail=1
	fi
done < <(git ls-files --cached --others --exclude-standard '*.go' | grep -v '^bench/')

# A stale allowlist entry must be removed so the list keeps shrinking.
while IFS=$'\t' read -r file reason; do
	[ -z "$file" ] && continue
	case "$violations_seen" in
	*" $file "*) ;;
	*)
		echo "::error title=forbidden-imports allowlist::$file is allowlisted but no longer imports a forbidden package (or no longer exists). Remove it so the allowlist shrinks."
		fail=1
		;;
	esac
done <<<"$allowlist"

if [ "$fail" -eq 0 ]; then
	echo "import boundary OK: no forbidden imports outside the transitional allowlist."
fi
exit "$fail"
