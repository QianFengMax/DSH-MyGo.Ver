export function messageContent(event) {
  const data = event?.data;
  if (event?.type === "user/message" || event?.type === "tool/ptc-dispatch") return data?.content;
  return data?.message?.content;
}

export function withAttachmentPaths(envelope, content, attachments) {
  if (!Array.isArray(content)) return envelope;
  const paths = Object.create(null);
  for (const block of content) {
    if (block?.type !== "image" && block?.type !== "file") continue;
    const ref = block.attachment;
    try {
      const path = block.type === "image" ? attachments.imageHostPath(ref) : attachments.fileHostPath(ref);
      if (path) paths[`${ref.attachmentId}/${ref.name ?? ""}`] = path;
    } catch {
      // Nonlocal and unavailable attachments retain their display metadata.
    }
  }
  return Object.keys(paths).length ? { ...envelope, nativeAttachmentPaths: paths } : envelope;
}

export function eventWithAttachmentPaths(event, attachments) {
  return withAttachmentPaths(event, messageContent(event), attachments);
}
