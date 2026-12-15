import { create } from "zustand";

export const useFocusItemStore = create<{ itemId: string | null }>(() => ({
  itemId: null,
}));

export function focusItem(itemId: string) {
  useFocusItemStore.setState({ itemId });
}

export function clearFocusItem() {
  useFocusItemStore.setState({ itemId: null });
}
