import { create } from "zustand";

import type { Project } from "~/api/types";

export interface ProjectsState {
  projects: Project[];
  projectsLoaded: boolean;
}

export const useProjectsStore = create<ProjectsState>(() => ({
  projects: [],
  projectsLoaded: false,
}));

export function replaceProjects(projects: Project[]) {
  useProjectsStore.setState({ projects, projectsLoaded: true });
}

export function upsertProject(project: Project) {
  useProjectsStore.setState((state) => {
    const exists = state.projects.some((existing) => existing.id === project.id);
    if (!exists) return { projects: [...state.projects, project] };
    return {
      projects: state.projects.map((existing) => (existing.id === project.id ? project : existing)),
    };
  });
}

export function removeProjectFromStore(projectId: string) {
  useProjectsStore.setState((state) => ({
    projects: state.projects.filter((project) => project.id !== projectId),
  }));
}

export function useProject(projectId: string): Project | null {
  return useProjectsStore(
    (state) => state.projects.find((project) => project.id === projectId) ?? null,
  );
}
