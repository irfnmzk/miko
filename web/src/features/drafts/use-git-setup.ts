import { useState } from "react";

import { describeError, initializeProjectGit } from "~/api/client";
import { updateDraft } from "~/state/drafts-store";
import { upsertProject } from "~/state/projects-store";

export function useGitSetup(draftId: string, projectId: string) {
  const [pending, setPending] = useState(false);

  async function runGitSetup() {
    setPending(true);
    updateDraft(draftId, { error: null });
    try {
      upsertProject(await initializeProjectGit(projectId));
    } catch (error) {
      updateDraft(draftId, { error: describeError(error, "Could not set up git.") });
    } finally {
      setPending(false);
    }
  }

  return { pending, runGitSetup: () => void runGitSetup() };
}
