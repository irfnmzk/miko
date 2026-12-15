import { useState } from "react";

import type { Bot } from "~/api/types";

const closedByPicking = "item-press";

export function useAddMemberPicker(onAdd: (botId: string) => void) {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");

  return {
    open,
    query,
    setQuery,
    changeOpen: (next: boolean, reason: string) => {
      if (!next && reason === closedByPicking) return;
      setOpen(next);
      if (!next) setQuery("");
    },
    pick: (bot: Bot | null) => {
      if (bot === null) return;
      setQuery("");
      onAdd(bot.id);
    },
  };
}
