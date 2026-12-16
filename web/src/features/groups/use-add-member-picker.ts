import { useState } from "react";

import type { Recipient } from "~/features/groups/recipients";

const closedByPicking = "item-press";

export function useAddMemberPicker(onAdd: (recipient: Recipient) => void) {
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
    pick: (recipient: Recipient | null) => {
      if (recipient === null) return;
      setQuery("");
      onAdd(recipient);
    },
  };
}
