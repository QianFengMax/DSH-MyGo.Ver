package attachmentdrop

import (
	"math"
	"strconv"
	"strings"
)

// Key is one locale key. Every key but the two marked local is the exact key of
// the conversation namespace in
// packages/client/ui-conversation/src/client/locales.ts; the drag failure key
// comes from packages/client/ui-file-drag/src/client/locales.ts.
type Key string

const (
	// Attachment rail and drop invitation strings (locales.ts:34-42).
	KeyAttachmentPending     Key = "attachment.pending"
	KeyAttachmentScrollLeft  Key = "attachment.scrollLeft"
	KeyAttachmentScrollRight Key = "attachment.scrollRight"
	KeyDropTitle             Key = "attachment.dropTitle"
	KeyDropDesc              Key = "attachment.dropDesc"
	KeyDropBlocked           Key = "attachment.dropBlocked"
	KeyDirectoryDesktopOnly  Key = "attachment.directoryDesktopOnly"
	KeyPathUnavailable       Key = "attachment.pathUnavailable"
	KeyPathUnsupported       Key = "attachment.pathUnsupported"

	// Image draft strings (locales.ts:43-61).
	KeyImagePending           Key = "image.pending"
	KeyImageOpenOriginal      Key = "image.openOriginal"
	KeyImageOpenOriginalLabel Key = "image.openOriginalLabel"
	KeyImageRemove            Key = "image.remove"
	KeyImageOriginal          Key = "image.original"
	KeyImageLabel             Key = "image.label"
	KeyImageLoadFailed        Key = "image.loadFailed"
	KeyImageLoading           Key = "image.loading"
	KeyImagePreview           Key = "image.preview"
	KeyImageClosePreview      Key = "image.closePreview"
	KeyImageUnsupportedType   Key = "image.unsupportedType"
	KeyImageTooMany           Key = "image.tooMany"
	KeyImageFileTooLarge      Key = "image.fileTooLarge"
	KeyImageTotalTooLarge     Key = "image.totalTooLarge"
	KeyImageTooManyPixels     Key = "image.tooManyPixels"
	KeyImageDimensionTooLarge Key = "image.dimensionTooLarge"
	KeyImageModelUnsupported  Key = "image.modelUnsupported"
	KeyImageSendFailed        Key = "image.sendFailed"

	// Pending file strings (locales.ts:62-70).
	KeyFilePending            Key = "file.pending"
	KeyFileRemove             Key = "file.remove"
	KeyFileUploading          Key = "file.uploading"
	KeyFileUploadFailed       Key = "file.uploadFailed"
	KeyFileRetry              Key = "file.retry"
	KeyFileStillUploading     Key = "file.stillUploading"
	KeyFileSessionUnavailable Key = "file.sessionUnavailable"
	KeyFileNotStaged          Key = "file.notStaged"
	KeyFileLabel              Key = "file.label"

	// KeyDragFailed is the transient drag failure toast copy owned by
	// ui-file-drag (ui-file-drag/src/client/locales.ts:2).
	KeyDragFailed Key = "fileDrag.failed"

	// KeyFileTooLarge and KeyFileUnsupportedType are local. The official client
	// imposes no limit or type whitelist on generic files: the Host stores any
	// byte content and length verbatim (attachment/attachment/src/index.ts:208).
	// A desktop shell that needs a cap supplies Limits.MaxFileBytes or
	// Limits.AllowedFileTypes and presents these strings.
	KeyFileTooLarge        Key = "file.tooLarge"
	KeyFileUnsupportedType Key = "file.unsupportedType"
)

// Params are the interpolation values the official dictionaries carry.
type Params struct {
	// Name is a file name in remove and retry labels.
	Name string
	// Label is the display label of an attachment in openOriginalLabel.
	Label string
	// Count is an image count limit.
	Count int
	// Size is a display-ready limit, such as "5MB" or "65535".
	Size string
	// Reason is a refusal code carried by image.sendFailed.
	Reason string
}

// Catalog is one language of the official copy plus the two local file keys.
type Catalog struct {
	messages map[Key]string
}

var chinese = map[Key]string{
	KeyAttachmentPending:      "待发送附件",
	KeyAttachmentScrollLeft:   "向左滚动附件",
	KeyAttachmentScrollRight:  "向右滚动附件",
	KeyDropTitle:              "文件或图片拖动到此处即可添加",
	KeyDropDesc:               "图片限制：最多 {count} 张，每张 {size}",
	KeyDropBlocked:            "当前无法添加文件或图片",
	KeyDirectoryDesktopOnly:   "只有桌面端支持添加文件夹，浏览器里请添加单个文件",
	KeyPathUnavailable:        "无法获取文件夹路径，请重新拖入",
	KeyPathUnsupported:        "路径含有无法引用的字符，请改名后再试",
	KeyImagePending:           "待发送图片",
	KeyImageOpenOriginal:      "查看原图",
	KeyImageOpenOriginalLabel: "{label}，点击查看原图",
	KeyImageRemove:            "移除图片 {name}",
	KeyImageOriginal:          "原图",
	KeyImageLabel:             "图片",
	KeyImageLoadFailed:        "图片加载失败，点击重试",
	KeyImageLoading:           "图片加载中…",
	KeyImagePreview:           "原图预览",
	KeyImageClosePreview:      "关闭原图预览",
	KeyImageUnsupportedType:   "仅支持 PNG、JPG、WebP、GIF 格式的图片",
	KeyImageTooMany:           "一条消息最多添加 {count} 张图片",
	KeyImageFileTooLarge:      "单张图片不能超过 {size}",
	KeyImageTotalTooLarge:     "图片总大小超过 {size}，请移除部分图片",
	KeyImageTooManyPixels:     "图片分辨率过大，请压缩后重试",
	KeyImageDimensionTooLarge: "图片宽高不能超过 {size}px，请缩小后重试",
	KeyImageModelUnsupported:  "当前模型不支持图片，请切换支持图片的模型",
	KeyImageSendFailed:        "图片发送失败（{reason}），请重新添加图片后再试",
	KeyFilePending:            "待发送文件",
	KeyFileRemove:             "移除文件 {name}",
	KeyFileUploading:          "上传中…",
	KeyFileUploadFailed:       "上传失败，点击重试",
	KeyFileRetry:              "重试上传 {name}",
	KeyFileStillUploading:     "文件还在上传，请等待上传完成后发送",
	KeyFileSessionUnavailable: "会话不可用，无法上传文件",
	KeyFileNotStaged:          "文件尚未上传成功，请重新添加后再试",
	KeyFileLabel:              "文件",
	KeyDragFailed:             "拖放失败，请重试",
	KeyFileTooLarge:           "单个文件不能超过 {size}",
	KeyFileUnsupportedType:    "不支持该文件类型",
}

var english = map[Key]string{
	KeyAttachmentPending:      "Pending attachments",
	KeyAttachmentScrollLeft:   "Scroll attachments left",
	KeyAttachmentScrollRight:  "Scroll attachments right",
	KeyDropTitle:              "Drag files or images here to add them",
	KeyDropDesc:               "Image limit: up to {count} images, {size} each",
	KeyDropBlocked:            "Files and images cannot be added right now",
	KeyDirectoryDesktopOnly:   "Folders can only be added in the desktop app; add individual files in the browser",
	KeyPathUnavailable:        "Could not obtain the folder path; drag it in again",
	KeyPathUnsupported:        "The path contains characters a reference cannot carry; rename it and try again",
	KeyImagePending:           "Pending images",
	KeyImageOpenOriginal:      "View original",
	KeyImageOpenOriginalLabel: "{label}, click to view original",
	KeyImageRemove:            "Remove image {name}",
	KeyImageOriginal:          "Original image",
	KeyImageLabel:             "Image",
	KeyImageLoadFailed:        "Image failed to load; click to retry",
	KeyImageLoading:           "Loading image…",
	KeyImagePreview:           "Original image preview",
	KeyImageClosePreview:      "Close original image preview",
	KeyImageUnsupportedType:   "Only PNG, JPG, WebP, and GIF images are supported",
	KeyImageTooMany:           "A message can include up to {count} images",
	KeyImageFileTooLarge:      "Each image must be smaller than {size}",
	KeyImageTotalTooLarge:     "Images exceed {size} in total; remove some and try again",
	KeyImageTooManyPixels:     "Image resolution is too high; compress it and try again",
	KeyImageDimensionTooLarge: "Image sides must be at most {size}px; downscale it and try again",
	KeyImageModelUnsupported:  "The current model does not support images; switch to a model that does",
	KeyImageSendFailed:        "Sending images failed ({reason}); re-add them and try again",
	KeyFilePending:            "Pending files",
	KeyFileRemove:             "Remove file {name}",
	KeyFileUploading:          "Uploading…",
	KeyFileUploadFailed:       "Upload failed; click to retry",
	KeyFileRetry:              "Retry uploading {name}",
	KeyFileStillUploading:     "Files are still uploading; send after they finish",
	KeyFileSessionUnavailable: "Session unavailable; files cannot be uploaded",
	KeyFileNotStaged:          "The file has not finished uploading; re-add it and try again",
	KeyFileLabel:              "File",
	KeyDragFailed:             "Drag failed. Try again.",
	KeyFileTooLarge:           "Each file must be smaller than {size}",
	KeyFileUnsupportedType:    "This file type is not supported",
}

// Chinese returns the simplified-Chinese catalog.
func Chinese() *Catalog { return &Catalog{messages: chinese} }

// English returns the English catalog.
func English() *Catalog { return &Catalog{messages: english} }

// Text renders one key, interpolating the placeholders the official `t` seat
// takes. An unknown key renders as the key itself, which is what the official
// translator does for an unregistered key.
func (c *Catalog) Text(key Key, params Params) string {
	text, ok := c.messages[key]
	if !ok {
		return string(key)
	}
	replacements := make([]string, 0, 10)
	if params.Count != 0 {
		replacements = append(replacements, "{count}", strconv.Itoa(params.Count))
	}
	if params.Size != "" {
		replacements = append(replacements, "{size}", params.Size)
	}
	if params.Name != "" {
		replacements = append(replacements, "{name}", params.Name)
	}
	if params.Label != "" {
		replacements = append(replacements, "{label}", params.Label)
	}
	if params.Reason != "" {
		replacements = append(replacements, "{reason}", params.Reason)
	}
	if len(replacements) == 0 {
		return text
	}
	return strings.NewReplacer(replacements...).Replace(text)
}

// DropOverlay resolves the document-level drop invitation
// (ui-attachment/src/client/labels.ts:40): a blocked drag names the refusal,
// an accepted drag names the invitation and, when the deployment publishes
// image limits, the limits line.
func (c *Catalog) DropOverlay(accepting bool, limits Limits) (title, desc string) {
	if !accepting {
		return c.Text(KeyDropBlocked, Params{}), ""
	}
	title = c.Text(KeyDropTitle, Params{})
	if limits.MaxImagesPerMessage > 0 && limits.MaxImageBytes > 0 {
		desc = c.Text(KeyDropDesc, Params{
			Count: limits.MaxImagesPerMessage,
			Size:  ImageSizeText(limits.MaxImageBytes),
		})
	}
	return title, desc
}

// ErrorText is the official attachmentErrorText
// (ui-conversation/src/client/image-labels.ts:28): product copy for one Host
// refusal reason. User-solvable reasons name the limit and the way out;
// reasons the user cannot act on fold into one send-failed line carrying the
// reason code for a bug report.
func (c *Catalog) ErrorText(reason string, limits Limits) string {
	switch reason {
	case ReasonModelDoesNotSupportImages:
		return c.Text(KeyImageModelUnsupported, Params{})
	case ReasonFileNotStaged:
		return c.Text(KeyFileNotStaged, Params{})
	case ReasonImageTooManyPixels:
		return c.Text(KeyImageTooManyPixels, Params{})
	case ReasonImageDimensionTooLarge:
		if limits.MaxImageDimension > 0 {
			return c.Text(KeyImageDimensionTooLarge, Params{Size: strconv.Itoa(limits.MaxImageDimension)})
		}
	case ReasonInvalidImage, ReasonImageTypeMismatch:
		return c.Text(KeyImageUnsupportedType, Params{})
	case ReasonTooManyImages:
		if limits.MaxImagesPerMessage > 0 {
			return c.Text(KeyImageTooMany, Params{Count: limits.MaxImagesPerMessage})
		}
	case ReasonImageTooLarge:
		if limits.MaxImageBytes > 0 {
			return c.Text(KeyImageFileTooLarge, Params{Size: ImageSizeText(limits.MaxImageBytes)})
		}
	case ReasonImagesTooLarge:
		if limits.MaxMessageImageBytes > 0 {
			return c.Text(KeyImageTotalTooLarge, Params{Size: ImageSizeText(limits.MaxMessageImageBytes)})
		}
	}
	return c.Text(KeyImageSendFailed, Params{Reason: reason})
}

// ImageSizeText renders a byte count as user-facing megabytes, the official
// imageSizeText: whole megabytes print without a decimal and other values print
// one decimal (ui-conversation/src/client/image-labels.ts:12).
func ImageSizeText(bytes int64) string {
	mb := float64(bytes) / (1024 * 1024)
	if mb == math.Trunc(mb) {
		return strconv.FormatInt(int64(mb), 10) + "MB"
	}
	// JS toFixed rounds halves away from zero; math.Round matches that intent.
	return strconv.FormatFloat(math.Round(mb*10)/10, 'f', 1, 64) + "MB"
}

// FileSizeText renders a byte count as the compact size text of the shared
// primitives: `312B`, `4.2KB`, `1.5MB`, `2.4GB`, with whole units from ten
// upwards (ui-primitives/src/file-size.ts:8).
func FileSizeText(bytes int64) string {
	if bytes < 1024 {
		return strconv.FormatInt(bytes, 10) + "B"
	}
	kb := float64(bytes) / 1024
	if kb < 1024 {
		if kb < 10 {
			return strconv.FormatFloat(kb, 'f', 1, 64) + "KB"
		}
		return strconv.FormatInt(int64(math.Round(kb)), 10) + "KB"
	}
	mb := kb / 1024
	if mb < 1024 {
		if mb < 10 {
			return strconv.FormatFloat(mb, 'f', 1, 64) + "MB"
		}
		return strconv.FormatInt(int64(math.Round(mb)), 10) + "MB"
	}
	gb := mb / 1024
	if gb < 10 {
		return strconv.FormatFloat(gb, 'f', 1, 64) + "GB"
	}
	return strconv.FormatInt(int64(math.Round(gb)), 10) + "GB"
}

// FileExtension extracts the characters after the final dot of the basename,
// keeping case; a leading dot starts a suffix
// (ui-primitives/src/FileTypeIcon.tsx:124).
func FileExtension(name string) string {
	if cut := strings.LastIndexAny(name, `/\`); cut >= 0 {
		name = name[cut+1:]
	}
	dot := strings.LastIndex(name, ".")
	if dot < 0 {
		return ""
	}
	return name[dot+1:]
}

// FileCardMeta is the ready-file metadata line of FileCard.tsx:33: the
// uppercased extension truncated to eight characters, then the compact size,
// joined by one space and omitting an empty extension.
func FileCardMeta(name string, bytes int64) string {
	extension := strings.ToUpper(FileExtension(name))
	if len(extension) > 8 {
		extension = extension[:8]
	}
	if extension == "" {
		return FileSizeText(bytes)
	}
	return extension + " " + FileSizeText(bytes)
}
