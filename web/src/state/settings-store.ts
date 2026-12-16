import { create } from "zustand";

export type SettingsSection =
  | "account"
  | "members"
  | "connections"
  | "vault"
  | "computers"
  | "providers"
  | "devices"
  | "appearance"
  | "about";

interface SettingsState {
  open: boolean;
  section: SettingsSection;
  connectionId: string | null;
  adding: boolean;
  addingMachine: boolean;
  showingList: boolean;
}

export const useSettingsStore = create<SettingsState>(() => ({
  open: false,
  section: "connections",
  connectionId: null,
  adding: false,
  addingMachine: false,
  showingList: true,
}));

export function openSettings(section?: SettingsSection) {
  useSettingsStore.setState({
    open: true,
    section: section ?? "connections",
    connectionId: null,
    adding: false,
    addingMachine: false,
    showingList: section === undefined,
  });
}

export function showSettingsList() {
  useSettingsStore.setState({
    showingList: true,
    connectionId: null,
    adding: false,
    addingMachine: false,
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
    addingMachine: false,
    showingList: false,
  });
}

export function showConnection(connectionId: string | null) {
  useSettingsStore.setState({ connectionId, adding: false });
}

export function showAddConnection(adding: boolean) {
  useSettingsStore.setState({ adding });
}

export function showAddMachine(addingMachine: boolean) {
  useSettingsStore.setState({ addingMachine });
}
