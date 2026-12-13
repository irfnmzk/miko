import { ComposerForm } from "~/features/chat/composer-form";
import { DraftContextStrip } from "~/features/drafts/draft-context-strip";
import type { DraftWorkspace } from "~/features/drafts/draft-workspace";
import { useDraftComposer } from "~/features/drafts/use-draft-composer";
import type { Draft } from "~/state/drafts-store";

export function DraftComposer({ draft, workspace }: { draft: Draft; workspace: DraftWorkspace }) {
  const composer = useDraftComposer(draft, workspace);

  return (
    <ComposerForm
      input={composer.input}
      sessionId={null}
      picker={composer.picker}
      contextStrip={
        workspace.project ? <DraftContextStrip draft={draft} workspace={workspace} /> : undefined
      }
    />
  );
}
