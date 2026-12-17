import { create } from "zustand";

export type SettingsSection =
  | "account"
  | "members"
  | "connections"
  | "vault"
  | "computers"
  | "harnesses"
  | "devices"
  | "appearance"
  | "about";

interface SettingsState {
  open: boolean;
  section: SettingsSection;
  connectionId: string | null;
  harnessId: string | null;
  adding: boolean;
  addingMachine: boolean;
  addingEndpoint: boolean;
  showingList: boolean;
}

export const useSettingsStore = create<SettingsState>(() => ({
  open: false,
  section: "connections",
  connectionId: null,
  harnessId: null,
  adding: false,
  addingMachine: false,
  addingEndpoint: false,
  showingList: true,
}));

export function openSettings(section?: SettingsSection) {
  useSettingsStore.setState({
    open: true,
    section: section ?? "connections",
    connectionId: null,
    harnessId: null,
    adding: false,
    addingMachine: false,
    showingList: section === undefined,
  });
}

export function showSettingsList() {
  useSettingsStore.setState({
    showingList: true,
    connectionId: null,
    harnessId: null,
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
    harnessId: null,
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

export function showHarness(harnessId: string) {
  useSettingsStore.setState({ harnessId });
}

export function backToSection() {
  useSettingsStore.setState({ connectionId: null, harnessId: null, adding: false });
}

export function openConnectModel() {
  useSettingsStore.setState({
    open: true,
    section: "harnesses",
    connectionId: null,
    harnessId: "miko",
    adding: false,
    addingMachine: false,
    addingEndpoint: true,
    showingList: false,
  });
}

export function showAddEndpoint(addingEndpoint: boolean) {
  useSettingsStore.setState({ addingEndpoint });
}
