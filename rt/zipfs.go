// SPDX-License-Identifier: MPL-2.0

package rt

import (
	"archive/zip"
	"strings"
	"sync"
)

// ZipFileSystem is the java.nio.file.FileSystem that the JDK provider for "jar:" URIs opens on a zip file. It is
// read-only here. Its paths are Paths that carry the file system.
type ZipFileSystem struct {
	uri    string
	mu     sync.RWMutex
	reader *zip.ReadCloser // nil after Close
	root   *Path // the immutable ZIP file-system root identity
	index  zipMetadataIndex // admitted central-directory metadata, no entry data
}

// FileSystemAlreadyExistsException is java.nio.file.FileSystemAlreadyExistsException.
type FileSystemAlreadyExistsException struct{ Throwable }

var zipFileSystems = struct {
	mu   sync.Mutex
	open map[string]*ZipFileSystem // key: real path of the zip file
}{open: map[string]*ZipFileSystem{}}

// zipFileOfURI gives the zip file of "jar:file:/some.jar". There is no provider for any other scheme.
func zipFileOfURI(uri string) string {
	scheme, rest, _ := strings.Cut(uri, ":")
	if !strings.EqualFold(scheme, "jar") {
		panic(NewThrowableOf("java.nio.file.ProviderNotFoundException", "Provider \""+scheme+"\" not found"))
	}
	rest = zipRawArchiveURI(zipRawSchemeSpecificPart(rest))
	return DefaultFilePathFromURI(rest).ToAbsolutePath().Normalize().p
}

// NewThrowableOf builds an exception of a class that has no Go type of its own.
func NewThrowableOf(name, msg string) *Throwable {
	t := NewThrowable(name, msg)
	return &t
}

// NewFileSystem is FileSystems.newFileSystem(uri, env) with an empty env.
func NewFileSystem(uri string) *ZipFileSystem {
	file := zipFileOfURI(uri)
	zipFileSystems.mu.Lock()
	defer zipFileSystems.mu.Unlock()
	if _, ok := zipFileSystems.open[file]; ok {
		panic(&FileSystemAlreadyExistsException{NewThrowable("java.nio.file.FileSystemAlreadyExistsException", file)})
	}
	r, err := zip.OpenReader(file)
	if err != nil {
		// archive/zip may return a reader alongside a path-policy error.
		// Keep the original refusal and close the unadmitted reader.
		if r != nil {
			_ = r.Close()
		}
		panic(NewIOException(err.Error()))
	}
	index, indexErr := buildZipMetadataIndex(r.File)
	if indexErr != nil {
		// The ZIP provider rejects the archive before publishing a file
		// system. Retire the exact newly opened reader on this failed start.
		_ = r.Close()
		panic(indexErr)
	}
	z := &ZipFileSystem{uri: file, reader: r, index: index}
	z.root = &Path{"/", z}
	zipFileSystems.open[file] = z
	return z
}

// GetFileSystem is FileSystems.getFileSystem(uri).
func GetFileSystem(uri string) *ZipFileSystem {
	file := zipFileOfURI(uri)
	zipFileSystems.mu.Lock()
	defer zipFileSystems.mu.Unlock()
	z, ok := zipFileSystems.open[file]
	if !ok {
		panic(NewThrowableOf("java.nio.file.FileSystemNotFoundException", file))
	}
	return z
}

// IsOpen tells whether Close has not been called yet.
func (z *ZipFileSystem) IsOpen() bool {
	z.mu.RLock()
	defer z.mu.RUnlock()
	return z.reader != nil
}

// Close closes the zip file; its paths cannot be read any more.
func (z *ZipFileSystem) Close() {
	zipFileSystems.mu.Lock()
	defer zipFileSystems.mu.Unlock()
	z.mu.Lock()
	defer z.mu.Unlock()
	if z.reader == nil {
		return
	}
	_ = z.reader.Close()
	z.reader = nil
	z.index = nil // closed paths cannot observe metadata; release native ownership
	delete(zipFileSystems.open, z.uri)
}

// GetPath is FileSystem.getPath(name).
func (z *ZipFileSystem) GetPath(name string) *Path { return &Path{zipPathNorm(name), z} }

// ZipURIComponents exposes the existing archive identity and absolute entry
// for Path.toUri. It does not open or stat the entry, including after the
// file system closes; the entry path retains this file system's identity.
func (p *Path) ZipURIComponents() (archive *Path, entry string, ok bool) {
	if p.fs == nil {
		return nil, "", false
	}
	return NewPath(p.fs.uri), p.ToAbsolutePath().p, true
}

// metadata serves only Exists/IsDirectory/IsFile, using the ZIP path's
// resolved absolute byte name and the admitted read-only inode map. It never
// uses the archive/zip fs.FS path coercion or opens member data. A successful
// lookup supplies the JDK's directory flag; all other admitted entries are
// regular files (ZIP symlink/other attributes are false in this JDK provider).
func (z *ZipFileSystem) metadata(p string) (directory bool, exists bool) {
	z.mu.RLock()
	defer z.mu.RUnlock()
	if z.reader == nil {
		panic(NewThrowableOf("java.nio.file.ClosedFileSystemException", ""))
	}
	directory, exists = z.index[zipAbsoluteResolvedPath(p)]
	return directory, exists
}
