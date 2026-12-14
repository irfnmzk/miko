import type { Bot } from "~/api/types";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { cn } from "~/lib/utils";

const shownAvatars = 3;

export function GroupAvatars({
  members,
  className,
  avatarClassName,
}: {
  members: Bot[];
  className?: string;
  avatarClassName?: string;
}) {
  return (
    <span className={cn("flex shrink-0 items-center -space-x-2", className)} aria-hidden>
      {members.slice(0, shownAvatars).map((member) => (
        <BotAvatar
          key={member.id}
          bot={member}
          className={cn("size-6 rounded-full ring-2 ring-sidebar", avatarClassName)}
        />
      ))}
    </span>
  );
}
