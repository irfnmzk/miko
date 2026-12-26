import * as DocumentPicker from "expo-document-picker";
import * as ImagePicker from "expo-image-picker";
import { useState } from "react";

import { describeError } from "@/api/connection";
import { cancelTurn, type PickedFile, sendMessage, uploadAttachment } from "@/api/endpoints";
import { saveComposerDraft, useComposerDraftStore } from "@/chat/composer-draft-store";
import { upsertItem } from "@/live/live-store";
import { useConnection } from "@/workspaces/server-context";

function photoOf(result: ImagePicker.ImagePickerResult): PickedFile | null {
  const asset = result.canceled ? undefined : result.assets[0];
  if (asset === undefined) return null;
  return {
    uri: asset.uri,
    name: asset.fileName ?? "photo.jpg",
    mimeType: asset.mimeType ?? "image/jpeg",
  };
}

async function pickPhoto(): Promise<PickedFile | null> {
  return photoOf(
    await ImagePicker.launchImageLibraryAsync({ mediaTypes: ["images"], quality: 0.85 }),
  );
}

async function takePhoto(): Promise<PickedFile | null> {
  const permission = await ImagePicker.requestCameraPermissionsAsync();
  if (!permission.granted) return null;
  return photoOf(await ImagePicker.launchCameraAsync({ mediaTypes: ["images"], quality: 0.85 }));
}

async function pickFile(): Promise<PickedFile | null> {
  const result = await DocumentPicker.getDocumentAsync({ copyToCacheDirectory: true });
  const asset = result.canceled ? undefined : result.assets[0];
  if (asset === undefined) return null;
  return {
    uri: asset.uri,
    name: asset.name,
    mimeType: asset.mimeType ?? "application/octet-stream",
  };
}

export interface DraftAttachment {
  key: string;
  uri: string;
  name: string;
  mimeType: string;
  id: string | null;
}

function draftOf(file: PickedFile): DraftAttachment {
  return { key: `${Date.now()}-${file.uri}`, ...file, id: null };
}

export function useComposer(sessionId: string) {
  const connection = useConnection();
  const text = useComposerDraftStore((state) => state.drafts[sessionId] ?? "");
  const [attachments, setAttachments] = useState<DraftAttachment[]>([]);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState("");

  async function attach(pick: () => Promise<PickedFile | null>): Promise<void> {
    setError("");
    const file = await pick().catch(() => null);
    if (file === null) return;
    const draft = draftOf(file);
    setAttachments((current) => [...current, draft]);
    try {
      const uploaded = await uploadAttachment(connection, file);
      setAttachments((current) =>
        current.map((item) => (item.key === draft.key ? { ...item, id: uploaded.id } : item)),
      );
    } catch (failure) {
      setAttachments((current) => current.filter((item) => item.key !== draft.key));
      setError(describeError(failure, "Couldn't attach that file."));
    }
  }

  function remove(key: string): void {
    setAttachments((current) => current.filter((item) => item.key !== key));
  }

  const uploading = attachments.some((attachment) => attachment.id === null);

  async function send(): Promise<void> {
    const message = text.trim();
    if ((message === "" && attachments.length === 0) || sending || uploading) return;
    setSending(true);
    setError("");
    try {
      const item = await sendMessage(
        connection,
        sessionId,
        message,
        attachments.flatMap((attachment) => (attachment.id === null ? [] : [attachment.id])),
      );
      upsertItem(connection.server, item);
      saveComposerDraft(sessionId, "");
      setAttachments([]);
    } catch (failure) {
      setError(describeError(failure, "Couldn't send the message."));
    } finally {
      setSending(false);
    }
  }

  async function stop(): Promise<void> {
    try {
      await cancelTurn(connection, sessionId);
    } catch (failure) {
      setError(describeError(failure, "Couldn't stop the bot."));
    }
  }

  return {
    text,
    setText: (next: string) => saveComposerDraft(sessionId, next),
    attachments,
    uploading,
    sending,
    error,
    attachPhoto: () => void attach(pickPhoto),
    takePhoto: () => void attach(takePhoto),
    attachFile: () => void attach(pickFile),
    remove,
    send: () => void send(),
    stop: () => void stop(),
  };
}
