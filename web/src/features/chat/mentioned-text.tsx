import { MentionLabel } from "~/features/bots/mention-label";
import type { MentionTarget } from "~/features/composer/composer-command-items";
import { mentionParts } from "~/features/groups/mention-parts";

export function MentionedText({
  text,
  members,
}: {
  text: string;
  members: readonly MentionTarget[];
}) {
  return (
    <>
      {mentionParts(text, members).map((part) =>
        part.kind === "text" ? (
          <span key={part.start}>{part.text}</span>
        ) : (
          <MentionLabel key={part.start} botId={part.botId} name={part.name} />
        ),
      )}
    </>
  );
}
