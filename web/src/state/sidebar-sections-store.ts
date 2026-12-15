import { create } from "zustand";

const storageKey = "miko:collapsed-sections";

function readCollapsed(): string[] {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(storageKey) ?? "[]");
    return Array.isArray(stored) ? stored.filter((entry) => typeof entry === "string") : [];
  } catch {
    return [];
  }
}

function writeCollapsed(collapsed: string[]) {
  try {
    localStorage.setItem(storageKey, JSON.stringify(collapsed));
  } catch (error) {
    console.error("Could not remember collapsed sections.", error);
  }
}

interface SidebarSectionsState {
  collapsed: string[];
  renamingSectionId: string | null;
}

export const useSidebarSectionsStore = create<SidebarSectionsState>(() => ({
  collapsed: readCollapsed(),
  renamingSectionId: null,
}));

export function toggleSectionCollapsed(sectionId: string) {
  const { collapsed } = useSidebarSectionsStore.getState();
  const next = collapsed.includes(sectionId)
    ? collapsed.filter((id) => id !== sectionId)
    : [...collapsed, sectionId];
  useSidebarSectionsStore.setState({ collapsed: next });
  writeCollapsed(next);
}

export function startRenamingSection(sectionId: string) {
  useSidebarSectionsStore.setState({ renamingSectionId: sectionId });
}

export function stopRenamingSection() {
  useSidebarSectionsStore.setState({ renamingSectionId: null });
}
