import { useState } from "react";

const storageKey = "miko:sidebar-open";

function readStoredOpen(): boolean {
  try {
    return localStorage.getItem(storageKey) !== "false";
  } catch {
    return true;
  }
}

function writeStoredOpen(open: boolean) {
  try {
    localStorage.setItem(storageKey, String(open));
  } catch {
    return;
  }
}

export function useSidebarOpenState() {
  const [open, setOpen] = useState(readStoredOpen);

  function toggleSidebar() {
    setOpen((current) => {
      writeStoredOpen(!current);
      return !current;
    });
  }

  return { open, toggleSidebar };
}
