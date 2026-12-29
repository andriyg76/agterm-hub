#!/bin/sh
# installs the driver and the WebKit of the page tests where playwright-go looks for them.
#
# the hosts playwright-go v0.5700.1 downloads its driver from do not have it any more, so this one is put together from
# the same package at npm and a node of its own: under node 26 this version never ends unpacking a browser.
set -eu

version=1.57.0
package=8d2942f575e1b772bae8bd2c4d71f9055bf6581bc79d7001b2b277335b89ef2a
node=v24.19.0

case "$(uname -s)-$(uname -m)" in
Darwin-arm64) system=darwin-arm64 sum=8294b7aa9b03997481c06babf1e8b270c859358f27da57a11509afe537ac381d ;;
Darwin-x86_64) system=darwin-x64 sum=d1b5e999db158c62fe8f7267a4476b035d8bd93b1a605bac24a3f0dd166e3316 ;;
Linux-aarch64) system=linux-arm64 sum=d28c8a5bf0a808f0ed434a1dce8c54ae98f0371c0bd86ac58abc613f73e6643f ;;
Linux-x86_64) system=linux-x64 sum=f625d97cd707df4ff96254916fbc5ff014f09c09effe5a1e0ca8f6d41a8789d4 ;;
*) echo "there is no driver for $(uname -s) on $(uname -m)" >&2 && exit 1 ;;
esac
cache="${XDG_CACHE_HOME:-$HOME/.cache}"
[ "$(uname -s)" = Darwin ] && cache="$HOME/Library/Caches"
driver="$cache/ms-playwright-go/$version"
mkdir -p "$driver"
parts="$(mktemp -d "$driver/parts-XXXXXX")"
trap 'rm -rf "$parts"' EXIT

# fetch URL SHA256 puts an archive into the folder of the parts and unpacks it there
fetch() {
    curl -fsSL -o "$parts/archive" "$1"
    got="$(openssl dgst -sha256 -r "$parts/archive" | cut -d ' ' -f 1)"
    [ "$got" = "$2" ] || { echo "$1 has another checksum: $got" >&2 && exit 1; }
    tar -xzf "$parts/archive" -C "$parts"
}

if [ ! -f "$driver/package/cli.js" ]; then
    fetch "https://registry.npmjs.org/playwright-core/-/playwright-core-$version.tgz" "$package"
    mv "$parts/package" "$driver/package"
fi
if [ ! -x "$driver/node" ]; then
    fetch "https://nodejs.org/dist/$node/node-$node-$system.tar.gz" "$sum"
    mv "$parts/node-$node-$system/bin/node" "$driver/node"
fi

# without the first one this would remove the browsers of other versions of playwright
PLAYWRIGHT_SKIP_BROWSER_GC=1 "$driver/node" "$driver/package/cli.js" install "$@" webkit
