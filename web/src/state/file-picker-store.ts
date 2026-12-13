import { create } from "zustand";

interface FilePickerState {
  open: boolean;
  generation: number;
}

export const useFilePickerStore = create<FilePickerState>(() => ({ open: false, generation: 0 }));

export function toggleFilePicker() {
  useFilePickerStore.setState((state) =>
    state.open ? { open: false } : { open: true, generation: state.generation + 1 },
  );
}

export function closeFilePicker() {
  useFilePickerStore.setState({ open: false });
}
