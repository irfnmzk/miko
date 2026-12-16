import { Combobox } from "@base-ui/react/combobox";
import { useRef } from "react";

import { ComboboxEmpty } from "~/components/ui/combobox-empty";
import { ComboboxList } from "~/components/ui/combobox-list";
import { ComboboxPopup } from "~/components/ui/combobox-popup";
import { RecipientOption } from "~/features/groups/recipient-option";
import { RecipientPill } from "~/features/groups/recipient-pill";
import { type Recipient, recipientMatchesSearch } from "~/features/groups/recipients";

export function ToBar({
  options,
  chosen,
  onChange,
}: {
  options: Recipient[];
  chosen: Recipient[];
  onChange: (chosen: Recipient[], reason: string) => void;
}) {
  const anchor = useRef<HTMLDivElement | null>(null);

  return (
    <Combobox.Root
      items={options}
      multiple
      value={chosen}
      autoHighlight
      onValueChange={(next, details) => onChange(next, details.reason)}
      itemToStringLabel={(recipient: Recipient) => recipient.name}
      isItemEqualToValue={(left: Recipient, right: Recipient) => left.id === right.id}
      filter={(recipient: Recipient, query: string) => recipientMatchesSearch(recipient, query)}
    >
      <Combobox.Chips
        ref={anchor}
        className="flex min-h-11 flex-wrap items-center gap-1.5 border-b border-border px-4 py-2"
      >
        <span className="text-sm text-muted-foreground">To:</span>
        <Combobox.Value>
          {(picked: Recipient[]) =>
            picked.map((recipient) => <RecipientPill key={recipient.id} recipient={recipient} />)
          }
        </Combobox.Value>
        <Combobox.Input
          autoFocus
          aria-label="Add people or bots"
          placeholder={chosen.length === 0 ? "Type a person's name, or a bot's name or tag" : ""}
          className="h-7 min-w-32 flex-1 bg-transparent text-base text-foreground outline-none placeholder:text-muted-foreground sm:text-sm"
        />
      </Combobox.Chips>
      <ComboboxPopup anchor={anchor} className="min-w-64">
        <ComboboxEmpty>No people or bots match</ComboboxEmpty>
        <ComboboxList>
          {(recipient: Recipient) => <RecipientOption key={recipient.id} recipient={recipient} />}
        </ComboboxList>
      </ComboboxPopup>
    </Combobox.Root>
  );
}
