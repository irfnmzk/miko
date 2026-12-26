import type { DraftAttachment } from "@/chat/use-composer";
import type { ViewerTarget } from "@/pages/viewer-kind";

export function imagePreviewTarget(attachment: DraftAttachment): ViewerTarget | null {
  if (!attachment.mimeType.startsWith("image/")) return null;
  return { url: attachment.uri, kind: "image", title: attachment.name };
}
