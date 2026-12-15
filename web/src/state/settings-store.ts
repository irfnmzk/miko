import { create } from "zustand";

export type SettingsSection = "connections" | "computers" | "about";

interface SettingsState {
  open: boolean;
  section: SettingsSection;
  connectionId: string | null;
  adding: boolean;
  addingComputer: boolean;
}

export const useSettingsStore = create<SettingsState>(() => ({
  open: false,
  section: "connections",
  connectionId: null,
  adding: false,
  addingComputer: false,
}));

export function openSettings(section: SettingsSection = "connections") {
  useSettingsStore.setState({
    open: true,
    section,
    connectionId: null,
    adding: false,
    addingComputer: false,
  });
}

export function closeSettings() {
  useSettingsStore.setState({ open: false });
}

export function showSettingsSection(section: SettingsSection) {
  useSettingsStore.setState({ section, connectionId: null, adding: false, addingComputer: false });
}

export function showConnection(connectionId: string | null) {
  useSettingsStore.setState({ connectionId, adding: false });
}

export function showAddConnection(adding: boolean) {
  useSettingsStore.setState({ adding });
}

export function showAddComputer(addingComputer: boolean) {
  useSettingsStore.setState({ addingComputer });
}
