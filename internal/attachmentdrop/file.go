package attachmentdrop

import (
	"strconv"
	"strings"
)

// File is one file the composer can add: the members the official browser
// `File` exposes to intake, validation, and upload (name, declared media type,
// byte length, last-modified identity), plus the OS path a desktop drop or the
// native picker supplies instead of browser bytes.
//
// The official client reads `file.name`, `file.type`, `file.size`, and
// `file.lastModified` when it creates drafts
// (ui-conversation/src/client/service.ts:335) and pre-checks limits
// (.../skeleton/InputBar.tsx:247). A desktop shell additionally knows the
// absolute path, which is what a directory or file reference chip cites
// (.../apply.ts:509).
type File struct {
	// Name is the browser-visible file name, a leaf name rather than a path.
	Name string
	// MediaType is the declared media type (`file.type`); empty when the source
	// declared none.
	MediaType string
	// Size is the exact byte length.
	Size int64
	// ModifiedMS is `file.lastModified` in milliseconds since the Unix epoch.
	ModifiedMS int64
	// Path is the absolute OS path when the shell supplied the file.
	Path string
	// Dir reports that the source identified a directory: the drop entry API's
	// `isDirectory` (ui-attachment/src/client/drop-events.ts:10) or an OS
	// directory. Directories become reference chips, never uploads
	// (ui-conversation/src/client/apply.ts:507).
	Dir bool
	// Width and Height are the intrinsic image dimensions when the shell probed
	// them; zero means unknown. The official client leaves image dimensions to
	// the Host's decode (attachment-local/src/store.ts:61), so a validator only
	// checks them when both are present.
	Width, Height int
}

// Key is the intake dedup identity. The official client mints a fresh draft id
// per added File and relies on the Host's content-addressed store, where a
// file's attachmentId is the SHA-256 of exactly its bytes
// (attachment/attachment/src/types.ts:39), to collapse identical bytes. Before
// upload the strongest identity available is the source itself: the OS path
// when the shell has one, otherwise the browser File triple
// name/size/lastModified plus the declared type. Two distinct browser files
// that agree on all four members are indistinguishable before their bytes are
// read, so they collapse into one queued entry.
func (f File) Key() string {
	if f.Path != "" {
		return "path:" + f.Path
	}
	var b strings.Builder
	b.WriteString("file:")
	b.WriteString(f.Name)
	b.WriteByte(0)
	b.WriteString(f.MediaType)
	b.WriteByte(0)
	b.WriteString(strconv.FormatInt(f.Size, 10))
	b.WriteByte(0)
	b.WriteString(strconv.FormatInt(f.ModifiedMS, 10))
	return b.String()
}

// SameFile reports whether two files carry the same intake identity.
func SameFile(a, b File) bool { return a.Key() == b.Key() }

// ContainsFile reports whether files contains f by intake identity.
func ContainsFile(files []File, f File) bool {
	for _, candidate := range files {
		if SameFile(candidate, f) {
			return true
		}
	}
	return false
}

// SplitDirectories partitions an intake batch into uploadable files and
// directories. The official drop listener reports the directory members beside
// the dropped files (drop-events.ts:79) and the composer turns them into
// reference chips instead of uploads (apply.ts:507).
func SplitDirectories(files []File) (uploads, directories []File) {
	for _, f := range files {
		if f.Dir {
			directories = append(directories, f)
			continue
		}
		uploads = append(uploads, f)
	}
	return uploads, directories
}

// FilterDirectories returns the members of dirs that also appear in files,
// preserving dirs order. The browser reports an entry API answer per dropped
// item, so a directory the file list lost is not forwarded.
func FilterDirectories(dirs, files []File) []File {
	var kept []File
	for _, dir := range dirs {
		if ContainsFile(files, dir) {
			kept = append(kept, dir)
		}
	}
	return kept
}
