import { BotAvatar } from "~/features/bots/bot-avatar";
import type { Recipient } from "~/features/groups/recipients";
import { PersonAvatar } from "~/features/members/person-avatar";

export function RecipientAvatar({
  recipient,
  className,
}: {
  recipient: Recipient;
  className?: string;
}) {
  if (recipient.kind === "bot") return <BotAvatar bot={recipient.bot} className={className} />;
  return <PersonAvatar name={recipient.name} className={className} />;
}
