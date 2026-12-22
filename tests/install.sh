#!/bin/sh
# Offline integration checks. Run from the repository root.
set -eu
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/mock" "$work/home" "$work/release"
export FIXTURE="$work/release"
cat > "$work/mock/curl" <<'MOCK'
#!/bin/sh
set -eu
while [ "$1" != -o ]; do shift; done
test "$3" = "https://github.com/haidaralif-24/DTemplate/releases/download/v1.0.0/${3##*/}"
cp "$FIXTURE/${3##*/}" "$2"
MOCK
chmod +x "$work/mock/curl"
cd "$work"
GOPROXY=off sh "$root/install.sh" --source --bin-dir 'source bin'
"source bin/dtemplate" version --json --non-interactive | grep -q '"success": true'
export PATH="$work/mock:$PATH" HOME="$work/home"
for target in darwin-arm64 darwin-amd64 linux-arm64 linux-amd64; do
    tar -czf "release/dtemplate-1.0.0-$target.tar.gz" -C 'source bin' dtemplate
done
(cd release && if command -v sha256sum >/dev/null; then sha256sum *.tar.gz; else shasum -a 256 *.tar.gz; fi) > release/SHA256SUMS
sh -s < "$root/install.sh"
cmp 'source bin/dtemplate' "$HOME/.local/bin/dtemplate"
if sh "$root/install.sh" 2>/dev/null; then exit 1; fi
ln -s missing dtemplate
if sh "$root/install.sh" --bin-dir . 2>/dev/null; then exit 1; fi
test -L dtemplate && test ! -e missing
sed 's/^[0-9a-f]*/bad/' release/SHA256SUMS > bad
mv bad release/SHA256SUMS
if sh "$root/install.sh" --bin-dir rejected 2> error; then exit 1; fi
grep -q 'SHA-256 mismatch' error
test -z "$(ls -A rejected)"
echo 'Installer checks passed'
