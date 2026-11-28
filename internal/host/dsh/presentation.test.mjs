import assert from "node:assert/strict";
import { eventWithAttachmentPaths, messageContent } from "./presentation.mjs";

const imageRef = { attachmentId: "image-id", name: "diagram.png" };
const fileRef = { attachmentId: "file-id", name: "notes.txt" };
const event = { type: "tool/ptc-dispatch", data: { content: [
  { type: "image", attachment: imageRef },
  { type: "file", attachment: fileRef },
  { type: "text", text: "done" },
] } };
const attachments = {
  imageHostPath: ref => ref === imageRef ? "C:/attachments/diagram.png" : undefined,
  fileHostPath: ref => ref === fileRef ? "C:/attachments/notes.txt" : undefined,
};
assert.equal(messageContent(event), event.data.content);
assert.deepEqual({ ...eventWithAttachmentPaths(event, attachments).nativeAttachmentPaths }, {
  "image-id/diagram.png": "C:/attachments/diagram.png",
  "file-id/notes.txt": "C:/attachments/notes.txt",
});
const assistantContent = [{ type: "text", text: "hello" }];
assert.equal(messageContent({ type: "assistant/message", data: { message: { content: assistantContent } } }), assistantContent);
assert.equal(messageContent({ type: "tool/ptc-dispatch-start", data: { arguments: {} } }), undefined);
console.log("PTC attachment projection checks passed");
