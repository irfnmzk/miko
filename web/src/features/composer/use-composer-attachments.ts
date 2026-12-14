import { useEffect, useRef, useState } from "react";

import { describeError, uploadAttachment } from "~/api/client";
import {
  type ComposerAttachment,
  takeComposerFiles,
} from "~/features/composer/composer-attachments";

let nextAttachmentId = 0;

function composerAttachment(file: File): ComposerAttachment {
  nextAttachmentId += 1;
  return {
    id: `attachment-${Date.now()}-${nextAttachmentId}`,
    file,
    name: file.name || "file",
    mimeType: file.type,
    size: file.size,
    state: "uploading",
    progress: 0,
    attachmentId: null,
  };
}

function isAbort(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}

export function useComposerAttachments(onError: (message: string | null) => void) {
  const [attachments, setAttachments] = useState<ComposerAttachment[]>([]);
  const uploads = useRef(new Map<string, AbortController>());

  useEffect(() => {
    const running = uploads.current;
    return () => {
      for (const controller of running.values()) controller.abort();
    };
  }, []);

  function update(id: string, change: Partial<ComposerAttachment>) {
    setAttachments((current) =>
      current.map((attachment) =>
        attachment.id === id ? { ...attachment, ...change } : attachment,
      ),
    );
  }

  async function upload(attachment: ComposerAttachment) {
    const controller = new AbortController();
    uploads.current.set(attachment.id, controller);
    try {
      const saved = await uploadAttachment(attachment.file, {
        signal: controller.signal,
        onProgress: (progress) => update(attachment.id, { progress }),
      });
      update(attachment.id, { state: "ready", progress: 1, attachmentId: saved.id });
    } catch (error) {
      if (isAbort(error)) return;
      update(attachment.id, { state: "failed" });
      onError(describeError(error, `Could not upload ${attachment.name}.`));
    } finally {
      uploads.current.delete(attachment.id);
    }
  }

  function add(files: File[]) {
    const intake = takeComposerFiles(files, attachments.length);
    onError(intake.error);
    const added = intake.accepted.map(composerAttachment);
    if (added.length === 0) return;
    setAttachments((current) => [...current, ...added]);
    for (const attachment of added) void upload(attachment);
  }

  function remove(id: string) {
    uploads.current.get(id)?.abort();
    setAttachments((current) => current.filter((attachment) => attachment.id !== id));
  }

  function retry(id: string) {
    const attachment = attachments.find((candidate) => candidate.id === id);
    if (attachment === undefined) return;
    onError(null);
    update(id, { state: "uploading", progress: 0 });
    void upload(attachment);
  }

  return { attachments, setAttachments, add, remove, retry };
}
