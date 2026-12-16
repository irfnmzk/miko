import { Combobox } from "@base-ui/react/combobox";
import { XIcon } from "lucide-react";

import { RecipientAvatar } from "~/features/groups/recipient-avatar";
import type { Recipient } from "~/features/groups/recipients";

export function RecipientPill({ recipient }: { recipient: Recipient }) {
  return (
    <Combobox.Chip
      aria-label={recipient.name}
      className="flex h-7 items-center gap-1.5 rounded-full bg-accent ps-1 pe-1 text-sm text-foreground outline-none data-highlighted:ring-2 data-highlighted:ring-ring"
    >
      <RecipientAvatar recipient={recipient} className="size-5 rounded-full" />
      <span className="max-w-40 truncate">{recipient.name}</span>
      <Combobox.ChipRemove
        aria-label={`Remove ${recipient.name}`}
        className="flex size-5 cursor-pointer items-center justify-center rounded-full text-muted-foreground hover:bg-foreground/10 hover:text-foreground"
      >
        <XIcon className="size-3" />
      </Combobox.ChipRemove>
    </Combobox.Chip>
  );
}
