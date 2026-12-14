import { useState } from "react";

import { useIsMobile } from "~/lib/use-is-mobile";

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

function startsOnHome(): boolean {
  return window.location.pathname === "/";
}

export function useSidebarOpenState() {
  const [open, setOpen] = useState(readStoredOpen);
  const [openMobile, setOpenMobile] = useState(startsOnHome);
  const isMobile = useIsMobile();

  function toggleSidebar() {
    if (isMobile) {
      setOpenMobile(!openMobile);
      return;
    }
    setOpen((current) => {
      writeStoredOpen(!current);
      return !current;
    });
  }

  return { open, isMobile, openMobile, setOpenMobile, toggleSidebar };
}
