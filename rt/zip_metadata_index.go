/*
 * Copyright (c) 2009, 2017, Oracle and/or its affiliates. All rights reserved.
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
// Go port of OpenJDK jdk-11+28 ZipFileSystem initCEN IndexNode and
// buildNodeTree metadata subset, modified 2027-01-01.

package rt

import (
	"archive/zip"
	"fmt"
)

// Read-only inode metadata for the current ZIP provider.
// The existing archive/zip reader has already parsed central-directory
// metadata; FileHeader.Name retains the original name bytes in a Go string.
// This is not a raw ZIP parser and does not read member data or resolve any
// entry against the host file system. In particular it does not normalize
// archive names through archive/zip's fs.FS coercion or reject/resolve
// duplicate names using that separate API's rules.
//
// JDK IndexNode keys are '/' plus the raw name, with exactly one trailing
// slash removed for directories. The last central entry is the map value;
// a LinkedHashMap retains the first key position. buildNodeTree inserts a
// root and missing pseudo directories, without replacing an existing parent
// merely because it is a non-directory entry. The sibling tree is not needed
// by the current Exists/IsDirectory/IsFile-only metadata consumer.
type zipMetadataIndex map[string]bool // true means directory, false means regular file

func buildZipMetadataIndex(files []*zip.File) (zipMetadataIndex, error) {
	index := make(zipMetadataIndex, len(files)+1)
	order := make([]string, 0, len(files))
	for _, file := range files {
		if file.Flags&1 != 0 {
			return nil, NewThrowableOf("java.util.zip.ZipException", "invalid CEN header (encrypted entry)")
		}
		if file.Method != zip.Store && file.Method != zip.Deflate {
			return nil, NewThrowableOf("java.util.zip.ZipException", fmt.Sprintf("invalid CEN header (unsupported compression method: %d)", file.Method))
		}
		raw := file.Name
		// No valid nonempty CEN name can take the original constructor's
		// out-of-name previous-byte read for an empty name. The native
		// reader does not expose that raw CEN byte; refuse this unqualified
		// malformed archive instead of inventing an inode identity.
		if raw == "" {
			return nil, NewThrowableOf("java.util.zip.ZipException", "unqualified empty CEN entry name")
		}
		directory := raw[len(raw)-1] == '/'
		if directory {
			raw = raw[:len(raw)-1]
		}
		name := "/" + raw
		if _, exists := index[name]; !exists {
			order = append(order, name)
		}
		index[name] = directory
	}
	index["/"] = true
	for _, name := range order {
		for {
			off := zipMetadataParentOffset(name)
			if off <= 1 {
				break
			}
			parent := name[:off]
			if _, exists := index[parent]; exists {
				break
			}
			index[parent] = true
			name = parent
		}
	}
	return index, nil
}

// ZipFileSystem.getParentOff skips one terminal slash then walks to the
// preceding separator in the raw byte name.
func zipMetadataParentOffset(path string) int {
	off := len(path) - 1
	if off > 0 && path[off] == '/' {
		off--
	}
	for off > 0 && path[off] != '/' {
		off--
	}
	return off
}
