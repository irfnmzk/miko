import { create } from "zustand";

import type { Me } from "~/api/types";
import { MemberRoleOwner } from "~/api/types";

export type MeStatus = "loading" | "loaded" | "failed";

interface MeState {
  me: Me | null;
  status: MeStatus;
}

export const useMeStore = create<MeState>(() => ({
  me: null,
  status: "loading",
}));

export function replaceMe(me: Me) {
  useMeStore.setState({ me, status: "loaded" });
}

export function markMeFailed() {
  useMeStore.setState({ status: "failed" });
}

export function useMyId(): string {
  return useMeStore((state) => state.me?.id ?? "");
}

export function useIsOwner(): boolean {
  return useMeStore((state) => state.me?.role === MemberRoleOwner);
}
