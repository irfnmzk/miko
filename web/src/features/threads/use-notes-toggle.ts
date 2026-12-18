import { useState } from "react";

export function useNotesToggle(notes: string) {
  const [open, setOpen] = useState(false);
  const hasNotes = notes.trim() !== "";
  return {
    open: hasNotes && open,
    toggle: hasNotes ? () => setOpen(!open) : undefined,
  };
}
