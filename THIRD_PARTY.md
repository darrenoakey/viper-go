# Third-party sources and licences

`provenance/files.tsv` gives the licence and origin of every source file. This page explains the ones that are not simply Viper code under the MPL 2.0. Licence texts are in `licenses/`, except where noted.

## Viper

Silver, Silicon and ViperServer are copyright ETH Zurich and licensed under the [Mozilla Public License 2.0](LICENSE). Translated files keep the licence notice and copyright line of the Scala file. Ten Scala files have no notice. The licence of their repository, also MPL 2.0, covers them and their Go files.

Exceptions inside those repositories:

| Files | Licence | Origin |
|---|---|---|
| `silicon/resources/dafny_axioms/*` | Microsoft Public License, text in that directory | Copied unchanged from Silicon; from Dafny, copyright Microsoft |
| `server/utility_apache_socket.go` | Apache 2.0, with `licenses/apache-camel-NOTICE.txt` | ViperServer; from Apache Camel |
| `server/utility_ibm_socket.go` | EPL 2.0 | ViperServer; copyright IBM Corporation and others |

Upstream comments credit some code to other places, and the Go files repeat those credits:

| Files | Credited source |
|---|---|
| `silver/utility_paths.go`, `silver/logger_viper_logger.go`, `silver/ast_utility_expressions.go`, `silicon/common_collections_package.go`, `silicon/state_terms.go`, `server/utility_apache_socket.go`, `server/utility_ibm_socket.go` | Stack Overflow answers |
| `silver/ast_pretty_pretty_printer.go` | Blog post by Rich Dougherty; "Stackless Scala with Free Monads" by Runar Oli Bjarnason |
| `silicon/common_collections_immutable_multi_map.go` | Xebia blog post |
| `silicon/common_config_package.go` | sambarrow.com |
| `silicon/utils.go` | Gatling |
| `server/utility_ibm_socket.go` | Apache Camel, Eclipse JDT and a gist by Michael Vorburger |

We rely on the licences under which the Viper project published these files. We have not cleared the credited sources separately.

## Libraries in `deps`

These packages replace JVM libraries. No library archive is included.

| Package | Origin | Licence | Text |
|---|---|---|---|
| `akkahttp` | akka-http 10.2.1, spray-json 1.3.6 | Apache 2.0 | `Apache-2.0.txt` |
| `fastparse` | fastparse 2.2.2 | MIT | `fastparse-MIT.txt` |
| `liftjson` | lift-json 3.5.0 | Apache 2.0 | `Apache-2.0.txt` |
| `lsp4j` | LSP4J 0.20.1 | EPL 2.0 or BSD 3-Clause (EDL 1.0) | `lsp4j-EPL-2.0-and-EDL-1.0.txt` |
| `lsp4j/data.go` (Iterable format) | Xbase lib 2.28.0, `ToStringBuilder.java` SHA-256 `6e3c4d539a3be4019050becc873400a88665b833e1a5d752c085536fc5df7d67` | EPL 2.0 | `EPL-2.0.txt` |
| `lsp4j/reader.go`, part of `lsp4j/codec.go` | Gson 2.10.1 | Apache 2.0 | `Apache-2.0.txt` |
| `scallop` | Scallop 4.0.4 | MIT | `scallop-MIT.txt` |
| `z3` | Java API of Z3 4.16.0 | MIT | `z3-MIT.txt` |
| `jgrapht/jgrapht.go` | JGraphT 1.5.0 | EPL 2.0 (also offered under LGPL 2.1 or later) | `EPL-2.0.txt` |
| `logging/appender_*.go`, `logging/status*.go`, part of `logging/logging.go` | Logback 1.2.3 | EPL 1.0 (also offered under LGPL 2.1) | `EPL-1.0.txt` |

Two server files are of the same kind: `server/vsi_source_queue.go`, from Akka Streams 2.6.10, and `server/core/actor.go`, from Akka Actor 2.6.10, both Apache 2.0.

The `rt/unix_path_norm.go` source translates the lexical default [OpenJDK 11 UnixPath](https://github.com/openjdk/jdk/blob/jdk-11%2B28/src/java.base/unix/classes/sun/nio/fs/UnixPath.java) name-offset/normalization/parent/filename/raw resolve and UnixFileSystem String constructor subset, tag `jdk-11+28`, under GPL version 2 only with the Classpath exception. See `licenses/openjdk-11-GPL2-Classpath.txt`.

The `rt/zip_metadata_index.go` source translates the read-only Exists/IsDirectory/IsFile inode metadata subset of [OpenJDK 11 ZipFileSystem](https://github.com/openjdk/jdk/blob/jdk-11%2B28/src/jdk.zipfs/share/classes/jdk/nio/zipfs/ZipFileSystem.java), tag `jdk-11+28`, under GPL version 2 only with the Classpath exception. See `licenses/openjdk-11-GPL2-Classpath.txt`.

The `rt/zip_path_norm.go` source translates the UTF-8 ZIP path construction, resolve, absolute-path, filename, parent, dot-resolution and signed byte-hash subset of OpenJDK 11 ZipPath/ZipCoder and Arrays.hashCode, tag `jdk-11+28`, under GPL version 2 only with the Classpath exception. See `licenses/openjdk-11-GPL2-Classpath.txt`.

The `rt/zip_provider_uri.go` source translates the raw and decoded URI component subset of [OpenJDK 11 ZipFileSystemProvider](https://github.com/openjdk/jdk/blob/jdk-11%2B28/src/jdk.zipfs/share/classes/jdk/nio/zipfs/ZipFileSystemProvider.java) URI, and the validation and raw-byte constructor subset of [UnixUriUtils](https://github.com/openjdk/jdk/blob/jdk-11%2B28/src/java.base/unix/classes/sun/nio/fs/UnixUriUtils.java), tag `jdk-11+28`, under the same GPL version 2 only with the Classpath exception.

The `server/frontends_lsp_jar_uri.go` source translates the ZIP location URI construction subset of [OpenJDK 11 ZipPath](https://github.com/openjdk/jdk/blob/jdk-11%2B28/src/jdk.zipfs/share/classes/jdk/nio/zipfs/ZipPath.java) and [URI](https://github.com/openjdk/jdk/blob/jdk-11%2B28/src/java.base/share/classes/java/net/URI.java), tag `jdk-11+28`, under GPL version 2 only with the Classpath exception. See `licenses/openjdk-11-GPL2-Classpath.txt`.

These are ports or bindings of the parts Viper uses, changed from the originals. `pool` and the rest of `jgrapht` and `logging` are this project's own code under the MPL 2.0, written for the behaviour Viper needs from Commons Pool, the Java standard library and Logback, not translated from their source.

## The package `rt`

`rt/scala_*.go` is ported from the Scala 2.13.18 standard library, copyright EPFL and Lightbend, Inc. dba Akka, under the Apache License 2.0; see `licenses/Apache-2.0.txt` and `licenses/scala-NOTICE.txt`. It reproduces the hash codes and the iteration order of Scala's collections. The other files are this project's own code under the MPL 2.0.

## Needed but not included

* [Z3](https://github.com/Z3Prover/z3) 4.16.0, MIT licence, copyright Microsoft Corporation. You install the official build yourself. This port does not change it.
* [Boogie](https://github.com/boogie-org/boogie) is what upstream Carbon uses. Neither is ported or needed here.
