# viper-go

An independent Go port of ETH Zurich's Viper verification infrastructure, built so [Gobra](https://github.com/viperproject/gobra) can verify Go programs without a JVM.

Gobra is the verifier for Go programs from the Viper project. Today it runs on the JVM, because Gobra and the Viper components below it are written in Scala. This repository translates those Viper components to Go: the Silver language and the Silicon verifier, with ViperServer in progress.

> **Work in progress.** Gobra does not run on this port yet, and nobody has checked Gobra end to end against it. The port can verify Viper programs, but only two upstream test programs have been checked so far. Do not rely on its verdicts. There are no releases.

This is not an ETH Zurich or Viper project release, and it is not affiliated with or endorsed by them. Viper and Gobra are the work of the [Programming Methodology Group](https://www.pm.inf.ethz.ch/) at ETH Zurich and their contributors. The official project is at [viper.ethz.ch](https://viper.ethz.ch). Please report problems with this port here, not to them.

## What works

| Part | State |
|---|---|
| Silver: parser, type checker, AST, plugins | Translated, builds |
| Silicon: symbolic execution verifier | Translated, builds, verifies the two programs below |
| ViperServer: HTTP and LSP server | Translated, **does not build**: it needs Carbon and the Alloy Analyzer, which have no Go version |
| Carbon: verifier based on [Boogie](https://github.com/boogie-org/boogie) | Not ported and not included |
| Gobra | Not included |

`cmd/silicon` and `cmd/cfgtest` contain no JVM code and load no JVM library.

### Tests

Continuous integration on Linux runs two programs from Silver's own test suite with stock Z3 4.16.0. They have also been run on macOS on Apple silicon. Each runs through both of Silicon's Z3 routes: the `z3` program (`--prover Z3`) and the Z3 library (`--prover Z3-API`).

| Program | Git blob | Expected and reported |
|---|---|---|
| `all/basic/assert.vpr` | `4c758cfc57b56e4374c5f48fe88c4396f5fc5d34` | verifies |
| `all/basic/fold.vpr` | `6a76048c8ba0e2592d897511eb5e9d64e97928f9` | 3 errors, at lines 18, 26 and 34 |

The programs come unchanged from the pinned Silver commit, and their hashes are checked before and after the run. The rest of the upstream suites, about 1,900 Viper programs in Silver and Silicon, has not been run. Expect differences from upstream until it has.

## Build and run

You need:

* Go 1.27 or later and a C compiler
* Linux on x86-64 or macOS on Apple silicon; other platforms are untested
* Z3 4.16.0 from the [Z3 project](https://github.com/Z3Prover/z3), as a native library and program. The port contains no solver.
* 16 GB of memory, because the `silicon` package is large; the first build takes several minutes

```sh
git clone https://github.com/darrenoakey/viper-go && cd viper-go
tools/get_z3.sh build/z3                # official release, checked by SHA-256
git clone https://github.com/viperproject/silver build/silver
git -C build/silver checkout 0fc31d20b3e1ed40fc0bc39680f97e594be1dc74
tools/build_and_test.sh build/z3/z3 build/silver build/out
build/out/silicon --z3Exe "$PWD/build/z3/z3/bin/z3" build/silver/src/test/resources/all/basic/assert.vpr
```

`go build ./...` fails, because `server` and `cmd/viperserver` do not build yet. Build `./cmd/silicon` and `./cmd/cfgtest`.

## Source

Each Go file names the Scala file it was translated from. The port follows these commits, which ViperServer selects through its submodules and which Gobra [`baa53cce`](https://github.com/viperproject/gobra/tree/baa53cceb32035d0edf36bad9f132a92a16d8d06) uses:

| Component | Commit |
|---|---|
| [ViperServer](https://github.com/viperproject/viperserver) | [`2fb14816d60ad3328f146231e63c17e950bfbd4c`](https://github.com/viperproject/viperserver/tree/2fb14816d60ad3328f146231e63c17e950bfbd4c) |
| [Silicon](https://github.com/viperproject/silicon) | [`f6a8ac73dcfdd3bf47bf8672d30bbeedee2f8f5f`](https://github.com/viperproject/silicon/tree/f6a8ac73dcfdd3bf47bf8672d30bbeedee2f8f5f) |
| [Silver](https://github.com/viperproject/silver) | [`0fc31d20b3e1ed40fc0bc39680f97e594be1dc74`](https://github.com/viperproject/silver/tree/0fc31d20b3e1ed40fc0bc39680f97e594be1dc74) |
| [Carbon](https://github.com/viperproject/carbon) (not ported) | [`2ae1a59b8fecfc4e5e0b263b7a2e79e34585ef63`](https://github.com/viperproject/carbon/tree/2ae1a59b8fecfc4e5e0b263b7a2e79e34585ef63) |

Files ported from a newer commit are listed in `provenance/ahead.tsv`; today that is one Silver file.

Upstream has moved on since then. A daily job reports the difference; [UPSTREAM.md](UPSTREAM.md) explains how changes get in.

* `silver`, `silicon`, `server`: the translated components, one package each
* `rt`: the Scala and Java standard library behaviour they need
* `deps`: Go versions of the JVM libraries they use, and the binding to Z3
* `provenance/files.tsv`: origin, licence and origin hash of every source file

## Licence

The port is under the Mozilla Public License 2.0, like the Viper sources it is translated from; see [LICENSE](LICENSE). Some files have other licences: Silicon's Dafny axioms (Ms-PL), two ViperServer files (Apache 2.0 and EPL 2.0) and several packages in `deps`. [THIRD_PARTY.md](THIRD_PARTY.md) lists them all.
