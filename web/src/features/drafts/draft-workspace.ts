import type { CreateSessionRequest, Project } from "~/api/types";
import type { Draft, DraftMode } from "~/state/drafts-store";

export type GitSetup = "initialize" | "first-commit" | null;

export interface DraftWorkspace {
  project: Project | null;
  worktreeAvailable: boolean;
  effectiveMode: DraftMode;
  gitSetup: GitSetup;
  baseBranch: string;
}

function gitSetupFor(project: Project | null): GitSetup {
  if (project === null) return null;
  if (!project.isRepository) return "initialize";
  if (!project.hasCommits) return "first-commit";
  return null;
}

export function resolveDraftWorkspace(draft: Draft, project: Project | null): DraftWorkspace {
  const worktreeAvailable = project !== null && project.isRepository && project.hasCommits;
  return {
    project,
    worktreeAvailable,
    effectiveMode: worktreeAvailable && draft.mode === "worktree" ? "worktree" : "local",
    gitSetup: gitSetupFor(project),
    baseBranch: draft.baseBranch ?? project?.currentBranch ?? "",
  };
}

export function createSessionRequest(
  draft: Draft,
  workspace: DraftWorkspace,
): CreateSessionRequest {
  if (workspace.project === null) {
    return { projectId: "", location: "scratch", branch: "", baseBranch: "" };
  }
  if (workspace.effectiveMode === "local") {
    return { projectId: workspace.project.id, location: "folder", branch: "", baseBranch: "" };
  }
  return {
    projectId: workspace.project.id,
    location: "worktree",
    branch: draft.branch.trim(),
    baseBranch: workspace.baseBranch.trim(),
  };
}

export function draftBlocker(draft: Draft, workspace: DraftWorkspace): string | null {
  if (workspace.effectiveMode === "worktree" && draft.branch.trim().length === 0) {
    return "Name the branch for the new worktree.";
  }
  return null;
}
