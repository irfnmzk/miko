import { ComboboxItem } from "~/components/ui/combobox-item";
import { RecipientAvatar } from "~/features/groups/recipient-avatar";
import type { Recipient } from "~/features/groups/recipients";

export function RecipientOption({ recipient }: { recipient: Recipient }) {
  const note = recipient.kind === "bot" ? recipient.bot.label : "Person";
  return (
    <ComboboxItem value={recipient}>
      <RecipientAvatar recipient={recipient} className="size-5 rounded-full" />
      <span className="min-w-0 flex-1 truncate">{recipient.name}</span>
      {note === "" ? null : <span className="shrink-0 text-xs text-muted-foreground">{note}</span>}
    </ComboboxItem>
  );
}
