package attachmentdrop

import "testing"

func imageFile(name string, size int64) File {
	return File{Name: name, MediaType: "image/png", Size: size}
}

func plainFile(name string, size int64) File {
	return File{Name: name, MediaType: "application/octet-stream", Size: size}
}

// The intake pre-check refuses the whole batch once the rail would exceed the
// image count (InputBar.tsx:260-262), at the exact boundary the Host accepts.
func TestPreflightRefusesTheCountBoundary(t *testing.T) {
	validator := NewValidator(DefaultLimits())
	shot := imageFile("shot.png", 10)
	if rejection := validator.Preflight([]File{shot}, Preflight{Images: 19}); rejection != nil {
		t.Fatalf("20th image refused: %+v", rejection)
	}
	rejection := validator.Preflight([]File{shot}, Preflight{Images: 20})
	if rejection == nil || rejection.Reason != ReasonTooManyImages {
		t.Fatalf("21st image = %+v", rejection)
	}
	if got := rejection.Text(Chinese()); got != "一条消息最多添加 20 张图片" {
		t.Fatalf("copy = %q", got)
	}
	if got := rejection.Text(English()); got != "A message can include up to 20 images" {
		t.Fatalf("english copy = %q", got)
	}
}

// One image exactly at the byte limit passes and one byte more is refused
// (InputBar.tsx:263-265).
func TestPreflightChecksEachImageAtTheByteBoundary(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxImageBytes = 2 * 1024 * 1024
	validator := NewValidator(limits)
	if rejection := validator.Preflight([]File{imageFile("exact.png", limits.MaxImageBytes)}, Preflight{}); rejection != nil {
		t.Fatalf("exact limit refused: %+v", rejection)
	}
	rejection := validator.Preflight([]File{imageFile("big.png", limits.MaxImageBytes+1)}, Preflight{})
	if rejection == nil || rejection.Reason != ReasonImageTooLarge {
		t.Fatalf("over limit = %+v", rejection)
	}
	if got := rejection.Text(Chinese()); got != "单张图片不能超过 2MB" {
		t.Fatalf("copy = %q", got)
	}
}

// The aggregate image bytes include the drafts already in the rail
// (InputBar.tsx:266-270).
func TestPreflightChecksTheAggregateImageBytes(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxMessageImageBytes = 3 * 1024 * 1024
	validator := NewValidator(limits)
	one := imageFile("one.png", 1024*1024)
	two := imageFile("two.png", 1024*1024)
	if rejection := validator.Preflight([]File{one, two}, Preflight{Images: 1, ImageBytes: 1024 * 1024}); rejection != nil {
		t.Fatalf("exact aggregate refused: %+v", rejection)
	}
	rejection := validator.Preflight([]File{one, two}, Preflight{Images: 1, ImageBytes: 1024*1024 + 1})
	if rejection == nil || rejection.Reason != ReasonImagesTooLarge {
		t.Fatalf("over aggregate = %+v", rejection)
	}
	if got := rejection.Text(Chinese()); got != "图片总大小超过 3MB，请移除部分图片" {
		t.Fatalf("copy = %q", got)
	}
}

// A subagent continuation composer accepts images only, so a directory or a
// generic file refuses the batch as a whole (InputBar.tsx:251-255).
func TestPreflightRestrictsContinuableComposersToImages(t *testing.T) {
	validator := NewValidator(DefaultLimits())
	if rejection := validator.Preflight([]File{imageFile("shot.png", 1)}, Preflight{Continuable: true}); rejection != nil {
		t.Fatalf("image-only batch refused: %+v", rejection)
	}
	for _, files := range [][]File{
		{imageFile("shot.png", 1), plainFile("notes.md", 4)},
		{{Name: "project", Dir: true}},
	} {
		rejection := validator.Preflight(files, Preflight{Continuable: true, Directories: FilterDirectories(files, files)})
		if rejection == nil || rejection.Reason != ReasonUnsupportedImageType {
			t.Fatalf("continuable batch %+v = %+v", files, rejection)
		}
	}
}

// An image must be one of the deployment's accepted media types and hold bytes
// to decode; an empty image is a format failure, not a size failure
// (attachment-local/src/store.ts:61-103, image-labels.ts:44).
func TestValidateImageTypeWhitelistAndEmptyBytes(t *testing.T) {
	limits := DefaultLimits()
	limits.MediaTypes = []string{"image/png"}
	validator := NewValidator(limits)
	rejection := validator.Validate(File{Name: "photo.jpg", MediaType: "image/jpeg", Size: 10})
	if rejection == nil || rejection.Reason != ReasonUnsupportedImageType {
		t.Fatalf("jpeg under png-only limits = %+v", rejection)
	}
	if got := rejection.Text(Chinese()); got != "仅支持 PNG、JPG、WebP、GIF 格式的图片" {
		t.Fatalf("type copy = %q", got)
	}
	rejection = validator.Validate(imageFile("empty.png", 0))
	if rejection == nil || rejection.Reason != ReasonInvalidImage {
		t.Fatalf("empty image = %+v", rejection)
	}
	if rejection := validator.Validate(imageFile("one.png", 1)); rejection != nil {
		t.Fatalf("one-byte image refused: %+v", rejection)
	}
	// Declared types are compared case-insensitively and without parameters.
	if rejection := validator.Validate(File{Name: "upper.PNG", MediaType: "IMAGE/PNG; x=y", Size: 1}); rejection != nil {
		t.Fatalf("normalized type refused: %+v", rejection)
	}
}

// A generic file is accepted at any length, including zero bytes, matching the
// official "files carry no admission limits" contract
// (attachment/src/index.ts:208); the local cap applies only when configured.
func TestValidateGenericFileHasNoOfficialLimitButHonorsTheLocalCap(t *testing.T) {
	validator := NewValidator(DefaultLimits())
	if rejection := validator.Validate(plainFile("empty.bin", 0)); rejection != nil {
		t.Fatalf("zero-byte file refused: %+v", rejection)
	}
	limits := DefaultLimits()
	limits.MaxFileBytes = 4
	capped := NewValidator(limits)
	if rejection := capped.Validate(plainFile("exact.bin", 4)); rejection != nil {
		t.Fatalf("exact cap refused: %+v", rejection)
	}
	rejection := capped.Validate(plainFile("big.bin", 5))
	if rejection == nil || rejection.Reason != ReasonFileTooLarge {
		t.Fatalf("over cap = %+v", rejection)
	}
	if got := rejection.Text(Chinese()); got != "单个文件不能超过 4B" {
		t.Fatalf("copy = %q", got)
	}
}

// The local generic-file whitelist refuses undeclared types only when it is
// configured; the empty type counts as a type.
func TestValidateGenericFileTypeWhitelist(t *testing.T) {
	limits := DefaultLimits()
	limits.AllowedFileTypes = []string{"application/pdf"}
	validator := NewValidator(limits)
	if rejection := validator.Validate(File{Name: "paper.pdf", MediaType: "application/pdf", Size: 10}); rejection != nil {
		t.Fatalf("pdf refused: %+v", rejection)
	}
	for _, file := range []File{
		{Name: "notes.txt", MediaType: "text/plain", Size: 10},
		{Name: "unknown", Size: 10},
	} {
		rejection := validator.Validate(file)
		if rejection == nil || rejection.Reason != ReasonUnsupportedFileType {
			t.Fatalf("%s = %+v", file.Name, rejection)
		}
		if got := rejection.Text(Chinese()); got != "不支持该文件类型" {
			t.Fatalf("copy = %q", got)
		}
	}
}

// Dimensions are checked only when the shell probed them, and the dimension rule
// precedes the pixel rule (store.ts:61-103).
func TestValidateImageDimensionsWhenKnown(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxImageDimension = 1000
	limits.MaxImagePixels = 500_000
	validator := NewValidator(limits)
	wide := imageFile("wide.png", 10)
	wide.Width, wide.Height = 1001, 10
	rejection := validator.Validate(wide)
	if rejection == nil || rejection.Reason != ReasonImageDimensionTooLarge {
		t.Fatalf("wide image = %+v", rejection)
	}
	if got := rejection.Text(Chinese()); got != "图片宽高不能超过 1000px，请缩小后重试" {
		t.Fatalf("dimension copy = %q", got)
	}
	dense := imageFile("dense.png", 10)
	dense.Width, dense.Height = 800, 800
	rejection = validator.Validate(dense)
	if rejection == nil || rejection.Reason != ReasonImageTooManyPixels {
		t.Fatalf("dense image = %+v", rejection)
	}
	if got := rejection.Text(Chinese()); got != "图片分辨率过大，请压缩后重试" {
		t.Fatalf("pixel copy = %q", got)
	}
	inside := imageFile("inside.png", 10)
	inside.Width, inside.Height = 700, 700
	if rejection := validator.Validate(inside); rejection != nil {
		t.Fatalf("inside limits refused: %+v", rejection)
	}
	// Unknown dimensions are the Host's decode to judge, not the pre-check's.
	unknown := imageFile("unknown.png", 10)
	if rejection := validator.Validate(unknown); rejection != nil {
		t.Fatalf("unknown dimensions refused: %+v", rejection)
	}
}

// The refusal copy of one Host reason follows attachmentErrorText
// (ui-conversation/src/client/image-labels.ts:28).
func TestAttachmentErrorCopy(t *testing.T) {
	catalog := Chinese()
	limits := DefaultLimits()
	cases := map[string]string{
		ReasonModelDoesNotSupportImages: "当前模型不支持图片，请切换支持图片的模型",
		ReasonFileNotStaged:             "文件尚未上传成功，请重新添加后再试",
		ReasonImageTooManyPixels:        "图片分辨率过大，请压缩后重试",
		ReasonImageDimensionTooLarge:    "图片宽高不能超过 65535px，请缩小后重试",
		ReasonInvalidImage:              "仅支持 PNG、JPG、WebP、GIF 格式的图片",
		ReasonImageTypeMismatch:         "仅支持 PNG、JPG、WebP、GIF 格式的图片",
		ReasonTooManyImages:             "一条消息最多添加 20 张图片",
		ReasonImageTooLarge:             "单张图片不能超过 50MB",
		ReasonImagesTooLarge:            "图片总大小超过 200MB，请移除部分图片",
		"IMAGE_REQUEST_TOO_LARGE":       "图片发送失败（IMAGE_REQUEST_TOO_LARGE），请重新添加图片后再试",
	}
	for reason, want := range cases {
		if got := catalog.ErrorText(reason, limits); got != want {
			t.Errorf("ErrorText(%q) = %q, want %q", reason, got, want)
		}
	}
	// A reason whose limit the deployment did not project falls through to the
	// send-failure line, as the official helper does.
	if got := catalog.ErrorText(ReasonImageTooLarge, Limits{}); got != "图片发送失败（IMAGE_TOO_LARGE），请重新添加图片后再试" {
		t.Fatalf("unprojected limit = %q", got)
	}
}

// The two byte formatters match their official counterparts.
func TestByteTextFormatting(t *testing.T) {
	imageSizes := map[int64]string{
		20 * 1024 * 1024:    "20MB",
		5 * 1024 * 1024:     "5MB",
		5 * 1024 * 1024 / 2: "2.5MB",
		1024*1024 + 1:       "1.0MB",
		0:                   "0MB",
	}
	for bytes, want := range imageSizes {
		if got := ImageSizeText(bytes); got != want {
			t.Errorf("ImageSizeText(%d) = %q, want %q", bytes, got, want)
		}
	}
	fileSizes := map[int64]string{
		0:                       "0B",
		312:                     "312B",
		4301:                    "4.2KB",
		12 * 1024:               "12KB",
		1536 * 1024:             "1.5MB",
		12 * 1024 * 1024:        "12MB",
		1536 * 1024 * 1024:      "1.5GB",
		12 * 1024 * 1024 * 1024: "12GB",
	}
	for bytes, want := range fileSizes {
		if got := FileSizeText(bytes); got != want {
			t.Errorf("FileSizeText(%d) = %q, want %q", bytes, got, want)
		}
	}
}

// The ready-file card line joins the uppercased extension (at most eight
// characters) with the compact size (FileCard.tsx:33-38).
func TestFileCardMetadata(t *testing.T) {
	cases := []struct {
		name  string
		bytes int64
		want  string
	}{
		{".env", 3, "ENV 3B"},
		{"ok.pdf", 3, "PDF 3B"},
		{"noext", 312, "312B"},
		{"a.verylongextension", 1, "VERYLONG 1B"},
	}
	for _, c := range cases {
		if got := FileCardMeta(c.name, c.bytes); got != c.want {
			t.Errorf("FileCardMeta(%q, %d) = %q, want %q", c.name, c.bytes, got, c.want)
		}
	}
	if got := FileExtension("dir/file.txt"); got != "txt" {
		t.Errorf("FileExtension = %q", got)
	}
	if got := FileExtension("dir.with.dot/file"); got != "" {
		t.Errorf("FileExtension without suffix = %q", got)
	}
}

// The drop invitation names the limits only while drops are accepted and only
// when the deployment publishes them (labels.ts:40-50).
func TestDropOverlayCopy(t *testing.T) {
	catalog := Chinese()
	title, desc := catalog.DropOverlay(true, DefaultLimits())
	if title != "文件或图片拖动到此处即可添加" {
		t.Fatalf("title = %q", title)
	}
	if desc != "图片限制：最多 20 张，每张 50MB" {
		t.Fatalf("desc = %q", desc)
	}
	title, desc = catalog.DropOverlay(false, DefaultLimits())
	if title != "当前无法添加文件或图片" || desc != "" {
		t.Fatalf("blocked = %q / %q", title, desc)
	}
	if _, desc = catalog.DropOverlay(true, Limits{}); desc != "" {
		t.Fatalf("unprojected limits desc = %q", desc)
	}
}
