import { create } from "zustand";

import type { Section } from "~/api/types";

interface SectionsState {
  sections: Section[];
}

export const useSectionsStore = create<SectionsState>(() => ({
  sections: [],
}));

export function replaceSections(sections: Section[]) {
  useSectionsStore.setState({ sections });
}

export function upsertSection(section: Section) {
  useSectionsStore.setState((state) => {
    const exists = state.sections.some((existing) => existing.id === section.id);
    if (!exists) return { sections: [...state.sections, section] };
    return {
      sections: state.sections.map((existing) => (existing.id === section.id ? section : existing)),
    };
  });
}
