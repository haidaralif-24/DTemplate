#!/bin/sh
# Keep execution at the end so an interrupted curl stream cannot start installation.
set -eu

fail() {
    printf 'dtemplate: %s\n' "$*" >&2
    exit 1
}

download() {
    curl -q -fsSL --proto '=https' --proto-redir '=https' --retry 2 \
        -o "$stage/$1" "$base/$1" || fail "Could not download $1"
}

release() {
    version=1.0.1
    base="https://github.com/haidaralif-24/DTemplate/releases/download/v$version"
    case $(uname -s) in
        Darwin) os=darwin ;;
        Linux) os=linux ;;
        *) fail "Supported operating systems are macOS and Linux" ;;
    esac
    case $(uname -m) in
        arm64|aarch64) arch=arm64 ;;
        x86_64|amd64) arch=amd64 ;;
        *) fail "Unsupported CPU. Try --source from a checkout." ;;
    esac
    archive="dtemplate-$version-$os-$arch.tar.gz"
    download SHA256SUMS
    download "$archive"
    expected=$(awk -v file="$archive" '$2 == file {print $1}' "$stage/SHA256SUMS")
    if command -v sha256sum >/dev/null 2>&1; then
        actual=$(sha256sum < "$stage/$archive")
    elif command -v shasum >/dev/null 2>&1; then
        actual=$(shasum -a 256 < "$stage/$archive")
    else
        fail "Install sha256sum or shasum to verify the archive"
    fi
    [ "${actual%% *}" = "$expected" ] || fail "SHA-256 mismatch for $archive"
    tar -xOzf "$stage/$archive" dtemplate > "$stage/dtemplate" || fail "Cannot extract dtemplate"
}

main() {
    source_build=no
    bin_dir=
    while [ "$#" -gt 0 ]; do
        case $1 in
            --source) source_build=yes ;;
            --bin-dir)
                [ "$#" -ge 2 ] && [ -n "$2" ] || fail "Expected a directory after --bin-dir"
                bin_dir=$2
                shift ;;
            -h|--help)
                echo 'Usage: sh install.sh [--source] [--bin-dir DIR]'
                echo 'Download the verified release or build this checkout with --source.'
                echo 'Default directory: $HOME/.local/bin'
                return ;;
            *) fail "Unknown option $1. Use --help for usage." ;;
        esac
        shift
    done
    bin_dir=${bin_dir:-"${HOME:?Set HOME or use --bin-dir}/.local/bin"}
    case $bin_dir in /*) ;; *) bin_dir="$PWD/$bin_dir" ;; esac
    dest="$bin_dir/dtemplate"
    if [ -e "$dest" ] || [ -L "$dest" ]; then
        fail "$dest already exists. Choose another --bin-dir."
    fi
    mkdir -p "$bin_dir"
    stage=$(mktemp -d "$bin_dir/.dtemplate.XXXXXXXX")
    trap 'rm -rf "$stage"' EXIT
    trap 'exit 1' HUP INT TERM
    if [ "$source_build" = yes ]; then
        command -v go >/dev/null 2>&1 || fail "Building from source requires Go 1.25 or newer"
        (
            CDPATH='' cd "$(dirname "$0")"
            [ -f go.mod ] && [ -d cmd/dtemplate ] || fail "Run sh install.sh --source from a DTemplate checkout"
            GOWORK=off go build -mod=readonly -trimpath -o "$stage/dtemplate" ./cmd/dtemplate
        )
    else
        release
    fi
    [ -s "$stage/dtemplate" ] || fail "Empty executable"
    chmod 755 "$stage/dtemplate"
    # Publish the complete file atomically without replacing a concurrent install.
    ln "$stage/dtemplate" "$bin_dir/" || fail "Cannot create $dest"
    printf 'Installed %s\n' "$dest"
    case :$PATH: in
        *:"$bin_dir":*) ;;
        *) printf 'Add %s to PATH to run dtemplate by name.\n' "$bin_dir" ;;
    esac
}

main "$@"
