package attachmentdrop

import (
	"strconv"
	"strings"
)

// Reason codes are the official attachment failure codes
// (attachment/attachment/src/error.ts:5), which cross the wire as the
// `details.reason` of `session/attachment-invalid`
// (file-upload/src/index.ts:243). The two codes marked local cover generic-file
// policies the official client does not impose.
const (
	ReasonTooManyImages             = "TOO_MANY_IMAGES"
	ReasonImagesTooLarge            = "IMAGES_TOO_LARGE"
	ReasonUnsupportedImageType      = "UNSUPPORTED_IMAGE_TYPE"
	ReasonInvalidImage              = "INVALID_IMAGE"
	ReasonImageTypeMismatch         = "IMAGE_TYPE_MISMATCH"
	ReasonImageTooLarge             = "IMAGE_TOO_LARGE"
	ReasonImageTooManyPixels        = "IMAGE_TOO_MANY_PIXELS"
	ReasonImageDimensionTooLarge    = "IMAGE_DIMENSION_TOO_LARGE"
	ReasonModelDoesNotSupportImages = "MODEL_DOES_NOT_SUPPORT_IMAGES"
	ReasonFileNotStaged             = "FILE_NOT_STAGED"

	// ReasonFileTooLarge reports Limits.MaxFileBytes; ReasonUnsupportedFileType
	// reports Limits.AllowedFileTypes.
	ReasonFileTooLarge        = "FILE_TOO_LARGE"
	ReasonUnsupportedFileType = "UNSUPPORTED_FILE_TYPE"
)

// imageMediaTypes are the raster formats the client routes to the image draft
// path; every other file uploads verbatim
// (ui-conversation/src/client/service.ts:647).
var imageMediaTypes = []string{"image/png", "image/jpeg", "image/webp", "image/gif"}

// IsImageMediaType reports whether a declared media type selects the image draft
// path. The comparison ignores case and media-type parameters, which an OS MIME
// lookup can carry and a browser File never does.
func IsImageMediaType(mediaType string) bool {
	normalized := normalizeMediaType(mediaType)
	for _, accepted := range imageMediaTypes {
		if normalized == accepted {
			return true
		}
	}
	return false
}

// normalizeMediaType lowercases a declared media type and drops its parameters.
func normalizeMediaType(mediaType string) string {
	if cut := strings.IndexByte(mediaType, ';'); cut >= 0 {
		mediaType = mediaType[:cut]
	}
	return strings.ToLower(strings.TrimSpace(mediaType))
}

// Limits is the deployment image policy (`ImageAttachmentLimits`,
// attachment/attachment/src/types.ts:74) plus the optional generic-file policies
// of a desktop shell.
//
// A zero value for any image field disables that check, which is how the
// official client behaves when its Host has not projected the limit; use
// DefaultLimits for the official deployment defaults
// (attachment-local/src/index.ts:36-48).
type Limits struct {
	MaxImageBytes        int64
	MaxImagesPerMessage  int
	MaxMessageImageBytes int64
	MaxImagePixels       int64
	MaxImageDimension    int
	MediaTypes           []string
	// MaxFileBytes caps one generic (non-image) file. Zero keeps the official
	// rule that files carry no admission limits
	// (attachment/attachment/src/index.ts:208).
	MaxFileBytes int64
	// AllowedFileTypes, when non-empty, is a generic-file type whitelist. The
	// official client has none and uploads every non-image file verbatim, so an
	// empty list accepts every declared type, including the empty type.
	AllowedFileTypes []string
}

// DefaultLimits is the official deployment policy.
func DefaultLimits() Limits {
	return Limits{
		MaxImageBytes:        50 * 1024 * 1024,
		MaxImagesPerMessage:  20,
		MaxMessageImageBytes: 200 * 1024 * 1024,
		MaxImagePixels:       64_000_000,
		MaxImageDimension:    65_535,
		MediaTypes:           append([]string(nil), imageMediaTypes...),
	}
}

// Unset reports whether no field is configured, which lets Options accept the
// zero value and fall back to DefaultLimits.
func (l Limits) Unset() bool {
	return l.MaxImageBytes == 0 && l.MaxImagesPerMessage == 0 && l.MaxMessageImageBytes == 0 &&
		l.MaxImagePixels == 0 && l.MaxImageDimension == 0 && len(l.MediaTypes) == 0 &&
		l.MaxFileBytes == 0 && len(l.AllowedFileTypes) == 0
}

// clone returns a copy that shares no mutable slice with the receiver.
func (l Limits) clone() Limits {
	copied := l
	copied.MediaTypes = append([]string(nil), l.MediaTypes...)
	copied.AllowedFileTypes = append([]string(nil), l.AllowedFileTypes...)
	return copied
}

// Rejection is one refusal with the copy the shell presents. Reason keeps the
// protocol code for logs and bug reports; Key and Params are ready for
// Catalog.Text.
type Rejection struct {
	Reason string
	Key    Key
	Params Params
}

// Text renders the localized copy of one refusal.
func (r Rejection) Text(catalog *Catalog) string {
	if catalog == nil {
		catalog = Chinese()
	}
	return catalog.Text(r.Key, r.Params)
}

// Validator applies the official limits to the batches the composer adds.
type Validator struct {
	limits Limits
}

// NewValidator returns a validator for limits, substituting DefaultLimits for
// the zero value.
func NewValidator(limits Limits) *Validator {
	if limits.Unset() {
		limits = DefaultLimits()
	}
	return &Validator{limits: limits.clone()}
}

// Limits returns the effective policy.
func (v *Validator) Limits() Limits { return v.limits.clone() }

// IsImage reports whether the file selects the image draft path.
func (v *Validator) IsImage(f File) bool { return IsImageMediaType(f.MediaType) }

// countsAsLimitedImage reports whether the batch pre-check counts the file as an
// image: the deployment's accepted media types when it publishes them, otherwise
// the four formats the client routes to the image path
// (InputBar.tsx:257-258).
func (v *Validator) countsAsLimitedImage(f File) bool {
	mediaType := normalizeMediaType(f.MediaType)
	if len(v.limits.MediaTypes) > 0 {
		return containsString(v.limits.MediaTypes, mediaType)
	}
	return IsImageMediaType(mediaType)
}

// Preflight is the batch-level intake pre-check the official composer runs
// before anything enters the rail (ui-conversation/src/client/skeleton/InputBar.tsx:247).
// It refuses the whole batch on the first failure, in the official order: the
// child-prompt restriction, the image count, one image's size, then the
// aggregate image size. Only the image subset is limit-checked; generic files
// carry no client-side limit.
type Preflight struct {
	// Continuable marks a subagent continuation composer: it supports images
	// but not generic file receipts or desktop path references, so a batch with
	// a directory or a non-image file is refused as a whole (InputBar.tsx:251).
	Continuable bool
	// Directories lists batch members the drop source identified as
	// directories.
	Directories []File
	// Images and ImageBytes are the image drafts already in the rail and their
	// total byte length (InputBar.tsx:259).
	Images     int
	ImageBytes int64
}

// Preflight applies the intake pre-check to one batch and returns the single
// refusal the composer announces, or nil.
func (v *Validator) Preflight(files []File, p Preflight) *Rejection {
	if p.Continuable {
		for _, f := range files {
			if ContainsFile(p.Directories, f) || !v.IsImage(f) {
				return &Rejection{Reason: ReasonUnsupportedImageType, Key: KeyImageUnsupportedType}
			}
		}
		// A continuable composer's images need no count or aggregate check
		// beyond the Host's; the official pre-check still applies the projected
		// image limits to them, which the code below does.
	}
	images := make([]File, 0, len(files))
	for _, f := range files {
		if v.countsAsLimitedImage(f) {
			images = append(images, f)
		}
	}
	limits := v.limits
	if limits.MaxImagesPerMessage > 0 && p.Images+len(images) > limits.MaxImagesPerMessage {
		return &Rejection{
			Reason: ReasonTooManyImages,
			Key:    KeyImageTooMany,
			Params: Params{Count: limits.MaxImagesPerMessage},
		}
	}
	if limits.MaxImageBytes > 0 {
		for _, image := range images {
			if image.Size > limits.MaxImageBytes {
				return &Rejection{
					Reason: ReasonImageTooLarge,
					Key:    KeyImageFileTooLarge,
					Params: Params{Size: ImageSizeText(limits.MaxImageBytes)},
				}
			}
		}
	}
	if limits.MaxMessageImageBytes > 0 {
		total := p.ImageBytes
		for _, image := range images {
			total += image.Size
		}
		if total > limits.MaxMessageImageBytes {
			return &Rejection{
				Reason: ReasonImagesTooLarge,
				Key:    KeyImageTotalTooLarge,
				Params: Params{Size: ImageSizeText(limits.MaxMessageImageBytes)},
			}
		}
	}
	return nil
}

// Validate checks one file against the per-file rules of the Host and of the
// desktop policy:
//   - an image must be an accepted media type, hold bytes to decode, fit the
//     per-image byte limit, and, when its dimensions are known, fit the
//     dimension and pixel limits
//     (attachment-local/src/store.ts:61-103, file-upload/src/index.ts:163-170);
//   - a generic file is accepted at any length, including zero bytes, matching
//     the official "files carry no admission limits" contract
//     (attachment/src/index.ts:208), unless MaxFileBytes or AllowedFileTypes is
//     configured;
//   - a directory is not validated here: it becomes a reference chip rather
//     than an upload.
func (v *Validator) Validate(f File) *Rejection {
	if f.Dir {
		return nil
	}
	mediaType := normalizeMediaType(f.MediaType)
	limits := v.limits
	if IsImageMediaType(mediaType) {
		if len(limits.MediaTypes) > 0 && !containsString(limits.MediaTypes, mediaType) {
			return &Rejection{Reason: ReasonUnsupportedImageType, Key: KeyImageUnsupportedType}
		}
		if f.Size <= 0 {
			// An empty or over-declared image has no raster to decode; the Host
			// reports INVALID_IMAGE and the composer shows the format copy
			// (image-labels.ts:44).
			return &Rejection{Reason: ReasonInvalidImage, Key: KeyImageUnsupportedType}
		}
		if limits.MaxImageBytes > 0 && f.Size > limits.MaxImageBytes {
			return &Rejection{
				Reason: ReasonImageTooLarge,
				Key:    KeyImageFileTooLarge,
				Params: Params{Size: ImageSizeText(limits.MaxImageBytes)},
			}
		}
		if f.Width > 0 && f.Height > 0 {
			if limits.MaxImageDimension > 0 && (f.Width > limits.MaxImageDimension || f.Height > limits.MaxImageDimension) {
				return &Rejection{
					Reason: ReasonImageDimensionTooLarge,
					Key:    KeyImageDimensionTooLarge,
					Params: Params{Size: strconv.Itoa(limits.MaxImageDimension)},
				}
			}
			if limits.MaxImagePixels > 0 && int64(f.Width)*int64(f.Height) > limits.MaxImagePixels {
				return &Rejection{Reason: ReasonImageTooManyPixels, Key: KeyImageTooManyPixels}
			}
		}
		return nil
	}
	if len(limits.AllowedFileTypes) > 0 && !containsString(limits.AllowedFileTypes, mediaType) {
		return &Rejection{Reason: ReasonUnsupportedFileType, Key: KeyFileUnsupportedType}
	}
	if limits.MaxFileBytes > 0 && f.Size > limits.MaxFileBytes {
		return &Rejection{
			Reason: ReasonFileTooLarge,
			Key:    KeyFileTooLarge,
			Params: Params{Size: FileSizeText(limits.MaxFileBytes)},
		}
	}
	return nil
}

// ValidateBatch returns the first refusal among files.
func (v *Validator) ValidateBatch(files []File) *Rejection {
	for _, f := range files {
		if rejection := v.Validate(f); rejection != nil {
			return rejection
		}
	}
	return nil
}

func containsString(list []string, want string) bool {
	for _, candidate := range list {
		if candidate == want {
			return true
		}
	}
	return false
}
