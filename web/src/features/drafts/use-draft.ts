import { emptyDraft, useDraftsStore } from "~/state/drafts-store";
import { resolveDraftWorkspace } from "~/features/drafts/draft-workspace";
import { useProject } from "~/state/projects-store";

export function useDraft(draftId: string) {
  const storedDraft = useDraftsStore((state) => state.drafts[draftId]);
  const draft = storedDraft ?? emptyDraft(draftId);
  const project = useProject(draft.projectId);
  return { draft, workspace: resolveDraftWorkspace(draft, project) };
}
