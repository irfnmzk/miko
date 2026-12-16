import { Combobox } from "@base-ui/react/combobox";
import { PlusIcon, SearchIcon } from "lucide-react";

import { ComboboxEmpty } from "~/components/ui/combobox-empty";
import { ComboboxList } from "~/components/ui/combobox-list";
import { ComboboxPopup } from "~/components/ui/combobox-popup";
import { RecipientOption } from "~/features/groups/recipient-option";
import { type Recipient, recipientMatchesSearch } from "~/features/groups/recipients";
import { useAddMemberPicker } from "~/features/groups/use-add-member-picker";

export function AddMemberMenu({
  candidates,
  withPeople,
  onAdd,
}: {
  candidates: Recipient[];
  withPeople: boolean;
  onAdd: (recipient: Recipient) => void;
}) {
  const picker = useAddMemberPicker(onAdd);

  return (
    <Combobox.Root
      items={candidates}
      value={null}
      onValueChange={picker.pick}
      open={picker.open}
      onOpenChange={(next, details) => picker.changeOpen(next, details.reason)}
      inputValue={picker.query}
      onInputValueChange={picker.setQuery}
      itemToStringLabel={(recipient: Recipient) => recipient.name}
      isItemEqualToValue={(left: Recipient, right: Recipient) => left.id === right.id}
      filter={(recipient: Recipient, query: string) => recipientMatchesSearch(recipient, query)}
      autoHighlight
    >
      <Combobox.Trigger className="-mx-2 flex h-10 w-[calc(100%+1rem)] cursor-pointer items-center gap-2.5 rounded-md px-2 text-sm text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring data-popup-open:bg-accent">
        <span className="flex size-8 items-center justify-center">
          <PlusIcon className="size-4" />
        </span>
        {withPeople ? "Add bot or person" : "Add bot"}
      </Combobox.Trigger>
      <ComboboxPopup className="w-64">
        <div className="flex items-center gap-2 border-b border-border px-3 py-2">
          <SearchIcon className="size-4 shrink-0 text-muted-foreground" />
          <Combobox.Input
            aria-label={withPeople ? "Search bots and people" : "Search bots"}
            placeholder={withPeople ? "Search bots, tags or people…" : "Search bots or tags…"}
            className="min-w-0 flex-1 bg-transparent text-base text-foreground outline-none placeholder:text-muted-foreground sm:text-sm"
          />
        </div>
        <p className="border-b border-border px-3 py-2 text-xs text-muted-foreground">
          People in this group can mention your bot. Tools on your connections still ask you first.
        </p>
        <ComboboxEmpty>{withPeople ? "No bots or people match" : "No bots match"}</ComboboxEmpty>
        <ComboboxList scrollAreaClassName="max-h-60">
          {(recipient: Recipient) => <RecipientOption key={recipient.id} recipient={recipient} />}
        </ComboboxList>
      </ComboboxPopup>
    </Combobox.Root>
  );
}
