import { create } from "zustand";

import type { Group } from "~/api/types";

interface GroupsState {
  groups: Group[];
  groupsLoaded: boolean;
}

export const useGroupsStore = create<GroupsState>(() => ({
  groups: [],
  groupsLoaded: false,
}));

export function replaceGroups(groups: Group[]) {
  useGroupsStore.setState({ groups, groupsLoaded: true });
}

export function upsertGroup(group: Group) {
  useGroupsStore.setState((state) => {
    const exists = state.groups.some((existing) => existing.id === group.id);
    if (!exists) return { groups: [...state.groups, group] };
    return {
      groups: state.groups.map((existing) => (existing.id === group.id ? group : existing)),
    };
  });
}

export function removeGroupFromStore(groupId: string) {
  useGroupsStore.setState((state) => ({
    groups: state.groups.filter((group) => group.id !== groupId),
  }));
}

export function useGroup(groupId: string): Group | null {
  return useGroupsStore((state) => state.groups.find((group) => group.id === groupId) ?? null);
}

export function useGroupOfSession(sessionId: string): Group | null {
  return useGroupsStore(
    (state) => state.groups.find((group) => group.sessionId === sessionId) ?? null,
  );
}
