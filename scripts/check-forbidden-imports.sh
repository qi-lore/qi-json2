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
# Three checks run; the script exits 1 if any trips:
#
#   (1) direct imports   - every shipped .go file (outside bench/) is scanned for
#       import specs of "reflect", "unsafe" or "encoding/json". A violating file
#       MUST be listed in the allowlist below, with a reason. The allowlist holds
#       only the build-time generator (permitted by VI); a stale entry (a file
#       that no longer exists, or no longer imports a forbidden package) fails
#       the check so the list cannot silently rot.
#   (2) transitive reflect - every shipped package (everything in the module
#       except the build-time generator) is checked with `go list -deps`; a
#       transitive reflect link fails, so fmt (which pulls in reflect via
#       internal/fmtsort) can never sneak reflection back into the runtime.
#   (3) link-time symbols - a representative program linking the shipped runtime
#       through the public facade (scripts/linkcheck) is built and inspected with
#       `go tool nm`; retained reflect.* symbols fail. Building it by explicit
#       file path keeps test files (which may import fmt) out of the check.
#
# The nested bench/ and compat/ modules have their own go.mod, so `go list ./...`
# and the git scan below never descend into them.
#
# Checks (2) and (3) require a Go toolchain whose standard library does not itself
# link reflect (Go 1.25+); CI runs this guard on 1.27.x. On Go 1.24 the stdlib
# reaches reflect via encoding/binary, so the guard reports that plainly instead
# of flagging the runtime.
#
# Usage: run from the repository root (no arguments).
set -euo pipefail

# Allowlist: one "path<TAB>reason" entry per line. Keep it short and shrinking.
allowlist=$(cat <<'EOF'
cmd/qi-json2-gen/main.go	build-time generator; reflection is permitted by VI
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

# contains_line reports whether $1 occurs as a whole line of $2. It avoids a
# pipe so `set -o pipefail` cannot turn an early-exit grep into a false failure.
contains_line() {
	case $'\n'"$2"$'\n' in
	*$'\n'"$1"$'\n'*) return 0 ;;
	*) return 1 ;;
	esac
}

fail=0
violations_seen=' '

# --- (1) direct imports -------------------------------------------------------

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

# --- (2) transitive reflect ---------------------------------------------------

# Checks (2) and (3) can only distinguish our code from the standard library on a
# toolchain whose stdlib does not itself link reflect. On Go 1.24, encoding/base64
# (imported by internal/encode) reaches reflect through encoding/binary, so the
# checks below would flag the stdlib; report that plainly instead.
if go list -deps encoding/base64 2>/dev/null | grep -qx reflect; then
	echo "::error title=forbidden-imports::this Go toolchain links reflect in the standard library (encoding/base64 -> encoding/binary), so the transitive/link checks cannot distinguish our code from the stdlib; run with Go 1.25+ (CI uses 1.27.x)."
	exit 1
fi

# The shipped packages are everything in the module except the build-time
# generator, whose reflect use is permitted by VI.
module="$(go list -m)"
generator="$module/cmd/qi-json2-gen"
shipped_pkgs="$(go list ./... | grep -vxF "$generator" || true)"
if [ -z "$shipped_pkgs" ]; then
	echo "::error title=forbidden-imports::could not enumerate the shipped packages with 'go list ./...'."
	fail=1
fi

while IFS= read -r pkg; do
	[ -z "$pkg" ] && continue
	deps="$(go list -deps "$pkg")"
	if contains_line reflect "$deps"; then
		echo "::error title=forbidden-imports pkg=$pkg::$pkg transitively imports reflect, which constitution VI forbids in the shipped runtime."
		fail=1
	fi
done <<<"$shipped_pkgs"

# --- (3) link-time symbols ----------------------------------------------------

link_bin="$(mktemp "${TMPDIR:-/tmp}/qi-json2-linkcheck.XXXXXX")"
trap 'rm -f "$link_bin"' EXIT

if go build -o "$link_bin" ./scripts/linkcheck/main.go; then
	nm_out="$(go tool nm "$link_bin" | grep -E 'reflect\.' || true)"
	if [ -n "$nm_out" ]; then
		echo "::error title=forbidden-imports linkcheck::the shipped runtime retains reflect.* symbols, so reflection is linked into the runtime (constitution VI)."
		printf '%s\n' "$nm_out" | awk 'NR <= 5 { print }'
		fail=1
	fi
else
	echo "::error title=forbidden-imports linkcheck::could not build scripts/linkcheck to inspect the runtime's linked symbols."
	fail=1
fi

# --- allowlist staleness ------------------------------------------------------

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
	echo "import boundary OK: no direct or transitive forbidden imports and no linked reflect symbols."
fi
exit "$fail"
