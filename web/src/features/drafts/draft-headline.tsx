import type { Project } from "~/api/types";
import { DraftProjectHeading } from "~/features/drafts/draft-project-heading";
import { DraftProjectPicker } from "~/features/drafts/draft-project-picker";
import { scratchProjectTitle } from "~/features/sidebar/session-project";
import { updateDraft } from "~/state/drafts-store";

export function DraftHeadline({ draftId, project }: { draftId: string; project: Project | null }) {
  const picker = (
    <DraftProjectPicker
      projectId={project?.id ?? ""}
      triggerLabel={project?.name ?? scratchProjectTitle}
      onProjectChange={(projectId) => updateDraft(draftId, { projectId, error: null })}
    />
  );

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col items-center">
      {project ? (
        <DraftProjectHeading projectName={project.name}>{picker}</DraftProjectHeading>
      ) : (
        <h1 className="w-full text-center font-normal text-2xl text-foreground tracking-tight sm:text-3xl">
          What should we work on?
        </h1>
      )}
      {project ? null : (
        <p className="mt-2 flex h-6 w-full items-center justify-center text-sm">{picker}</p>
      )}
    </div>
  );
}
