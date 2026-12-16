import { create } from "zustand";

import type { Member } from "~/api/types";

interface MembersState {
  members: Member[];
}

export const useMembersStore = create<MembersState>(() => ({
  members: [],
}));

export function replaceMembers(members: Member[]) {
  useMembersStore.setState({ members });
}

export function hasMember(memberId: string): boolean {
  return useMembersStore.getState().members.some((member) => member.id === memberId);
}
