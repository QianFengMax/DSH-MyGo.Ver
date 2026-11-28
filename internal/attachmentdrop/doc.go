// Package attachmentdrop implements the file-drop intake, attachment
// validation, staged-upload queue, and file paste routing of the official DSH
// web client as framework-free Go.
//
// It is the Go counterpart of three official packages, read line by line:
//
//   - packages/client/ui-attachment/src: client/drop-events.ts (document-level
//     drag listeners, the nested drag counter, and the drop resolution),
//     DropOverlay.tsx and DropOverlay.module.css (the invitation drawn while a
//     file drag is over the page), FileCard.tsx and FileCard.module.css (one
//     pending file card), AttachmentRail.tsx (ordered draft rail),
//     MessageImage.tsx (lone-image fit and gallery geometry),
//     client/labels.ts (copy resolution).
//   - packages/client/file-upload/src: client/contract.ts (upload service:
//     byte progress, cancellation, staged receipt), client/runtime.ts (the
//     background upload carrier), protocol.ts (the raw upload route), and
//     index.ts (per-Session staged receipts and refusals).
//   - packages/client/ui-file-drag/src: client/locales.ts (drag failure copy)
//     and client/transfers.ts (application-local drag tokens).
//
// The intake pre-check that gates a drop lives in
// packages/client/ui-conversation/src/client/skeleton/InputBar.tsx:247, the
// upload lifecycle in .../src/client/service.ts:382, the paste route in
// .../src/client/input/file-intake.ts, and the attachment limits in
// packages/attachment/attachment/src.
//
// The package depends on nothing but the standard library. Its one framework
// dependency is the Host interface in intake.go (whether a drop may be added
// now, and the callback that accepts one batch); shell wiring, including the
// drag, paste, and upload APIs mygo must expose, is described in WIRING.md.
package attachmentdrop
