import type { Attachment } from "~/api/types";
import { MentionedText } from "~/features/chat/mentioned-text";
import { UserMessageFiles } from "~/features/chat/user-message-files";
import { UserMessageImages } from "~/features/chat/user-message-images";
import { isPreviewableImage } from "~/features/composer/composer-attachments";
import { useMentionTargets } from "~/features/groups/use-mention-targets";
import { useSenderLabel } from "~/features/members/use-sender-label";
import { useState } from "react";

import { isFreshMessage } from "~/features/chat/fresh-message";
import { cn } from "~/lib/utils";

export function UserMessageRow({
  sessionId,
  memberId,
  text,
  attachments,
  steered = false,
  sentAt,
}: {
  sessionId: string;
  memberId: string | undefined;
  text: string;
  attachments: Attachment[];
  steered?: boolean;
  sentAt: string;
}) {
  const [fresh] = useState(() => isFreshMessage(sentAt, Date.now()));
  const mentionTargets = useMentionTargets(sessionId);
  const sender = useSenderLabel(memberId);
  const images = attachments.filter((attachment) => isPreviewableImage(attachment.mimeType));
  const files = attachments.filter((attachment) => !isPreviewableImage(attachment.mimeType));
  const hasText = text.trim().length > 0;
  const mediaAboveText = (images.length > 0 || files.length > 0) && hasText;

  return (
    <div
      className={cn(
        "group @container flex origin-bottom-right flex-col items-end gap-1",
        fresh && "motion-safe:animate-message-sent",
      )}
    >
      {sender === null ? null : (
        <p className="mb-0.5 text-label text-muted-foreground" dir="auto">
          {sender}
        </p>
      )}
      {images.length > 0 ? (
        <div className="flex max-w-[80%] justify-end">
          {mediaAboveText ? <h3 className="sr-only select-none">{sender ?? "You"}</h3> : null}
          <UserMessageImages images={images} />
        </div>
      ) : null}
      {files.length > 0 ? <UserMessageFiles files={files} /> : null}
      {hasText ? (
        <div
          className={cn(
            "relative min-w-0 max-w-[80%] rounded-2xl bg-message px-3.5 py-2 text-message-foreground",
            mediaAboveText && "rounded-tr-md",
          )}
          data-user-message-bubble=""
        >
          {mediaAboveText ? null : <h3 className="sr-only select-none">{sender ?? "You"}</h3>}
          <div dir="auto" className="relative" data-user-message-body="true">
            <div className="chat-markdown user-message-markdown w-full min-w-0 text-chat whitespace-pre-wrap text-message-foreground [overflow-wrap:anywhere] [word-break:break-word]">
              <MentionedText text={text} members={mentionTargets} />
            </div>
          </div>
        </div>
      ) : null}
      {steered ? <p className="text-xs text-muted-foreground">Steered</p> : null}
    </div>
  );
}
