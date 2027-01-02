/*
 * Copyright (c) 2009, 2017, Oracle and/or its affiliates. All rights reserved.
 * Copyright (c) 1997, 2018, Oracle and/or its affiliates. All rights reserved.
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
// Go port of the UTF-8 ZipPath construction/resolve subset from OpenJDK
// jdk-11+28, modified 2027-01-01.

package rt

import (
	"strings"
	"unicode/utf8"
)

// ZipPath normalizes UTF-8 path bytes (not UnixPath strings). Preserve the
// original two-pass boundary: the untouched prefix is copied first, and the
// second pass begins with previous=0, even if the copied prefix ends in '/'.
func zipPathNorm(path string) string {
	if !utf8.ValidString(path) {
		panic(NewIllegalArgumentException("Malformed ZIP path UTF-8"))
	}
	var previous byte
	for i := 0; i < len(path); i++ {
		c := path[i]
		if c == '\\' || c == 0 {
			return zipPathNormFrom(path, i)
		}
		if c == '/' && previous == '/' {
			return zipPathNormFrom(path, i-1)
		}
		previous = c
	}
	if len(path) > 1 && previous == '/' {
		return path[:len(path)-1]
	}
	return path
}

func zipPathNormFrom(path string, offset int) string {
	out := make([]byte, 0, len(path))
	out = append(out, path[:offset]...)
	var previous byte
	for i := offset; i < len(path); i++ {
		c := path[i]
		if c == '\\' {
			c = '/'
		}
		if c == '/' && previous == '/' {
			continue
		}
		if c == 0 {
			panic(NewThrowableOf("java.nio.file.InvalidPathException", "Path: nul character not allowed: "+path))
		}
		out = append(out, c)
		previous = c
	}
	if len(out) > 1 && out[len(out)-1] == '/' {
		out = out[:len(out)-1]
	}
	return string(out)
}

func (p *Path) zipResolveString(name string) *Path {
	other := p.fs.GetPath(name)
	if other.p == "" {
		return p
	}
	if other.IsAbsolute() || p.p == "" {
		return other
	}
	// resolve(byte[]) uses the normalized constructor: do not rescan the
	// existing normalized paths or collapse their retained separator bytes.
	if strings.HasSuffix(p.p, "/") {
		return &Path{p.p + other.p, p.fs}
	}
	return &Path{p.p + "/" + other.p, p.fs}
}

func (p *Path) zipAbsolutePath() *Path {
	if p.IsAbsolute() {
		return p
	}
	return &Path{"/" + p.p, p.fs} // normalized constructor, no extra pass
}

func (p *Path) zipFileName() *Path {
	if p.p == "" || p.p == "/" {
		return nil
	}
	off := strings.LastIndexByte(p.p, '/')
	if off < 0 {
		return p
	}
	return &Path{p.p[off+1:], p.fs}
}

// ZipPath.getResolved scans for a dot immediately before '/' or end, not
// just a complete dot name. With no such byte it returns the original path
// object. resolve0 uses actual name offsets and its retreat stack; retain the
// original separator arithmetic even for the constructor's unusual prefix.
func (p *Path) zipNormalizePath() *Path {
	resolved, rebuilt := zipResolvedPath(p.p)
	if !rebuilt {
		return p
	}
	return &Path{resolved, p.fs}
}

func zipAbsoluteResolvedPath(path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	resolved, _ := zipResolvedPath(path)
	return resolved
}

func zipResolvedPath(path string) (resolved string, rebuilt bool) {
	for i := 0; i < len(path); i++ {
		if path[i] == '.' && (i+1 == len(path) || path[i+1] == '/') {
			return zipResolveDots(path), true
		}
	}
	return path, false
}

func zipResolveDots(path string) string {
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
	to := make([]byte, len(path))
	lastM := make([]int, len(offsets))
	lastMOff, m := -1, 0
	absolute := path[0] == '/'
	for i, n := range offsets {
		length := len(path) - n
		if i != len(offsets)-1 {
			length = offsets[i+1] - n - 1
		}
		if length == 1 && path[n] == '.' {
			if m == 0 && absolute {
				to[m] = '/'
				m++
			}
			continue
		}
		if length == 2 && path[n] == '.' && path[n+1] == '.' {
			if lastMOff >= 0 {
				m = lastM[lastMOff]
				lastMOff--
				continue
			}
			if absolute {
				if m == 0 {
					to[m] = '/'
					m++
				}
			} else {
				if m != 0 && to[m-1] != '/' {
					to[m] = '/'
					m++
				}
				copy(to[m:m+length], path[n:n+length])
				m += length
			}
			continue
		}
		if m == 0 && absolute || m != 0 && to[m-1] != '/' {
			to[m] = '/'
			m++
		}
		lastMOff++
		lastM[lastMOff] = m
		copy(to[m:m+length], path[n:n+length])
		m += length
	}
	if m > 1 && to[m-1] == '/' {
		m--
	}
	return string(to[:m])
}

// ZipPath.getParent returns the file system's root object for a one-name
// absolute path; a longer path is a newly constructed normalized prefix.
func (p *Path) zipParentPath() *Path {
	if p.p == "" || p.p == "/" {
		return nil
	}
	off := strings.LastIndexByte(p.p, '/')
	if off <= 0 {
		if p.IsAbsolute() {
			return p.fs.root
		}
		return nil
	}
	return &Path{p.p[:off], p.fs}
}

// ZipPath.hashCode uses Arrays.hashCode(byte[]), starting at 1 and adding
// each *signed* byte with JVM Int overflow. The file-system identity affects
// equals but does not participate in this hash. This does not qualify the
// default Unix path hash or arbitrary Scala Product hashes.
func zipPathHash(path string) int32 {
	var result int32 = 1
	for i := 0; i < len(path); i++ {
		result = 31*result + int32(int8(path[i]))
	}
	return result
}
