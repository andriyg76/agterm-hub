#!/bin/sh
# installs the driver and the WebKit of the page tests where playwright-go looks for them.
#
# the hosts playwright-go v0.5700.1 downloads its driver from do not have it any more, so this one is put together from
# the same package at npm and a node of its own: under node 26 this version never ends unpacking a browser.
set -eu

version=1.57.0
sha512="agTcKlMw/mjBWOnD6kFZttAAGHgi/Nw0CZ2o6JqWSbMlI219lAFLZZCyqByTsvVAJq5XA5H8cA6PrvBRpBWEuQ=="
node=v24.19.0

cache="$HOME/.cache"
system=linux
if [ "$(uname -s)" = Darwin ]; then
    cache="$HOME/Library/Caches"
    system=darwin
fi
case "$(uname -m)" in
arm64 | aarch64) system="$system-arm64" ;;
*) system="$system-x64" ;;
esac
driver="$cache/ms-playwright-go/$version"
archive="$driver/download.tgz"
mkdir -p "$driver"

if [ ! -f "$driver/package/cli.js" ]; then
    curl -fsSL -o "$archive" "https://registry.npmjs.org/playwright-core/-/playwright-core-$version.tgz"
    got="$(openssl dgst -sha512 -binary "$archive" | openssl base64 -A)"
    [ "$got" = "$sha512" ] || { echo "the package from npm has another checksum" >&2; exit 1; }
    tar -xzf "$archive" -C "$driver" package
    rm -f "$archive"
fi
if [ ! -x "$driver/node" ]; then
    curl -fsSL -o "$archive" "https://nodejs.org/dist/$node/node-$node-$system.tar.gz"
    tar -xzf "$archive" -C "$driver" --strip-components 2 "node-$node-$system/bin/node"
    rm -f "$archive"
fi

# without the first one this would remove the browsers of other versions of playwright
PLAYWRIGHT_SKIP_BROWSER_GC=1 "$driver/node" "$driver/package/cli.js" install "$@" webkit
