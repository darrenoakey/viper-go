/*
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
// Go port of OpenJDK jdk-11+28 UnixPath initOffsets and normalize,
// changed from the original 2027-01-01.

package rt

import (
	"strings"
	"unicode/utf8"
)

var defaultUnixPathRoot = &Path{p: "/"}

// unixNameOffsets follows UnixPath.initOffsets for the represented path
// bytes: an empty path has one name at offset zero, a root has no names,
// and runs of separators are skipped when locating names. The name length
// below still uses neighboring offsets, so raw URI separator quirks remain.
func unixNameOffsets(path string) []int {
	if path == "" {
		return []int{0}
	}
	var offsets []int
	for index := 0; index < len(path); {
		if path[index] == '/' {
			index++
		} else {
			offsets = append(offsets, index)
			index++
			for index < len(path) && path[index] != '/' {
				index++
			}
		}
	}
	return offsets
}

// UnixPath.normalize is lexical, not toRealPath. Use the original ignore
// array and repeated parent-pair elimination. In particular, an unchanged
// byte sequence returns the original Path even with redundant separators
// that came from a raw file URI, and removed names retain exact byte lengths.
func (p *Path) unixNormalizePath() *Path {
	path := p.p
	offsets := unixNameOffsets(path)
	count := len(offsets)
	if count == 0 || path == "" {
		return p
	}
	ignore := make([]bool, count)
	size := make([]int, count)
	remaining := count
	hasDotDot := false
	absolute := p.IsAbsolute()

	for i, begin := range offsets {
		length := len(path) - begin
		if i != count-1 {
			length = offsets[i+1] - begin - 1
		}
		size[i] = length
		if path[begin] == '.' {
			if length == 1 {
				ignore[i] = true
				remaining--
			} else if path[begin+1] == '.' {
				hasDotDot = true
			}
		}
	}

	if hasDotDot {
		for {
			previousRemaining := remaining
			previousName := -1
			for i, begin := range offsets {
				if ignore[i] {
					continue
				}
				if size[i] != 2 || path[begin] != '.' || path[begin+1] != '.' {
					previousName = i
					continue
				}
				if previousName >= 0 {
					ignore[previousName] = true
					ignore[i] = true
					remaining -= 2
					previousName = -1
				} else if absolute {
					hasPrevious := false
					for j := 0; j < i; j++ {
						if !ignore[j] {
							hasPrevious = true
							break
						}
					}
					if !hasPrevious {
						ignore[i] = true
						remaining--
					}
				}
			}
			if previousRemaining <= remaining {
				break
			}
		}
	}

	if remaining == count {
		return p
	}
	if remaining == 0 {
		if absolute {
			return defaultUnixPathRoot
		}
		return &Path{p: ""}
	}
	length := remaining - 1
	if absolute {
		length++
	}
	for i := 0; i < count; i++ {
		if !ignore[i] {
			length += size[i]
		}
	}
	result := make([]byte, length)
	pos := 0
	if absolute {
		result[pos] = '/'
		pos++
	}
	for i, begin := range offsets {
		if !ignore[i] {
			copy(result[pos:pos+size[i]], path[begin:begin+size[i]])
			pos += size[i]
			remaining--
			if remaining > 0 {
				result[pos] = '/'
				pos++
			}
		}
	}
	return &Path{p: string(result)}
}

// UnixPath.getFileName uses offsets rather than the last slash, so a raw
// URI path's final escaped slash remains part of the last name's byte slice.
func (p *Path) unixFileName() *Path {
	offsets := unixNameOffsets(p.p)
	count := len(offsets)
	if count == 0 {
		return nil
	}
	if count == 1 && p.p != "" && p.p[0] != '/' {
		return p
	}
	return &Path{p: p.p[offsets[count-1]:]}
}

func (p *Path) unixParentPath() *Path {
	offsets := unixNameOffsets(p.p)
	count := len(offsets)
	if count == 0 {
		return nil
	}
	length := offsets[count-1] - 1
	if length <= 0 {
		if p.IsAbsolute() {
			return defaultUnixPathRoot
		}
		return nil
	}
	return &Path{p: p.p[:length]}
}

// UnixPath.resolve(Path) retains an absolute child object. The remaining
// cases create a new Path over the resolved raw bytes, even an empty child.
func (p *Path) unixResolveString(name string) *Path {
	child := NewNioPath(name)
	if child.IsAbsolute() {
		return child
	}
	return &Path{p: unixResolveBytes(p.p, child.p)}
}

// UnixPath.resolve(byte[], byte[]) works on already constructed path bytes.
// In particular, only the one-byte root avoids insertion of another slash;
// don't re-run the String constructor over an existing raw URI path.
func unixResolveBytes(base, child string) string {
	if child == "" {
		return base
	}
	if base == "" || child[0] == '/' {
		return child
	}
	if base == "/" {
		return base + child
	}
	return base + "/" + child
}

// NewNioPath is the explicit default UnixFileSystem.getPath(String, more)
// constructor, distinct from the shared java.io.File representation. It
// validates the original joined Java String and normalizes separators before
// encoding. This translated string boundary supports the native valid UTF-8
// representation; alternate JNU encodings and platform normalization remain
// independently unqualified. Raw URI byte constructors do not use it.
func NewNioPath(parts ...string) *Path {
	var joined strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		if joined.Len() > 0 {
			joined.WriteByte('/')
		}
		joined.WriteString(part)
	}
	input := joined.String()
	if strings.IndexByte(input, 0) >= 0 {
		panic(NewThrowableOf("java.nio.file.InvalidPathException", "Nul character not allowed: "+input))
	}
	normalized := pathNorm(input)
	if !utf8.ValidString(normalized) {
		panic(NewThrowableOf("java.nio.file.InvalidPathException", "Malformed input or input contains unmappable characters: "+normalized))
	}
	return &Path{p: normalized}
}
