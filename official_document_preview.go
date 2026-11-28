package main

// The document-preview tab (official
// @deepseek-ai/dsh-client-ui-sidebar-documentpreview): it previews a file of the
// Session workspace with the renderer registered for its extension, falling back
// to plain text for an unknown one.
//
// Official sources:
//   - packages/client/ui-sidebar-documentpreview/src/client/definition.ts:20-46 —
//     the tab type: id `@deepseek-ai/dsh-client-ui-sidebar-documentpreview`, kind
//     `text`, claim band `fallback`, and the tab title is the file's basename.
//   - .../README.zh.md:12,36 — the tab provides the file path, the renderer
//     choice, line wrapping and reload in its header, and it renders text,
//     Markdown, code, images, PDF, Office and HTML; unknown suffixes fall back to
//     plain text.
//   - .../README.zh.md:36 — a known binary container suffix with no registered
//     renderer shows the file-type icon and the unsupported notice under the path
//     header, and no read is started.
//   - .../src/client/TextPreview.module.css and .../code/CodeBody.module.css — the
//     header row, its tertiary path label and the code body that sits on the
//     pane's own background.
//   - .../src/client/locales.ts (the zh block) — the copy used below:
//     文档渲染中..., 重新读取文件, 自动换行, 该格式文件暂时无法预览,
//     文件不存在，可能已被移动或删除, 单页内容超过 {limit} 上限，无法读取,
//     读取失败：{message} and 重试.
//
// MyGo adaptation: the official tab reads through the Host's workspace-files
// Remote and renders PDF/Office/Excel/HTML with bundled client chunks. This build
// reuses the pane's existing file reader (readNativeWorkspace, a 256 KiB UTF-8
// read) plus the shared Markdown renderer, so the tab covers Markdown, code, plain
// text and images; PDF, Office and HTML keep the official "cannot preview yet"
// notice rather than a broken renderer. Each opened file resource owns its
// reader, wrap preference and scroll position (README.zh.md:35).

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// documentPreviewState is the open document: its path, the text read for it, the
// load state and the wrap toggle the official header owns (README.zh.md:36: the
// preference is per tab and starts on).
type documentPreviewState struct {
	session  string
	file     string
	text     string
	err      error
	loading  bool
	binary   bool
	wrap     bool
	revision uint64
	scroll   ui.ScrollState
	image    documentImageViewportState
}

func (a *desktop) rightbarDocument() *documentPreviewState {
	tab := a.rightbarCurrentTab()
	if tab == nil || tab.kind != "text" {
		tab = a.openRightbarRecord("text", "", false)
	}
	return &tab.document
}

// documentPreviewBinarySuffixes are the container suffixes with no registered
// renderer in this build: the official tab shows the unsupported notice under the
// path header and starts no read for them (unviewable.ts:10-28,
// TextPreview.tsx:227-243). The list is the official UNVIEWABLE_BINARY_EXTENSIONS
// plus this build's container types that do have a renderer upstream (PDF,
// Office, Excel, HTML) but not here; every entry whose bytes are never readable
// text stays out of the plain-text fallback.
var documentPreviewBinarySuffixes = map[string]bool{
	// video (mpg/mpeg stay out: the official list leaves them to the text fallback)
	".mp4": true, ".mov": true, ".avi": true, ".mkv": true, ".webm": true,
	".flv": true, ".wmv": true, ".m4v": true,
	// audio
	".mp3": true, ".wav": true, ".flac": true, ".ogg": true, ".m4a": true,
	".aac": true, ".wma": true, ".opus": true,
	// archives
	".zip": true, ".gz": true, ".tgz": true, ".bz2": true, ".xz": true,
	".zst": true, ".7z": true, ".rar": true, ".tar": true, ".jar": true,
	// office documents and this build's unrendered containers
	".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true,
	".ppt": true, ".pptx": true, ".odt": true, ".ods": true, ".odp": true,
	".pages": true, ".numbers": true,
	// executables and compiled objects
	".exe": true, ".dll": true, ".so": true, ".dylib": true, ".bin": true,
	".o": true, ".class": true, ".pyc": true, ".wasm": true,
	// fonts
	".ttf": true, ".otf": true, ".woff": true, ".woff2": true, ".eot": true,
	// disk images and databases
	".dmg": true, ".iso": true, ".img": true, ".sqlite": true, ".db": true,
	// design documents and image formats without a renderer
	".psd": true, ".ai": true, ".sketch": true, ".tiff": true, ".tif": true,
	".heic": true, ".heif": true, ".avif": true,
}

// documentPreviewImageSuffixes are the image types the tab renders inline, the
// same set the official image renderer registers (README.zh.md:66).
var documentPreviewImageSuffixes = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".webp": true, ".bmp": true, ".ico": true, ".svg": true,
}

// documentPreviewTitle is the tab chip text: the official `title(address)` is the
// file's decoded basename (definition.ts:20-38).
func documentPreviewTitle(a *desktop) string {
	pane := a.nativeWorkspace.sessions[a.sessionID]
	if pane == nil || pane.file == "" {
		return ""
	}
	return filepath.Base(pane.file)
}

// documentPreviewBody is the tab body: the path header, then the renderer.
func documentPreviewBody(a *desktop, c *ui.Context) {
	pane := a.nativeWorkspace.sessions[a.sessionID]
	path := ""
	if pane != nil {
		path = pane.file
	}
	if tab := a.rightbarCurrentTab(); tab != nil && tab.resource != "" {
		path = tab.resource
	}
	absPath := a.documentPreviewAbsolute(path)
	a.documentPreviewSync(absPath)
	documentPreviewHeader(a, c, absPath)
	switch {
	case absPath == "":
		a.rightbarNote(c, rightbarCopy(c,
			"在「文件」标签页里选择一个文件，这里会显示它的内容。",
			"Select a file in the Files tab to preview it here."))
	case a.rightbarDocument().loading:
		a.rightbarNote(c, officialText(c, "文档渲染中..."))
	case a.rightbarDocument().binary:
		documentPreviewUnsupported(a, c)
	case a.rightbarDocument().err != nil:
		documentPreviewFailure(a, c)
	case documentPreviewImageSuffixes[documentPreviewSuffix(absPath)]:
		documentPreviewImage(a, c, absPath)
	case documentPreviewSuffix(absPath) == ".md" || documentPreviewSuffix(absPath) == ".markdown":
		documentPreviewMarkdown(a, c)
	default:
		documentPreviewText(a, c)
	}
}

// documentPreviewAbsolute resolves the navigator's path (relative to the
// workspace root, slash-separated) into the file the preview reads.
func (a *desktop) documentPreviewAbsolute(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(a.project.Path, filepath.FromSlash(path))
}

// documentPreviewHeader is the tab's own header: the file icon, its name, the
// pane-relative path in the tertiary type, then the wrap and reload controls
// (README.zh.md:36). It is one 38px row flush under the strip, with the same
// padding and gap as the official TextPreview .header.
func documentPreviewHeader(a *desktop, c *ui.Context, path string) {
	ui.Row(c).Height(38).FillWidth().Shrink(0).Padding(0, 6, 0, 16).Gap(4).
		AlignItems(ui.Center).BorderWidth(0, 0, .5, 0).BorderColor(c.Theme().Border).Children(func() {
		pathLabel := ui.Row(c).Grow(1).MinWidth(0).Gap(4).AlignItems(ui.Center).Focusable().Label(path)
		pathLabel.Children(func() {
			glyph(c, "deliver-doc-regular", 16).TextColor(c.Theme().TextMuted)
			appText(c, filepath.Base(path)).FontSize(13).FixedLineHeight(20).Shrink(0).
				MaxWidth(180).SingleLine().TextColor(c.Theme().Text)
			appText(c, a.documentPreviewPathLabel(path)).FontSize(12).FixedLineHeight(17).
				Grow(1).MinWidth(0).SingleLine().TextColor(c.Theme().TextMuted).
				Tooltip(a.documentPreviewPathLabel(path))
		})
		if path != "" {
			a.mountFileActionMenu(c, pathLabel, fileActionSource{Path: path, SessionID: a.sessionID, ProjectPath: a.project.Path})
			// Only a renderer that declares wrap:true exposes the toggle
			// (TextPreview.tsx:318-339): the plain-text and code bodies do, and
			// Markdown, HTML, image, PDF and Office do not.
			if documentPreviewShowsWrap(path) {
				wrap := ui.ButtonBase(c).Size(28, 28).Center().Radius(sessionPanelRowRadius).
					Label(officialText(c, "自动换行")).Cursor(ui.CursorPointer).TextColor(c.Theme().TextMuted)
				icon, tip := "wrap-fill-regular", "自动换行"
				if a.rightbarDocument().wrap {
					// The control shows the action it performs: wrapped lines offer
					// unwrapping (TextPreview.tsx:321-337).
					icon, tip = "nowrap-fill-regular", "取消换行"
					wrap = wrap.Background(c.Theme().SurfaceHover).TextColor(c.Theme().Text)
				}
				wrap = wrap.Tooltip(officialText(c, tip))
				if wrap.Hovered() {
					wrap = wrap.Background(c.Theme().SurfaceHover).TextColor(c.Theme().Text)
				}
				wrap.Children(func() { glyph(c, icon, 15) })
				if wrap.Clicked() {
					a.rightbarDocument().wrap = !a.rightbarDocument().wrap
					c.Invalidate()
				}
			}
			reload := iconButton(c, "refresh-outline-regular", officialText(c, "重新读取文件"))
			if reload.Clicked() {
				// A reload is also the second attempt for an image whose decode
				// failed (ImageBody.tsx:95-101 has no retry of its own).
				if file := a.rightbarDocument().file; file != "" {
					delete(a.images, file)
					delete(a.imageErrors, file)
				}
				a.rightbarDocument().file = ""
				a.rightbarDocument().err = nil
				a.rightbarDocument().text = ""
				c.Invalidate()
			}
			a.fileHeaderOpenAction(c, fileActionSource{Path: path, SessionID: a.sessionID, ProjectPath: a.project.Path})
		}
	})
}

// documentPreviewShowsWrap reports whether the renderer chosen for a path
// consumes the wrap preference. Only the plain-text and code bodies register
// wrap:true; the Markdown body is wrap:false, and binary/unsupported files draw
// no body at all (documentpreview text/index.ts, markdown/index.ts,
// TextPreview.tsx:318-339).
func documentPreviewShowsWrap(path string) bool {
	suffix := documentPreviewSuffix(path)
	if documentPreviewBinarySuffixes[suffix] {
		return false
	}
	if documentPreviewImageSuffixes[suffix] {
		return false
	}
	return suffix != ".md" && suffix != ".markdown"
}

// documentPreviewPathLabel is the header's path text: the path relative to the
// workspace when the file is inside it, the absolute path otherwise.
func (a *desktop) documentPreviewPathLabel(path string) string {
	if path == "" {
		return ""
	}
	if a.project.Path != "" {
		if rel, err := filepath.Rel(a.project.Path, path); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(path)
}

// documentPreviewSync loads the file the files tab has open, dropping a late
// answer once another file was selected (the official preview's request epoch,
// README.zh.md:41).
func (a *desktop) documentPreviewSync(path string) {
	state := a.rightbarDocument()
	if tab := a.rightbarCurrentTab(); tab != nil && tab.kind == "text" {
		tab.resource = path
	}
	if state.session != a.sessionID {
		*state = documentPreviewState{session: a.sessionID, wrap: true}
	}
	if state.file == path {
		return
	}
	state.file = path
	state.image.scroll, state.image.panning = ui.ScrollState{}, false
	state.text, state.err, state.binary, state.loading = "", nil, false, false
	if path == "" {
		return
	}
	if documentPreviewBinarySuffixes[documentPreviewSuffix(path)] {
		// No read starts for a container suffix with no renderer (README.zh.md:36).
		state.binary = true
		return
	}
	state.revision++
	revision := state.revision
	state.loading = true
	project := a.project.Path
	rel, err := filepath.Rel(project, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		// A path outside the workspace is read directly: the files navigator only
		// lists entries under the project root, so this is the preview opened from
		// a message's file link.
		data, readErr := os.ReadFile(path)
		switch {
		case readErr != nil:
			state.err, state.loading = readErr, false
		case len(data) > nativeWorkspacePreviewLimit:
			state.err, state.loading = errNativeWorkspacePreviewTooLarge, false
		default:
			state.text, state.loading = string(data), false
		}
		return
	}
	dir, name := filepath.Dir(rel), filepath.Base(rel)
	apply := func(contents nativeWorkspaceContents) {
		if state.revision != revision || state.file != path {
			return
		}
		state.text, state.err, state.loading = contents.text, contents.err, false
	}
	win := a.window
	if win == nil {
		apply(readNativeWorkspace(project, dir, name))
		return
	}
	go func() {
		contents := readNativeWorkspace(project, dir, name)
		a.updateRightbarUI(func() { apply(contents) })
	}()
}

// documentPreviewSuffix is the lowercase extension used to pick the renderer.
func documentPreviewSuffix(path string) string {
	return strings.ToLower(filepath.Ext(path))
}

// documentPreviewMarkdown renders Markdown through the shared renderer, the same
// one the conversation's answers use.
func documentPreviewMarkdown(a *desktop, c *ui.Context) {
	ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().TrackScroll(&a.rightbarDocument().scroll).Children(func() {
		ui.Column(c).FillWidth().Padding(12).Children(func() {
			markdown.View(c, a.rightbarDocument().text, a.markdownStyle())
		})
	})
}

// documentPreviewText is the plain-text and code body: the shared code font on
// the pane's own background, with the header's wrap preference (CodeBody).
func documentPreviewText(a *desktop, c *ui.Context) {
	fonts := a.chatFonts()
	ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().TrackScroll(&a.rightbarDocument().scroll).Children(func() {
		text := appText(c, a.rightbarDocument().text).Font(fonts.codeFamily).
			FontSize(fonts.codeSize).FillWidth().Padding(12).LineHeight(1.5)
		if a.rightbarDocument().wrap {
			text = text.Wrap()
		}
	})
}

// documentPreviewImage renders an image file with the official 12px inset and
// rounded corners (README.zh.md:66). A failed decode ends the loading state with
// the official unsupported-image line instead of staying on 「文档渲染中...」
// (ImageBody.tsx:95-101, 175-176).
func documentPreviewImage(a *desktop, c *ui.Context, path string) {
	a.requestImage(path)
	image := a.images[path]
	if image == nil {
		if a.imageErrors[path] != "" {
			documentPreviewImageFailure(a, c)
			return
		}
		a.rightbarNote(c, officialText(c, "文档渲染中..."))
		return
	}
	width, height := ui.ImageSize(image)
	if width <= 0 || height <= 0 {
		documentPreviewImageFailure(a, c)
		return
	}
	a.documentImageViewport(c, path, image, &a.rightbarDocument().image)
}

// documentPreviewImageFailure is the image renderer's failed state: the
// official 「无法显示这张图片」 line (ImageBody.tsx:101, 175-176). The header's
// reload is the retry.
func documentPreviewImageFailure(a *desktop, c *ui.Context) {
	ui.Column(c).Grow(1).MinHeight(0).FillWidth().Center().Gap(8).Padding(24).Children(func() {
		glyph(c, "warning-outline-regular", 24).TextColor(c.Theme().Warning)
		appText(c, officialText(c, "无法显示这张图片")).FontSize(13).
			FixedLineHeight(20).TextAlign(ui.Center).TextColor(c.Theme().TextMuted)
	})
}

// documentPreviewUnsupported is the official notice for a container suffix with
// no renderer: the file-type icon and 「该格式文件暂时无法预览」 under the path
// header, with no read started (README.zh.md:36). The icon is the file's own
// category sheet, as FileTypeIcon classifies it (TextPreview.tsx:419, 236).
func documentPreviewUnsupported(a *desktop, c *ui.Context) {
	ui.Column(c).Grow(1).MinHeight(0).FillWidth().Center().Gap(8).Padding(24).Children(func() {
		fileTypeImage(c, classifyFileType(a.rightbarDocument().file), 24).TextColor(c.Theme().TextMuted)
		appText(c, officialText(c, "该格式文件暂时无法预览")).FontSize(13).
			FixedLineHeight(20).TextColor(c.Theme().TextMuted)
	})
}

// documentPreviewFailure is the read failure: the official per-kind copy, then a
// retry that re-reads the file (README.zh.md:60).
func documentPreviewFailure(a *desktop, c *ui.Context) {
	message := documentPreviewError(c, a.rightbarDocument().err)
	ui.Column(c).Grow(1).MinHeight(0).FillWidth().Center().Gap(8).Padding(24).Children(func() {
		glyph(c, "warning-outline-regular", 24).TextColor(c.Theme().Warning)
		appText(c, message).FontSize(13).FixedLineHeight(20).TextAlign(ui.Center).
			MaxWidth(320).TextColor(c.Theme().TextMuted).Wrap()
		if ui.Button(c, officialText(c, "重试")).Height(28).Padding(0, 12).Clicked() {
			a.rightbarDocument().file = ""
			a.rightbarDocument().err = nil
			c.Invalidate()
		}
	})
}

// documentPreviewError maps a read failure to the official copy
// (ui-sidebar-documentpreview/src/client/locales.ts error.notFound, error.tooLarge,
// error.notText, error.unavailable). The two parameterized lines keep the
// official template and fill their parameter, so a language change carries the
// line with it.
func documentPreviewError(c *ui.Context, err error) string {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return officialText(c, "文件不存在，可能已被移动或删除")
	case errors.Is(err, errNativeWorkspacePreviewTooLarge):
		return strings.ReplaceAll(officialText(c, "单页内容超过 {limit} 上限，无法读取"), "{limit}", "256 KiB")
	case errors.Is(err, errNativeWorkspacePreviewNotText):
		return officialText(c, "该格式文件暂时无法预览")
	}
	return strings.ReplaceAll(officialText(c, "读取失败：{message}"), "{message}", err.Error())
}

// init registers the document-preview tab type with the official identity, claim
// band and basename title (definition.ts:20-46).
func init() {
	registerRightbarTab(rightbarTabDefinition{
		Kind:     "text",
		ID:       "@deepseek-ai/dsh-client-ui-sidebar-documentpreview",
		Title:    "文档预览",
		Order:    40,
		Priority: "fallback",
		RetainText: func(a *desktop, c *ui.Context) string {
			if title := documentPreviewTitle(a); title != "" {
				return title
			}
			return rightbarCopy(c, "文档预览", "Document preview")
		},
		Body: documentPreviewBody,
	})
}
