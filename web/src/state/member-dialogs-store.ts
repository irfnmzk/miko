import { create } from "zustand";

import type { Member } from "~/api/types";

interface MemberDialogsState {
  limitsFor: Member | null;
  devicesFor: Member | null;
  removing: Member | null;
}

export const useMemberDialogsStore = create<MemberDialogsState>(() => ({
  limitsFor: null,
  devicesFor: null,
  removing: null,
}));

export function showMemberLimits(member: Member | null) {
  useMemberDialogsStore.setState({ limitsFor: member });
}

export function showMemberDevices(member: Member | null) {
  useMemberDialogsStore.setState({ devicesFor: member });
}

export function showRemoveMember(member: Member | null) {
  useMemberDialogsStore.setState({ removing: member });
}
