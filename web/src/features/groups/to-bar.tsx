import { Combobox } from "@base-ui/react/combobox";
import { XIcon } from "lucide-react";
import { useRef } from "react";

import type { Bot } from "~/api/types";
import { ComboboxEmpty } from "~/components/ui/combobox-empty";
import { ComboboxItem } from "~/components/ui/combobox-item";
import { ComboboxList } from "~/components/ui/combobox-list";
import { ComboboxPopup } from "~/components/ui/combobox-popup";
import { BotAvatar } from "~/features/bots/bot-avatar";
import { botMatchesSearch } from "~/features/groups/group-member-search";

function MemberPill({ bot }: { bot: Bot }) {
  return (
    <Combobox.Chip
      aria-label={bot.name}
      className="flex h-7 items-center gap-1.5 rounded-full bg-accent ps-1 pe-1 text-sm text-foreground outline-none data-highlighted:ring-2 data-highlighted:ring-ring"
    >
      <BotAvatar bot={bot} className="size-5 rounded-full" />
      <span className="max-w-40 truncate">{bot.name}</span>
      <Combobox.ChipRemove
        aria-label={`Remove ${bot.name}`}
        className="flex size-5 cursor-pointer items-center justify-center rounded-full text-muted-foreground hover:bg-foreground/10 hover:text-foreground"
      >
        <XIcon className="size-3" />
      </Combobox.ChipRemove>
    </Combobox.Chip>
  );
}

export function ToBar({
  bots,
  members,
  onChange,
}: {
  bots: Bot[];
  members: Bot[];
  onChange: (members: Bot[], reason: string) => void;
}) {
  const anchor = useRef<HTMLDivElement | null>(null);

  return (
    <Combobox.Root
      items={bots}
      multiple
      value={members}
      autoHighlight
      onValueChange={(next, details) => onChange(next, details.reason)}
      itemToStringLabel={(bot: Bot) => bot.name}
      isItemEqualToValue={(left: Bot, right: Bot) => left.id === right.id}
      filter={(bot: Bot, query: string) => botMatchesSearch(bot, query)}
    >
      <Combobox.Chips
        ref={anchor}
        className="flex min-h-11 flex-wrap items-center gap-1.5 border-b border-border px-4 py-2"
      >
        <span className="text-sm text-muted-foreground">To:</span>
        <Combobox.Value>
          {(chosen: Bot[]) => chosen.map((bot) => <MemberPill key={bot.id} bot={bot} />)}
        </Combobox.Value>
        <Combobox.Input
          autoFocus
          aria-label="Add bots"
          placeholder={members.length === 0 ? "Type a bot's name or tag" : ""}
          className="h-7 min-w-32 flex-1 bg-transparent text-base text-foreground outline-none placeholder:text-muted-foreground sm:text-sm"
        />
      </Combobox.Chips>
      <ComboboxPopup anchor={anchor} className="min-w-64">
        <ComboboxEmpty>No bots match</ComboboxEmpty>
        <ComboboxList>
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
