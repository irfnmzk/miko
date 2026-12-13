import { useState } from "react";

import { describeError, removeProject } from "~/api/client";
import type { Project } from "~/api/types";
import { removeProjectFromStore } from "~/state/projects-store";
import { detachSessionsFromProject } from "~/state/sessions-store";

export function useRemoveProject() {
  const [confirming, setConfirming] = useState<Project | null>(null);
  const [removingId, setRemovingId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function remove(project: Project) {
    setConfirming(null);
    setRemovingId(project.id);
    setError(null);
    try {
      await removeProject(project.id);
      removeProjectFromStore(project.id);
      detachSessionsFromProject(project.id);
    } catch (cause) {
      setError(describeError(cause, `Could not remove ${project.name}.`));
    } finally {
      setRemovingId(null);
    }
  }

  function requestRemove(project: Project) {
    if (project.sessionCount > 0) {
      setConfirming(project);
      return;
    }
    void remove(project);
  }

  return {
    confirming,
    removingId,
    error,
    requestRemove,
    confirmRemove: () => (confirming ? void remove(confirming) : undefined),
    cancelRemove: () => setConfirming(null),
  };
}
