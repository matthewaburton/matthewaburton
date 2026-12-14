#!/usr/bin/env bash
# Fails if the compiler fuses a multiply with an add or a subtract anywhere in this
# module's code, on a CPU that has such an instruction. A fused multiply-add rounds
# once instead of twice, so it would make the images depend on the CPU; Pinax's draw
# package explains the rule, which this module's code keeps too.
#
# It builds every package in the module for darwin/arm64 and for amd64 with
# GOAMD64=v3, with the compiler's assembly listing (-gcflags=-S), and looks for fused
# instructions in it. The listing holds every function compiled, not only those a
# program links, and code inlined from one package into another is listed at its own
# source line. The go command replays a cached listing, so a second run is quick.
#
# It checks only this module's code. Go's own math package fuses inside Sin, Cos, and
# Hypot on those CPUs, which no conversion here can reach; the profile check that CI
# runs on arm64 catches it if it ever changes a byte.
set -euo pipefail
cd "$(dirname "$0")/.."
module=$(go list -m)

failed=0
check() {
    local name=$1 pattern=$2
    shift 2
    local listing
    if ! listing=$(env "$@" CGO_ENABLED=0 go build -gcflags="$module/...=-S" ./... 2>&1); then
        # Show the build's errors without the listing.
        env "$@" CGO_ENABLED=0 go build ./... || true
        echo "FAIL the build for $name failed"
        exit 1
    fi
    local sites
    sites=$(printf '%s\n' "$listing" | grep -E "\)[[:space:]]+$pattern\b" |
        sed -E 's/^[^(]*\(([^)]*)\)[[:space:]]+([A-Z0-9]+).*$/\1 \2/' | sed "s|^$PWD/||" |
        sort -u) || true
    if [ -n "$sites" ]; then
        echo "FAIL fused instructions, built for $name; write float64(y*z) where each product is computed:"
        printf '%s\n' "$sites" | sed 's/^/    /'
        failed=1
    fi
}

check darwin/arm64 'F(N)?M(ADD|SUB)[SD]' GOOS=darwin GOARCH=arm64
check 'amd64 v3' 'VF(N)?M(ADD|SUB)[0-9]+[SP][SD]' GOOS=linux GOARCH=amd64 GOAMD64=v3

if [ $failed -ne 0 ]; then
    exit 1
fi
echo "ok   no fused instruction in $module, built for darwin/arm64 and amd64 v3"
