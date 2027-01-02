#!/usr/bin/env bash
# Refills the pinned SHA-256 of every component but the core (which cannot pin itself) in release-set.json and
# update.sh, from the published releases of the tags in release-set.json. Needs gh and python3.
# Edit tag and asset in release-set.json, then run: release/pin.sh
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

sha() { if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | awk '{print $1}'; }
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
python3 -I -c '
import json
for c in json.load(open("release/release-set.json"))["components"]:
    if c["key"] != "casaos":
        print(c["key"], c["repo"], c["tag"], c["asset"])
' >"$tmp/list"

# download everything before writing anything
while read -r key repo tag asset; do
    echo "$repo $tag $asset"
    gh release download "$tag" -R "craigmoyle/$repo" -p "$asset" -p "$asset.sha256" -D "$tmp/$key" </dev/null
    got=$(sha "$tmp/$key/$asset")
    [[ $got == "$(awk 'NR==1{print $1}' "$tmp/$key/$asset.sha256")" ]] || { echo "$asset does not match its published .sha256" >&2; exit 1; }
    echo "$key $got" >>"$tmp/pins"
done <"$tmp/list"

python3 -I - "$tmp/pins" <<'PY'
import json, re, sys

pins = dict(line.split() for line in open(sys.argv[1]))
with open("release/release-set.json") as f:
    release = json.load(f)
with open("update.sh") as f:
    script = f.read()
for c in release["components"]:
    if c["key"] not in pins:
        continue
    c["sha256"] = pins[c["key"]]
    line = "|".join([c["key"], c["repo"], c["tag"], c["asset"], c["sha256"]])
    script, n = re.subn(r'^    "%s\|.*"$' % re.escape(c["key"]), lambda _: '    "%s"' % line, script, flags=re.M)
    if n != 1:
        sys.exit("update.sh: no single COMPONENTS line for " + c["key"])
with open("release/release-set.json", "w") as f:
    f.write(json.dumps(release, indent=2) + "\n")
with open("update.sh", "w") as f:
    f.write(script)
PY
echo "Pins written to update.sh and release/release-set.json."
