#!/bin/sh
# Runs the lines Rootwell's page gives, against what Rootwell has published.
#
#   sh scripts/try-rootwell-lines.sh <Rootwell's docs/install.md> <release>
#
# They are read from Rootwell's guide at that release, which a test holds the
# page to, letter by letter. They run as a reader pastes them: each line whether
# or not the one before it worked, in a home folder of their own. The last one,
# "sudo sh install.sh", is left out: what the others have to do is over then, and
# the two files root would be handed lie there, checked.
#
# It ends with 0 when the signature was good, by the key the page names, both
# files matched the signed list, and nothing else was left behind.
set -eu
[ "$#" = 2 ] || { echo "usage: $0 <install.md> <release>" >&2; exit 2; }
guide=$1
release=$2
key=SHA256:ut6bginhZ4lZINMSXNDv3vJ6fyvmDHhtnoBJH0/Nr9Y
tmp=$(mktemp -d)
trap 'rm -rf "${tmp}"' EXIT
fail() {
	echo "Rootwell's lines: $1" >&2
	exit 1
}

awk 'index($0, "<!-- scripts/install-lines-test.sh runs these lines as they are here. -->") == 1 { m = 1; next }
	m == 1 && /^```sh$/ { m = 2; next }
	m == 2 && /^```$/ { exit }
	m == 2 { print }' "${guide}" >"${tmp}/all"
[ "$(head -n 1 "${tmp}/all")" = "V=${release}" ] || fail "they do not begin with V=${release}"
# As it is written there, with nothing filled in.
# shellcheck disable=SC2016
[ "$(tail -n 1 "${tmp}/all")" = 'sudo sh install.sh --version="${V}"' ] || fail 'the last one is not the one that installs'
sed '$d' "${tmp}/all" >"${tmp}/lines"
if grep -q sudo "${tmp}/lines"; then fail 'one before the last asks for root'; fi

mkdir "${tmp}/home"
HOME="${tmp}/home" bash "${tmp}/lines" >"${tmp}/said" 2>&1 || true
cat "${tmp}/said"

for line in "Good \"rootwell-release@denyfirst.dev\" signature for releases@denyfirst.dev with ED25519 key ${key}" \
	'docker-compose.yml: OK' 'install.sh: OK'; do
	grep -qxF "${line}" "${tmp}/said" || fail "they did not print: ${line}"
done
if grep -q STOP "${tmp}/said"; then fail 'they printed STOP'; fi
[ "$(cd "${tmp}/home" && find . -type f | sort | tr '\n' ' ')" = "./rootwell-${release}/docker-compose.yml ./rootwell-${release}/install.sh " ] ||
	fail 'they left something else than the two files'
echo "Rootwell ${release}: the page's lines downloaded it, and it is signed and whole."
