package attachmentdrop

import (
	"os"
	"path/filepath"
	"strings"
)

// FileFromPath builds the intake File for one OS path a desktop drop, the native
// file picker, or the clipboard supplied. mygo hands the shell paths rather
// than browser File objects (`ui.Element.DroppedFiles`, `Window.OnFileDrop`,
// `Clipboard.ReadFiles`), so the path, size, and modification time come from the
// filesystem and the declared media type from the file name.
//
// The path is retained: a reference chip cites the absolute path, so the sent
// text names the same file after the Session's directory moves
// (ui-conversation/src/client/apply.ts:509-517).
func FileFromPath(path string) (File, error) {
	info, err := os.Stat(path)
	if err != nil {
		return File{}, err
	}
	name := filepath.Base(path)
	file := File{
		Name:       name,
		MediaType:  MediaTypeForName(name),
		Size:       info.Size(),
		ModifiedMS: info.ModTime().UnixMilli(),
		Path:       path,
		Dir:        info.IsDir(),
	}
	if file.Dir {
		file.Size = 0
	}
	return file, nil
}

// MediaTypeForName returns the declared media type of a file name, or the empty
// string for a name with no known extension. A browser File carries the empty
// string for an unknown type and the official composer uploads such a file
// verbatim, so unknown names stay untyped rather than becoming
// application/octet-stream.
func MediaTypeForName(name string) string {
	extension := strings.ToLower(FileExtension(name))
	return mediaTypesByExtension[extension]
}

// mediaTypesByExtension covers the file families the composer shows in its file
// cards and the image formats of the image draft path. It is deliberately
// explicit rather than mime.TypeByExtension, whose answer depends on the host
// operating system's registry.
var mediaTypesByExtension = map[string]string{
	"png":  "image/png",
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"webp": "image/webp",
	"gif":  "image/gif",
	"pdf":  "application/pdf",
	"txt":  "text/plain",
	"md":   "text/markdown",
	"json": "application/json",
	"csv":  "text/csv",
	"html": "text/html",
	"css":  "text/css",
	"js":   "text/javascript",
	"ts":   "text/typescript",
	"go":   "text/x-go",
	"py":   "text/x-python",
	"xml":  "application/xml",
	"yaml": "application/yaml",
	"yml":  "application/yaml",
	"zip":  "application/zip",
	"gz":   "application/gzip",
	"tar":  "application/x-tar",
	"doc":  "application/msword",
	"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"xls":  "application/vnd.ms-excel",
	"xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"ppt":  "application/vnd.ms-powerpoint",
	"pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	"mp3":  "audio/mpeg",
	"wav":  "audio/wav",
	"mp4":  "video/mp4",
	"webm": "video/webm",
	"svg":  "image/svg+xml",
}
