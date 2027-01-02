/*
 * Copyright (c) 2009, 2014, Oracle and/or its affiliates. All rights reserved.
 * Copyright (c) 2000, 2017, Oracle and/or its affiliates. All rights reserved.
 * Copyright (c) 2008, 2013, Oracle and/or its affiliates. All rights reserved.
 * Copyright (c) 2008, 2015, Oracle and/or its affiliates. All rights reserved.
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
// Go port of the ZipFileSystemProvider URI component, URI.decode and
// UnixUriUtils.fromUri validation subset
// from OpenJDK jdk-11+28, changed from the originals 2027-01-01.

package rt

import (
	"net/url"
	"strings"
)

// The caller supplies the spelling after the jar scheme delimiter. A raw
// fragment separator is outside getRawSchemeSpecificPart. Escaped '#' is not.
func zipRawSchemeSpecificPart(afterScheme string) string {
	part, _, _ := strings.Cut(afterScheme, "#")
	return part
}

// uriToPath selects the archive using the first literal "!/" in the RAW
// scheme-specific part. A standalone '!' in a filename is not a delimiter.
func zipRawArchiveURI(rawPart string) string {
	archive, _, _ := strings.Cut(rawPart, "!/")
	return archive
}

// URI.getSchemeSpecificPart decodes consecutive percent octets as UTF-8
// (replacement on malformed input), but preserves percent octets within raw
// square brackets. This is distinct from uriToPath's raw archive split.
// The input is the raw component spelling of an already legal URI. Invalid
// Go URI escape spellings are refused rather than interpreted as bytes.
func zipDecodeSchemeSpecificPart(rawPart string) (string, error) {
	if _, err := url.PathUnescape(rawPart); err != nil {
		return "", err
	}
	var out strings.Builder
	betweenBrackets := false
	for i := 0; i < len(rawPart); {
		c := rawPart[i]
		if c == '[' {
			betweenBrackets = true
		} else if betweenBrackets && c == ']' {
			betweenBrackets = false
		}
		if c != '%' || betweenBrackets {
			out.WriteByte(c)
			i++
			continue
		}
		start := i
		for i < len(rawPart) && rawPart[i] == '%' {
			i += 3 // validation above establishes a whole triplet
		}
		decoded, err := url.PathUnescape(rawPart[start:i])
		if err != nil {
			return "", err
		}
		out.WriteString(DecodeUTF8([]byte(decoded)))
	}
	return out.String(), nil
}

// getPath selects the entry using the first "!/" in the DECODED scheme-
// specific part; preserve its leading slash. This lexical source prerequisite
// is not yet a Paths.get route: the provider's real-path identity and exact
// owner registry lookup must be translated independently before wiring it.
func zipDecodedEntry(rawPart string) (entry string, present bool, err error) {
	decoded, err := zipDecodeSchemeSpecificPart(rawPart)
	if err != nil {
		return "", false, err
	}
	sep := strings.Index(decoded, "!/")
	if sep < 0 {
		return "", false, nil
	}
	return decoded[sep+1:], true, nil
}

// DefaultFilePathFromURI follows the supported default Unix file-provider
// validation used by resource Paths.get(file URI) and by the ZIP provider's
// nested archive URI. An authority, query, or opaque file component is not
// a local pathname. The current valid Unix encoding representation and the
// ZIP provider's real-path registry identity remain separate prerequisites.
func DefaultFilePathFromURI(rawFileURI string) *Path {
	u, err := url.Parse(rawFileURI)
	if err != nil {
		panic(NewIllegalArgumentException(err.Error()))
	}
	if u.Scheme == "" {
		panic(NewIllegalArgumentException("URI is not absolute"))
	}
	if !strings.EqualFold(u.Scheme, "file") {
		panic(NewThrowableOf("java.nio.file.FileSystemNotFoundException", "Provider \""+u.Scheme+"\" not installed"))
	}
	if u.Opaque != "" {
		panic(NewIllegalArgumentException("URI is not hierarchical"))
	}
	if u.Host != "" || u.User != nil {
		panic(NewIllegalArgumentException("URI has an authority component"))
	}
	if strings.Contains(rawFileURI, "#") {
		panic(NewIllegalArgumentException("URI has a fragment component"))
	}
	if u.RawQuery != "" || u.ForceQuery {
		panic(NewIllegalArgumentException("URI has a query component"))
	}
	if u.Path == "" {
		panic(NewIllegalArgumentException("URI path component is empty"))
	}
	if strings.ContainsRune(u.Path, 0) {
		panic(NewIllegalArgumentException("Nul character not allowed"))
	}
	// UnixUriUtils.fromUri uses a raw-byte UnixPath constructor only for
	// the exact lowercase file:/// spelling. It removes one literal final
	// slash before decoding, and does not normalize the resulting bytes.
	// In the valid ASCII raw component this preserves repeated or escaped
	// separators and a final percent-encoded '/' exactly. Non-ASCII raw
	// URI characters and the legacy File(uri) encoding route remain the
	// existing native representation rather than claiming JNU parity.
	if strings.HasPrefix(rawFileURI, "file:///") {
		rawPath := rawFileURI[len("file://"):]
		ascii := true
		for i := 0; i < len(rawPath); i++ {
			if rawPath[i] >= 0x80 {
				ascii = false
				break
			}
		}
		if ascii {
			if len(rawPath) > 1 && rawPath[len(rawPath)-1] == '/' {
				rawPath = rawPath[:len(rawPath)-1]
			}
			bytes, decodeErr := url.PathUnescape(rawPath)
			if decodeErr != nil {
				panic(NewIllegalArgumentException(decodeErr.Error()))
			}
			return &Path{p: bytes}
		}
	}
	return NewPath(u.Path)
}
