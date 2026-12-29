#!/bin/bash
# Download the official Z3 4.16.0 release for this platform, check its SHA-256 and unpack it into DIR/z3.
set -euo pipefail
dir=${1:?usage: tools/get_z3.sh DIR}
case "$(uname -s)-$(uname -m)" in
    Linux-x86_64)  name=z3-4.16.0-x64-glibc-2.39     sum=7288c49a5bd6dbafd7b0b0d1f65956b91672da24b08f09242919af159be3418e ;;
    Linux-aarch64) name=z3-4.16.0-arm64-glibc-2.38   sum=87fcd963d3eecb0f12cf1c3ef0ad74e84a3a7bd3caed5d94445645ef94ae6274 ;;
    Darwin-arm64)  name=z3-4.16.0-arm64-osx-15.7.3   sum=41828fa07d5cb77bfaee326e8e6dac074f26329c09c633f9e66012bb917cf8ae ;;
    Darwin-x86_64) name=z3-4.16.0-x64-osx-15.7.3     sum=d95519c4f3ed9393bb5f996e514c8f177bb148989bdfc32e95587f0307c4e7b0 ;;
    *) echo "no Z3 release is pinned for this platform" >&2; exit 1 ;;
esac
mkdir -p "$dir"
curl --fail --location --silent --show-error --retry 3 -o "$dir/$name.zip" \
    "https://github.com/Z3Prover/z3/releases/download/z3-4.16.0/$name.zip"
if command -v sha256sum >/dev/null; then check=(sha256sum); else check=(shasum -a 256); fi
echo "$sum  $dir/$name.zip" | "${check[@]}" -c -
unzip -q "$dir/$name.zip" -d "$dir"
mv "$dir/$name" "$dir/z3"
