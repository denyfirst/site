#!/bin/sh
# Runs the lines of docs/verify.md as a reader pastes them: each line runs
# whether or not the one before it worked. The releases are made here, served
# from this machine instead of GitHub, and signed with a throwaway key in
# place of denyfirst's; nothing else in the lines changes.
#
#   sh scripts/verify-lines-test.sh
#
# A good release prints VERIFIED and keeps the binary. Each of these prints
# STOP and removes it, so the reader is left nothing to run:
#   a list signed in "file", the namespace every product shared until v0.2.8;
#   a list signed in another product's namespace;
#   a list signed by another key, and no signature at all;
#   another product's list, signed in this site's namespace, beside a planted
#   binary;
#   a list that names only a file the lines write themselves;
#   a list that names the binary only inside a longer name;
#   a list that names it twice;
#   another release's list;
#   a binary changed after its list was signed.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "${tmp}"' EXIT
fail() {
	printf 'verify lines: %s\n' "$1" >&2
	exit 1
}

# The lines: the sh block after the marker in verify.md.
awk '/^<!-- scripts\/verify-lines-test\.sh runs these lines/ { m = 1; next }
	m == 1 && /^```sh$/ { m = 2; next }
	m == 2 && /^```$/ { exit }
	m == 2 { print }' "${root}/docs/verify.md" >"${tmp}/lines"
[ -s "${tmp}/lines" ] || fail 'verify.md has no lines after the marker'
once() {
	[ "$(grep -cF -- "$1" "${tmp}/lines")" = 1 ] || fail "verify.md's lines do not hold this once: $1"
}
key=$(awk '$1 == "releases@denyfirst.dev" { print $3, $4 }' "${root}/.allowed_signers")
[ -n "${key}" ] || fail '.allowed_signers holds no release key'
once "echo 'releases@denyfirst.dev namespaces=\"site-release@denyfirst.dev\" ${key}' > allowed_signers"
once 'V=vX.Y.Z'
once 'https://github.com/denyfirst/site/releases/download/${V}/'
once '-n site-release@denyfirst.dev'

ssh-keygen -q -t ed25519 -N '' -C test -f "${tmp}/key"
ssh-keygen -q -t ed25519 -N '' -C other -f "${tmp}/other"
test_key=$(cut -d' ' -f1,2 "${tmp}/key.pub")
V=v9.9.9
bin="denyfirstd_${V}_linux_amd64"

# make <dir>: a release as build.sh and release.ps1 leave it, signed with the
# throwaway key in this site's namespace. <dir> is <case>/served/<V>, where
# the lines' address leads.
make() {
	mkdir -p "$1"
	head -c 4096 /dev/urandom >"$1/${bin}"
	printf 'commit 0000000\n' >"$1/BUILD"
	(cd "$1" && sha256sum "${bin}" BUILD >SHA256SUMS)
	sign "$1" key site-release@denyfirst.dev
}
# sign <dir> <key> <namespace>
sign() {
	rm -f "$1/SHA256SUMS.sig"
	ssh-keygen -q -Y sign -f "${tmp}/$2" -n "$3" "$1/SHA256SUMS" 2>/dev/null
}

# run <case> <want>: the lines against <case>'s served release, in an empty
# folder; <want> is VERIFIED or STOP.
run() {
	served="${tmp}/$1/served"
	work="${tmp}/$1/work"
	[ -d "${served}/${V}" ] || fail "$1: nothing is served"
	mkdir -p "${work}"
	sed -e "s|^V=vX\.Y\.Z\$|V=${V}|" \
		-e "s|https://github\.com/denyfirst/site/releases/download/|file://${served}/|" \
		-e "s|ssh-ed25519 ${key}|${test_key}|" \
		-e "s|${key}|${test_key}|" \
		"${tmp}/lines" >"${tmp}/$1/lines"
	grep -qF "${test_key}" "${tmp}/$1/lines" || fail "$1: the key line was not replaced"
	(cd "${work}" && sh "${tmp}/$1/lines") >"${tmp}/$1/out" 2>&1 || true
	case "$2" in
	VERIFIED)
		grep -qx "VERIFIED: ${bin}" "${tmp}/$1/out" && [ -f "${work}/${bin}" ] && ! grep -q STOP "${tmp}/$1/out" ||
			{ cat "${tmp}/$1/out" >&2; fail "$1: a good release did not verify"; }
		;;
	STOP)
		grep -q '^STOP: ' "${tmp}/$1/out" && [ ! -e "${work}/${bin}" ] && ! grep -q VERIFIED "${tmp}/$1/out" ||
			{ cat "${tmp}/$1/out" >&2; fail "$1: the lines did not stop and remove the binary"; }
		;;
	esac
	printf '%-28s %s\n' "$1" "$2"
}

make "${tmp}/good/served/${V}"
run good VERIFIED

make "${tmp}/shared-namespace/served/${V}"
sign "${tmp}/shared-namespace/served/${V}" key file
run shared-namespace STOP

make "${tmp}/other-product/served/${V}"
sign "${tmp}/other-product/served/${V}" key porch-release@denyfirst.dev
run other-product STOP

make "${tmp}/other-key/served/${V}"
sign "${tmp}/other-key/served/${V}" other site-release@denyfirst.dev
run other-key STOP

make "${tmp}/no-signature/served/${V}"
rm "${tmp}/no-signature/served/${V}/SHA256SUMS.sig"
run no-signature STOP

d="${tmp}/foreign-list/served/${V}"
make "${d}"
printf '%064d  porchd_%s_linux_amd64\n%064d  docker-compose.yml\n' 1 "${V}" 2 >"${d}/SHA256SUMS"
sign "${d}" key site-release@denyfirst.dev
run foreign-list STOP

# A list that names only a file the lines make themselves, whose bytes anyone
# knows: sha256sum --ignore-missing checks that one and passes over the rest.
d="${tmp}/names-another-file/served/${V}"
make "${d}"
sum=$(printf 'releases@denyfirst.dev namespaces="site-release@denyfirst.dev" %s\n' "${test_key}" | sha256sum | cut -d' ' -f1)
printf '%s  allowed_signers\n' "${sum}" >"${d}/SHA256SUMS"
sign "${d}" key site-release@denyfirst.dev
run names-another-file STOP

d="${tmp}/longer-name/served/${V}"
make "${d}"
sum=$(cd "${d}" && sha256sum "${bin}" | cut -d' ' -f1)
printf '%s  %s.old\n%s  x%s\n' "${sum}" "${bin}" "${sum}" "${bin}" >"${d}/SHA256SUMS"
sign "${d}" key site-release@denyfirst.dev
run longer-name STOP

d="${tmp}/named-twice/served/${V}"
make "${d}"
(cd "${d}" && sha256sum "${bin}" "${bin}" >SHA256SUMS)
sign "${d}" key site-release@denyfirst.dev
run named-twice STOP

d="${tmp}/other-release/served/${V}"
make "${d}"
(cd "${d}" && sha256sum "${bin}" | sed "s/_${V}_/_v9.9.8_/" >SHA256SUMS)
sign "${d}" key site-release@denyfirst.dev
run other-release STOP

d="${tmp}/changed-binary/served/${V}"
make "${d}"
printf 'x' >>"${d}/${bin}"
run changed-binary STOP

echo 'verify lines: every case as it should be'
