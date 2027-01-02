/*
 * Copyright (c) 2009, 2017, Oracle and/or its affiliates. All rights reserved.
 * Copyright (c) 2000, 2017, Oracle and/or its affiliates. All rights reserved.
 * DO NOT ALTER OR REMOVE COPYRIGHT NOTICES OR THIS FILE HEADER.
 *
 * This code is free software; you can redistribute it and/or modify it
 * under the terms of the GNU General Public License version 2 only, as
 * published by the Free Software Foundation.  Oracle designates this
 * particular file as subject to the "Classpath" exception as provided
 * by Oracle in the LICENSE file that accompanied this code.
 *
 * This code is distributed in the hope that it will be useful, but WITHOUT
 * ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or
 * FITNESS FOR A PARTICULAR PURPOSE.  See the GNU General Public License
 * version 2 for more details (a copy is included in the LICENSE file that
 * accompanied this code).
 *
 * You should have received a copy of the GNU General Public License version
 * 2 along with this work; if not, write to the Free Software Foundation,
 * Inc., 51 Franklin St, Fifth Floor, Boston, MA 02110-1301 USA.
 *
 * Please contact Oracle, 500 Oracle Parkway, Redwood Shores, CA 94065 USA
 * or visit www.oracle.com if you need additional information or have any
 * questions.
 */
// SPDX-License-Identifier: GPL-2.0-only WITH Classpath-exception-2.0
// Go port of the ZipPath.toUri and URI opaque-part quoting subset from
// OpenJDK jdk-11+28, changed from the originals 2027-01-01.

package server

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/darrenoakey/viper-go/rt"
)

// ZipPath.toUri first decodes the archive's Unix file URI, then constructs
// new URI("jar", decodedArchiveURI + "!" + absoluteEntry, null). The ZIP
// entry is not a default-provider file and is not probed for a directory.
// This is the outbound location for the current valid UTF-8 resource paths;
// alternate JNU encodings, archive-provider identity/normalization and the
// inverse Paths.get(jar URI) boundary are separate prerequisites.
func commonJarPathToUri(archive *rt.Path, absoluteEntry string) string {
	archiveURI := commonUnixPathToUri(archive)
	// Our Unix URI producer emits only ASCII and escaped path bytes, not raw
	// bracket-delimited authority text. The ZipPath.decodeUri percent pass is
	// therefore a single unescape of these bytes, then UTF-8 decoding.
	decoded, err := url.PathUnescape(archiveURI)
	if err != nil {
		panic(rt.NewAssertionError("invalid encoded archive URI"))
	}
	if !utf8.ValidString(absoluteEntry) {
		panic(rt.NewAssertionError("invalid UTF-8 ZIP entry path"))
	}
	return "jar:" + commonQuoteJarOpaquePart(rt.DecodeUTF8([]byte(decoded))+"!"+absoluteEntry)
}

// new URI(scheme, opaquePart, fragment) quotes the opaque part with L_URIC
// and H_URIC. Unlike the Unix URI byte encoder, it preserves visible Unicode
// and permits URI reserved characters such as '?' and '['; raw '%' and '#'
// must be escaped. SpaceChar/ISOControl are UTF-8 percent encoded.
func commonQuoteJarOpaquePart(opaque string) string {
	var out strings.Builder
	out.Grow(len(opaque))
	for _, c := range opaque {
		if c < 0x80 {
			if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
				strings.ContainsRune("-_.!~*'();/?:@&=+$,[]", c) {
				out.WriteByte(byte(c))
			} else {
				fmt.Fprintf(&out, "%%%02X", byte(c))
			}
		} else if commonJavaCharIn(c, commonJavaSpaceChars[:]) || c >= 0x80 && c <= 0x9f {
			for _, b := range []byte(string(c)) {
				fmt.Fprintf(&out, "%%%02X", b)
			}
		} else {
			out.WriteRune(c)
		}
	}
	return out.String()
}
