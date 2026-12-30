#!/bin/sh
# Writes the Homebrew formula of a release to dist/roomplan.rb, with the checksums of dist/checksums.txt.
set -eu
cd "$(dirname "$0")/.."

version=${1#v}
if ! echo "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$'; then
  echo "\"$version\" is not a release version such as 0.1.0. The commit of a release has a tag, and no file has a change." >&2
  exit 1
fi

checksum() {
  awk -v file="$1" '$2 == file { print $1; found = 1 } END { exit !found }' dist/checksums.txt
}
roomplan=$(checksum roomplan_darwin_arm64.tar.gz)
roomplan_web=$(checksum roomplan_web_darwin_arm64.tar.gz)

sed -e "s/@VERSION@/$version/" -e "s/@SHA256_ROOMPLAN@/$roomplan/" -e "s/@SHA256_ROOMPLAN_WEB@/$roomplan_web/" \
  packaging/homebrew/roomplan.rb > dist/roomplan.rb
echo "Wrote dist/roomplan.rb for version $version"
