import { Combobox } from "@base-ui/react/combobox";
import { PlusIcon, SearchIcon } from "lucide-react";

import type { Bot } from "~/api/types";
import { ComboboxEmpty } from "~/components/ui/combobox-empty";
import { ComboboxItem } from "~/components/ui/combobox-item";
import { ComboboxList } from "~/components/ui/combobox-list";
import { ComboboxPopup } from "~/components/ui/combobox-popup";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { botMatchesSearch } from "~/features/groups/group-member-search";
import { useAddMemberPicker } from "~/features/groups/use-add-member-picker";

export function AddMemberMenu({
  candidates,
  onAdd,
}: {
  candidates: Bot[];
  onAdd: (botId: string) => void;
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
      itemToStringLabel={(bot: Bot) => bot.name}
      isItemEqualToValue={(left: Bot, right: Bot) => left.id === right.id}
      filter={(bot: Bot, query: string) => botMatchesSearch(bot, query)}
      autoHighlight
    >
      <Combobox.Trigger className="-mx-2 flex h-10 w-[calc(100%+1rem)] cursor-pointer items-center gap-2.5 rounded-md px-2 text-sm text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring data-popup-open:bg-accent">
        <span className="flex size-8 items-center justify-center">
          <PlusIcon className="size-4" />
        </span>
        Add bot
      </Combobox.Trigger>
      <ComboboxPopup className="w-64">
        <div className="flex items-center gap-2 border-b border-border px-3 py-2">
          <SearchIcon className="size-4 shrink-0 text-muted-foreground" />
          <Combobox.Input
            aria-label="Search bots"
            placeholder="Search bots or tags…"
            className="min-w-0 flex-1 bg-transparent text-base text-foreground outline-none placeholder:text-muted-foreground sm:text-sm"
          />
        </div>
        <ComboboxEmpty>No bots match</ComboboxEmpty>
        <ComboboxList scrollAreaClassName="max-h-60">
          {(bot: Bot) => (
            <ComboboxItem key={bot.id} value={bot}>
              <BotAvatar bot={bot} className="size-5" />
              <span className="min-w-0 flex-1 truncate">{bot.name}</span>
              {bot.label === "" ? null : (
                <span className="shrink-0 text-xs text-muted-foreground">{bot.label}</span>
              )}
            </ComboboxItem>
          )}
        </ComboboxList>
      </ComboboxPopup>
    </Combobox.Root>
  );
}
