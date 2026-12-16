# Use a downloaded Go toolchain even when the Homebrew symlink is missing.
export CGO_ENABLED=0
if [[ -z "${GO:-}" ]]; then
    cached="$HOME/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.3.darwin-$(uname -m)/bin/go"
    if [[ -x "$cached" ]]; then
        GO="$cached"
    else
        GO=go
    fi
fi
