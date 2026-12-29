#!/bin/bash
# Build silicon and cfgtest and run the two upstream fixtures through both Z3 routes.
# usage: tools/build_and_test.sh Z3_DIR SILVER_CHECKOUT OUT_DIR
# SILVER_CHECKOUT is a checkout of viperproject/silver at the commit in upstream/baseline.json.
set -euo pipefail
z3=$(cd "${1:?}" && pwd); silver=$(cd "${2:?}" && pwd); mkdir -p "${3:?}"; out=$(cd "$3" && pwd)
cd "$(dirname "$0")/.."
export CGO_ENABLED=1 CGO_CFLAGS="-I$z3/include" CGO_LDFLAGS="-L$z3/bin -Wl,-rpath,$z3/bin"
fixtures=$silver/src/test/resources/all/basic
fixture_hashes() {
    [[ $(git hash-object --no-filters "$fixtures/assert.vpr") == 4c758cfc57b56e4374c5f48fe88c4396f5fc5d34 ]]
    [[ $(git hash-object --no-filters "$fixtures/fold.vpr") == 6a76048c8ba0e2592d897511eb5e9d64e97928f9 ]]
}
fixture_hashes
pin=$(python3 -c 'import json; print(json.load(open("upstream/baseline.json"))["components"]["silver"]["commit"])')
[[ $(git -C "$silver" rev-parse HEAD) == "$pin" ]]

go build -o "$out/" ./cmd/silicon ./cmd/cfgtest
go test -c -o "$out/silicon.test" ./silicon
if [[ $(uname -s) == Darwin ]]; then
    # The release's library is named libz3.dylib without @rpath. Point our own binaries at the rpath.
    for binary in silicon cfgtest silicon.test; do
        install_name_tool -change libz3.dylib @rpath/libz3.dylib "$out/$binary"
        codesign --force --sign - "$out/$binary"
    done
    otool -L "$out/silicon" >"$out/libraries.txt"
else
    ldd "$out/silicon" >"$out/libraries.txt"
fi
cat "$out/libraries.txt"
if grep -iE 'jvm|libz3java' "$out/libraries.txt"; then echo "a JVM library is linked" >&2; exit 1; fi

cd "$out"
./silicon.test -test.v -test.run '^(TestDebug|TestReference)' -test.count=1

# Silicon's own test harness passes this name; the file only has to exist.
: >dummy-file-to-prevent-cli-parser-from-complaining-about-missing-file-name.silver
for prover in Z3 Z3-API; do
    echo "== $prover"
    ./silicon --prover "$prover" --z3Exe "$z3/bin/z3" --timeout 600 "$fixtures/assert.vpr"
    status=0
    ./silicon --prover "$prover" --z3Exe "$z3/bin/z3" --timeout 600 "$fixtures/fold.vpr" || status=$?
    [[ $status == 1 ]] || { echo "fold.vpr: exit status $status, expected 1" >&2; exit 1; }
    ./silicon.test -test.v -test.run '^TestUpstreamCoreFixtures$' -test.count=1 -test.timeout=1300s \
        -viper.fixture-root="$fixtures" -viper.z3-exe="$z3/bin/z3" -viper.prover="$prover" | tee "test-$prover.txt"
    grep -q '^--- PASS: TestUpstreamCoreFixtures ' "test-$prover.txt"
done

echo "== interactive debugger"
# Open failure 1, change the print configuration, then leave both menus.
# The verdict must be the same as without debugging.
status=0
printf '1\nc\nfalse\nfalse\n3\ntop\ntrue\nfalse\nq\nq\n' | ./silicon --enableDebugging --z3Exe "$z3/bin/z3" --timeout 60 "$fixtures/fold.vpr" >debugger.txt 2>&1 || status=$?
head -c 20000 debugger.txt
[[ $status == 1 ]] || { echo "debugger: exit status $status, expected 1" >&2; exit 1; }
grep -q 'Silicon found 3 errors' debugger.txt
grep -q 'Assertion r.f == 0 might not hold' debugger.txt
grep -q '^Assumptions: $' debugger.txt
# The order and number of prompts must match Silicon #1040.
sed -n 's/^Enter the new value for \(.*\):$/\1/p' debugger.txt >debugger-prompts.txt
diff -u - debugger-prompts.txt <<'EOF'
isPrintInternalEnabled
printInternalTermRepresentation
nChildrenToShow
printHierarchyLevel
printOldHeaps
isPrintAxiomsEnabled
EOF
if grep -iE 'panic|exception|goroutine|Unexpected error|Invalid input' debugger.txt; then echo "the debugger failed" >&2; exit 1; fi
fixture_hashes
echo "both fixtures pass through both Z3 routes; fixture files unchanged"
