import { create } from "zustand";

export type SettingsSection = "connections" | "computers" | "providers" | "devices" | "about";

interface SettingsState {
  open: boolean;
  section: SettingsSection;
  connectionId: string | null;
  adding: boolean;
  addingComputer: boolean;
  showingList: boolean;
}

export const useSettingsStore = create<SettingsState>(() => ({
  open: false,
  section: "connections",
  connectionId: null,
  adding: false,
  addingComputer: false,
  showingList: true,
}));

export function openSettings(section?: SettingsSection) {
  useSettingsStore.setState({
    open: true,
    section: section ?? "connections",
    connectionId: null,
    adding: false,
    addingComputer: false,
    showingList: section === undefined,
  });
}

export function showSettingsList() {
  useSettingsStore.setState({
    showingList: true,
    connectionId: null,
    adding: false,
    addingComputer: false,
  });
}

export function closeSettings() {
  useSettingsStore.setState({ open: false });
}

export function showSettingsSection(section: SettingsSection) {
  useSettingsStore.setState({
    section,
    connectionId: null,
    adding: false,
    addingComputer: false,
    showingList: false,
  });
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
